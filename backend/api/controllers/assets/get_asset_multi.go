// Get multi-file asset

package assets

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	encrypted_storage "github.com/AgustinSRG/encrypted-storage"
	"github.com/gorilla/mux"
)

// Controller to request a multi-file asset
func GetAssetMultiController(response http.ResponseWriter, request *http.Request) {
	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	asset_id, err := strconv.ParseUint(vars["asset"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	session := tools.GetSessionFromRequestCookie(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	filename := vars["filename"]

	match, _ := regexp.MatchString("[a-z0-9]+\\_[0-9]+\\.jpg", filename)

	if !match {
		response.WriteHeader(404)
		return
	}

	preview_img_index, err := strconv.ParseInt(strings.Split(strings.Split(filename, ".")[0], "_")[1], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	media := core.GetVault().Media.AcquireMediaResource(media_id)
	found, asset_path, asset_lock := media.AcquireAsset(asset_id, core.ASSET_MULTI_FILE)

	if !found {
		core.GetVault().Media.ReleaseMediaResource(media_id)

		response.WriteHeader(404)
		return
	}

	asset_lock.StartRead()

	s, err := encrypted_storage.CreateMultiFilePackReadStream(asset_path, utils.FILE_PERMISSION)

	if err != nil {
		asset_lock.EndRead()
		media.ReleaseAsset(asset_id)
		core.GetVault().Media.ReleaseMediaResource(media_id)

		response.WriteHeader(404)
		return
	}

	if preview_img_index < 0 || preview_img_index >= s.FileCount() {
		s.Close()

		asset_lock.EndRead()
		media.ReleaseAsset(asset_id)
		core.GetVault().Media.ReleaseMediaResource(media_id)

		response.WriteHeader(404)
		return
	}

	// Read raw data

	b, err := s.GetFile(preview_img_index)

	if err != nil {
		utils.LogError(err)

		s.Close()

		asset_lock.EndRead()
		media.ReleaseAsset(asset_id)
		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	s.Close()

	asset_lock.EndRead()
	media.ReleaseAsset(asset_id)
	core.GetVault().Media.ReleaseMediaResource(media_id)

	// Decrypt the data

	d, err := encrypted_storage.DecryptFileContents(b, session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Return the image

	response.Header().Set("Content-Type", "image/jpg")
	response.Header().Set("Content-Length", fmt.Sprint(len(d)))
	response.Header().Set("Cache-Control", "max-age=31536000")

	response.WriteHeader(200)

	response.Write(d) //nolint:errcheck
}
