// Media thumbnail update (by the user)

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

type ThumbnailAPIResponse struct {
	Url string `json:"url"`
}

func api_editMediaThumbnail(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	_, p, err := mime.ParseMediaType(request.Header.Get("Content-Type"))

	if err != nil {
		response.WriteHeader(400)
		return
	}

	boundary := p["boundary"]

	reader := multipart.NewReader(request.Body, boundary)

	part, err := reader.NextPart()

	if err != nil {
		tools.ReturnAPIError(response, 400, "INVALID_MULTIPART_BODY", "Invalid multipart body received")
		return
	}

	tempFile := core.GetTemporalFileName("", false)

	// Write to temp file

	f, err := os.OpenFile(tempFile, os.O_WRONLY|os.O_CREATE, utils.FILE_PERMISSION)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	buf := make([]byte, 1024*1024)
	finished := false

	for !finished {
		n, err := part.Read(buf)

		if err != nil && err != io.EOF {
			utils.LogError(err)

			_ = f.Close()
			core.DeleteTemporalFile(tempFile)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		if err == io.EOF {
			finished = true
		}

		if n == 0 {
			continue
		}

		_, err = f.Write(buf[:n])

		if err != nil {
			utils.LogError(err)

			_ = f.Close()
			core.DeleteTemporalFile(tempFile)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}
	}

	_ = f.Close()

	// Probe uploaded file

	probe_data, err := core.ProbeMediaFileWithFFProbe(tempFile)

	if err != nil {
		utils.LogError(err)

		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 400, "INVALID_THUMBNAIL", "Invalid thumbnail provided")
		return
	}

	// Generate a thumbnail

	thumbnail, err := core.GenerateThumbnailFromMedia(tempFile, probe_data)

	core.DeleteTemporalFile(tempFile)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 400, "INVALID_THUMBNAIL", "Invalid thumbnail provided")
		return
	}

	if thumbnail == "" {
		tools.ReturnAPIError(response, 400, "INVALID_THUMBNAIL", "Invalid thumbnail provided")
		return
	}

	// Encrypt the thumbnail

	thumb_encrypted_file, err := EncryptAssetFile(thumbnail, session.GetKey())

	core.DeleteTemporalFile(thumbnail)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Put the thumbnail into the media assets

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		_ = os.Remove(thumb_encrypted_file)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWrite(session.GetKey())

	if err != nil {
		utils.LogError(err)

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		media.CancelWrite()

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	thumb_asset := meta.NextAssetID
	meta.NextAssetID++

	success, asset_path, asset_lock := media.AcquireAsset(thumb_asset, core.ASSET_SINGLE_FILE)

	if !success {
		media.CancelWrite()

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	asset_lock.RequestWrite()
	asset_lock.StartWrite()

	// Move temp file
	err = utils.RenameAndReplace(thumb_encrypted_file, asset_path)

	asset_lock.EndWrite()

	media.ReleaseAsset(thumb_asset)

	err2 := core.GetVault().Albums.OnMediaThumbnailUpdate(media_id, session.GetKey())

	if err2 != nil {
		utils.LogError(err)
	}

	if err != nil {
		utils.LogError(err)

		media.CancelWrite()

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Change metadata
	hasAssetToRemove := meta.ThumbnailReady
	assetToRemove := meta.ThumbnailAsset
	meta.ThumbnailReady = true
	meta.ThumbnailAsset = thumb_asset

	// Save
	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Remove old asset
	if hasAssetToRemove {
		core.GetVault().AssetDeletionManager.DeleteMediaAsset(media_id, assetToRemove, core.ASSET_SINGLE_FILE)
	}

	// Release media

	core.GetVault().Media.ReleaseMediaResource(media_id)

	// Clear cache

	core.GetVault().Media.GetPreviewCache().RemoveEntryOrMarkInvalid(media_id)

	// Index (semantic search)

	semanticSearch := core.GetVault().SemanticSearch

	if semanticSearch != nil && semanticSearch.GetStatus().Available {
		semanticSearch.RequestMediaIndexing(media_id, session.GetKey(), false)
	}

	// Response

	var result ThumbnailAPIResponse

	result.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(thumb_asset) + "/thumbnail.jpg" + "?fp=" + core.GetVault().Credentials.GetFingerprint()

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
