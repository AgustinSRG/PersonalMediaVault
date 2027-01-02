// Media thumbnail update (by the user)

package main

import (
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

func api_replaceMediaPreCheck(response http.ResponseWriter, request *http.Request) {
	// This handler pre-checks the permission for the replace handler
	// This allows the client to send a request to pre-check
	// for access before uploading the file (which can be slow)

	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	// Check auth confirmation

	if !tools.HandleAuthConfirmation(response, request, session, false) {
		return
	}

	// Response

	response.WriteHeader(200)
}

func api_replaceMedia(response http.ResponseWriter, request *http.Request) {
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
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	fileName := part.FileName()
	ext := utils.GetExtensionFromFileName(fileName)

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

	// Check auth confirmation

	if !tools.HandleAuthConfirmation(response, request, session, false) {
		core.DeleteTemporalFile(tempFile)
		return
	}

	// Probe uploaded file

	probe_data, err := core.ProbeMediaFileWithFFProbe(tempFile)

	if err != nil {
		utils.LogError(err)

		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 400, "INVALID_MEDIA", "Invalid media file provided")
		return
	}

	// Encrypt the uploaded file

	media_encrypted_file, err := EncryptAssetFile(tempFile, session.GetKey())

	core.DeleteTemporalFile(tempFile)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Read metadata

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		_ = os.Remove(media_encrypted_file)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWriteWithFullLock(session.GetKey())

	if err != nil {
		utils.LogError(err)

		_ = os.Remove(media_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		media.CancelWrite()

		_ = os.Remove(media_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	if meta.Type != probe_data.Type {
		media.CancelWrite()

		_ = os.Remove(media_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 400, "INVALID_MEDIA_TYPE", "You tried to replace a media with a different type of media.")
		return
	}

	new_original_asset := meta.NextAssetID
	meta.NextAssetID++

	success, asset_path, asset_lock := media.AcquireAsset(new_original_asset, core.ASSET_SINGLE_FILE)

	if !success {
		media.CancelWrite()

		_ = os.Remove(media_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	asset_lock.RequestWrite()
	asset_lock.StartWrite()

	// Move temp file
	err = utils.RenameAndReplace(media_encrypted_file, asset_path)

	asset_lock.EndWrite()

	media.ReleaseAsset(new_original_asset)

	if err != nil {
		utils.LogError(err)

		media.CancelWrite()

		_ = os.Remove(media_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Kill tasks
	core.GetVault().Tasks.KillTaskByMedia(media_id)

	// Change metadata
	meta.MediaDuration = probe_data.Duration
	meta.Width = probe_data.Width
	meta.Height = probe_data.Height

	hasAssetToRemove := meta.OriginalReady
	assetToRemove := meta.OriginalAsset

	meta.OriginalReady = true
	meta.OriginalAsset = new_original_asset
	meta.OriginalError = ""

	if probe_data.Encoded {
		meta.OriginalEncoded = true
		meta.OriginalExtension = probe_data.EncodedExt
		meta.OriginalTask = 0
	} else {
		// Must start a task to encode
		meta.OriginalEncoded = false
		meta.OriginalExtension = ext
		meta.OriginalTask = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_ORIGINAL, nil, true)
	}

	// Re-spawn tasks

	// Check previews

	if meta.Type == core.MediaTypeVideo && !meta.PreviewsReady {
		// Check task

		task_info := core.GetVault().Tasks.GetTaskInfo(meta.PreviewsTask)

		if task_info == nil {
			// Task crashed or was never spawned, make a new one

			meta.PreviewsTask = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_IMAGE_PREVIEWS, nil, false)
		}
	} else if meta.Type == core.MediaTypeVideo && meta.PreviewsReady {
		core.GetVault().AssetDeletionManager.DeleteMediaAsset(media_id, meta.PreviewsAsset, core.ASSET_MULTI_FILE)

		meta.PreviewsReady = false
		meta.PreviewsTask = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_IMAGE_PREVIEWS, nil, false)
	}

	// Check resolutions

	if meta.Resolutions != nil {
		for i := 0; i < len(meta.Resolutions); i++ {
			if !meta.Resolutions[i].Ready {
				task_info := core.GetVault().Tasks.GetTaskInfo(meta.Resolutions[i].TaskId)

				if task_info == nil {
					// Task crashed or was never spawned, make a new one

					meta.Resolutions[i].TaskId = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_RESOLUTION, &core.UserConfigResolution{
						Width:  meta.Resolutions[i].Width,
						Height: meta.Resolutions[i].Height,
						Fps:    meta.Resolutions[i].Fps,
					}, false)
				}
			}
		}
	}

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

	if meta.OriginalEncoded {
		semanticSearch := core.GetVault().SemanticSearch

		if semanticSearch != nil && semanticSearch.GetStatus().Available {
			semanticSearch.RequestMediaIndexing(media_id, session.GetKey(), false)
		}
	}

	// Response

	response.WriteHeader(200)
}
