// Image notes API

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

type MediaAPIEditDescriptionBody struct {
	Description string `json:"description"`
}

type DescriptionSetResponse struct {
	Url string `json:"url"`
}

func api_setDescription(response http.ResponseWriter, request *http.Request) {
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

	var p MediaAPIEditDescriptionBody

	err = json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	assetData := []byte(p.Description)

	result := DescriptionSetResponse{
		Url: "",
	}

	if len(assetData) > 0 {
		// Encrypt the description file

		desc_encrypted_file, err := EncryptAssetData(assetData, session.GetKey())

		if err != nil {
			utils.LogError(err)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		// Put the description into the media assets

		media := core.GetVault().Media.AcquireMediaResource(media_id)

		if media == nil {
			_ = os.Remove(desc_encrypted_file)

			tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
			return
		}

		meta, err := media.StartWrite(session.GetKey())

		if err != nil {
			utils.LogError(err)

			_ = os.Remove(desc_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		if meta == nil {
			media.CancelWrite()

			_ = os.Remove(desc_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
			return
		}

		desc_asset := meta.NextAssetID
		meta.NextAssetID++

		success, asset_path, asset_lock := media.AcquireAsset(desc_asset, core.ASSET_SINGLE_FILE)

		if !success {
			media.CancelWrite()

			_ = os.Remove(desc_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
			return
		}

		asset_lock.RequestWrite()
		asset_lock.StartWrite()

		// Move temp file
		err = utils.RenameAndReplace(desc_encrypted_file, asset_path)

		asset_lock.EndWrite()

		media.ReleaseAsset(desc_asset)

		if err != nil {
			utils.LogError(err)

			media.CancelWrite()

			_ = os.Remove(desc_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		// Change metadata

		if meta.HasDescription {
			// Remove old asset
			core.GetVault().AssetDeletionManager.DeleteMediaAsset(media_id, meta.DescriptionAsset, core.ASSET_SINGLE_FILE)
		}

		meta.HasDescription = true
		meta.DescriptionAsset = desc_asset
		result.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(desc_asset) + "/description.txt" + "?fp=" + core.GetVault().Credentials.GetFingerprint()

		// Save
		err = media.EndWrite(meta, session.GetKey(), false)

		if err != nil {
			utils.LogError(err)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)
	} else {
		// Put the description into the media assets

		media := core.GetVault().Media.AcquireMediaResource(media_id)

		if media == nil {
			tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
			return
		}

		meta, err := media.StartWrite(session.GetKey())

		if err != nil {
			utils.LogError(err)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		if meta == nil {
			media.CancelWrite()
			core.GetVault().Media.ReleaseMediaResource(media_id)
			tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
			return
		}

		// Change metadata

		if meta.HasDescription {
			// Remove old asset
			core.GetVault().AssetDeletionManager.DeleteMediaAsset(media_id, meta.DescriptionAsset, core.ASSET_SINGLE_FILE)
		}

		meta.HasDescription = false

		// Save
		err = media.EndWrite(meta, session.GetKey(), false)

		if err != nil {
			utils.LogError(err)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)
	}

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
