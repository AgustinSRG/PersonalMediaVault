// Media audios API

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

type AudioTrackAPIResponse struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Url  string `json:"url"`
}

func api_addMediaAudioTrack(response http.ResponseWriter, request *http.Request) {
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

	audioId := request.URL.Query().Get("id")

	if audioId == "" || len(audioId) > 255 {
		tools.ReturnAPIError(response, 400, "INVALID_ID", "Invalid audio track ID")
		return
	}

	audioName := request.URL.Query().Get("name")

	if audioName == "" || len(audioName) > 255 {
		tools.ReturnAPIError(response, 400, "INVALID_NAME", "Invalid audio track name")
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

	tempFile := core.GetTemporalFileName(ext, false)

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

	probeRes, err := core.ProbeMediaFileWithFFProbe(tempFile)

	if err != nil {
		utils.LogError(err)
		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 400, "INVALID_AUDIO", "Invalid audio file provided")
		return
	}

	if probeRes.Type != core.MediaTypeAudio || !probeRes.Encoded {
		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 400, "INVALID_AUDIO", "Invalid audio file provided")
		return
	}

	// Encrypt the audio file

	audio_encrypted_file, err := EncryptAssetFile(tempFile, session.GetKey())

	core.DeleteTemporalFile(tempFile)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Put the audio into the media assets

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		_ = os.Remove(audio_encrypted_file)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWrite(session.GetKey())

	if err != nil {
		utils.LogError(err)

		_ = os.Remove(audio_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		media.CancelWrite()

		_ = os.Remove(audio_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	if meta.Type != core.MediaTypeVideo {
		media.CancelWrite()

		_ = os.Remove(audio_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 400, "NOT_SUPPORTED", "This feature is not supported for the media type. Only for videos.")
		return
	}

	audio_asset := meta.NextAssetID
	meta.NextAssetID++

	success, asset_path, asset_lock := media.AcquireAsset(audio_asset, core.ASSET_SINGLE_FILE)

	if !success {
		media.CancelWrite()

		_ = os.Remove(audio_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	asset_lock.RequestWrite()
	asset_lock.StartWrite()

	// Move temp file
	err = utils.RenameAndReplace(audio_encrypted_file, asset_path)

	asset_lock.EndWrite()

	media.ReleaseAsset(audio_asset)

	if err != nil {
		utils.LogError(err)

		media.CancelWrite()

		_ = os.Remove(audio_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Change metadata
	audioIndex := meta.FindAudioTrack(audioId)

	if audioIndex == -1 {
		meta.AddAudioTrack(audioId, audioName, audio_asset)
	} else {
		// Remove old asset
		core.GetVault().AssetDeletionManager.DeleteMediaAsset(media_id, meta.AudioTracks[audioIndex].Asset, core.ASSET_SINGLE_FILE)

		// Set new values
		meta.AudioTracks[audioIndex].Asset = audio_asset
		meta.AudioTracks[audioIndex].Name = audioName
	}

	// Save
	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	var result AudioTrackAPIResponse

	result.Id = audioId
	result.Name = audioName
	result.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(audio_asset) + "/audio.mp3" + "?fp=" + core.GetVault().Credentials.GetFingerprint()

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

func api_removeMediaAudioTrack(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	if !tools.HandleAuthConfirmation(response, request, session, false) {
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	audioId := request.URL.Query().Get("id")

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWriteWithFullLock(session.GetKey())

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

	audioIndex := meta.FindAudioTrack(audioId)

	if audioIndex != -1 {
		// Remove old asset
		core.GetVault().AssetDeletionManager.DeleteMediaAsset(media_id, meta.AudioTracks[audioIndex].Asset, core.ASSET_SINGLE_FILE)

		// Remove entry
		meta.RemoveAudioTrack(audioIndex)
	}

	err = media.EndWrite(meta, session.GetKey(), true)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}

type MediaAudioEditBody struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

func api_renameMediaAudioTrack(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, tools.JSON_BODY_MAX_LENGTH)

	var p MediaAudioEditBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if p.Id == "" || len(p.Id) > 255 {
		tools.ReturnAPIError(response, 400, "INVALID_ID", "Invalid audio track ID")
		return
	}

	if p.Name == "" || len(p.Name) > 255 {
		tools.ReturnAPIError(response, 400, "INVALID_NAME", "Invalid audio track name")
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	audioId := request.URL.Query().Get("id")

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWriteWithFullLock(session.GetKey())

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

	audioIndex := meta.FindAudioTrack(audioId)

	if audioIndex == -1 {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Audio track not found")
		return
	}

	otherAudioIndex := meta.FindAudioTrack(p.Id)

	if otherAudioIndex != audioIndex && otherAudioIndex != -1 {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)
		tools.ReturnAPIError(response, 400, "INVALID_NAME", "There is another audio with the same name")
		return
	}

	meta.AudioTracks[audioIndex].Id = p.Id
	meta.AudioTracks[audioIndex].Name = p.Name

	err = media.EndWrite(meta, session.GetKey(), true)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}
