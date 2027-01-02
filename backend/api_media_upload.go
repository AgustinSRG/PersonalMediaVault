// Upload media API

package main

import (
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

type UploadAPIResponse struct {
	Id uint64 `json:"media_id"`
}

func api_uploadMedia(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	userConfig, err := core.GetVault().Config.Read(session.GetKey())

	if err != nil {
		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	givenTitle := request.URL.Query().Get("title")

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
	mediaTitle := utils.GetNameFromFileName(fileName)
	ext := utils.GetExtensionFromFileName(fileName)

	if mediaTitle == "" {
		mediaTitle = "Untitled"
	}

	if givenTitle != "" {
		mediaTitle = givenTitle
	}

	if len(mediaTitle) > 255 {
		mediaTitle = mediaTitle[:255]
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
	fileSize := uint64(0)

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

		fileSize += uint64(n)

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

		tools.ReturnAPIError(response, 400, "INVALID_MEDIA", "Invalid media file provided")
		return
	}

	// Create initial media

	media_id, err := core.GetVault().Media.NextMediaId()

	if err != nil {
		utils.LogError(err)

		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	err = media.CreateNewMediaAsset(session.GetKey(), probe_data.Type, mediaTitle, probe_data.Duration, probe_data.Width, probe_data.Height, probe_data.Fps)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	// Add to main index

	err = AddMediaToMainIndex(media_id)

	if err != nil {
		utils.LogError(err)

		core.DeleteTemporalFile(tempFile)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Add to album

	albumIdQuery := request.URL.Query().Get("album")

	if albumIdQuery != "" {
		album_id, err := strconv.ParseUint(albumIdQuery, 10, 64)

		if err == nil {
			_, err = core.GetVault().Albums.AddMediaToAlbum(album_id, media_id, session.GetKey())

			if err != nil {
				utils.LogError(err)

				core.DeleteTemporalFile(tempFile)

				tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
				return
			}
		}
	}

	// Background tasks

	go func() {
		BackgroundTaskGenerateThumbnail(session, media_id, tempFile, probe_data)

		core.GetVault().Media.GetPreviewCache().RemoveEntryOrMarkInvalid(media_id)

		BackgroundTaskSaveOriginal(session, media_id, tempFile, ext, probe_data, fileName, fileSize, userConfig)

		BackgroundTaskExtractSubtitles(session, media_id, tempFile, probe_data)
		BackgroundTaskExtractAudios(session, media_id, tempFile, probe_data)

		core.DeleteTemporalFile(tempFile)
	}()

	// Return the new ID to the client

	var result UploadAPIResponse

	result.Id = media_id

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

func BackgroundTaskGenerateThumbnail(session *core.ActiveSession, media_id uint64, tempFile string, probe_data *core.FFprobeMediaResult) {
	thumbnail, err := core.GenerateThumbnailFromMedia(tempFile, probe_data)

	if err != nil {
		utils.LogError(err)

		return
	}

	if thumbnail == "" {
		return
	}

	// Encrypt the thumbnail

	thumb_encrypted_file, err := EncryptAssetFile(thumbnail, session.GetKey())

	core.DeleteTemporalFile(thumbnail)

	if err != nil {
		utils.LogError(err)

		return
	}

	// Put the thumbnail into the media assets

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		_ = os.Remove(thumb_encrypted_file)
		return
	}

	meta, err := media.StartWrite(session.GetKey())

	if err != nil {
		utils.LogError(err)

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	if meta == nil {
		media.CancelWrite()

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	thumb_asset := meta.NextAssetID
	meta.NextAssetID++

	success, asset_path, asset_lock := media.AcquireAsset(thumb_asset, core.ASSET_SINGLE_FILE)

	if !success {
		media.CancelWrite()

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	asset_lock.RequestWrite()
	asset_lock.StartWrite()

	// Move temp file
	err = utils.RenameAndReplace(thumb_encrypted_file, asset_path)

	asset_lock.EndWrite()

	media.ReleaseAsset(thumb_asset)

	if err != nil {
		utils.LogError(err)

		media.CancelWrite()

		_ = os.Remove(thumb_encrypted_file)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	// Change metadata
	meta.ThumbnailReady = true
	meta.ThumbnailAsset = thumb_asset

	// Save
	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)
}

func BackgroundTaskExtractSubtitles(session *core.ActiveSession, media_id uint64, tempFile string, probe_data *core.FFprobeMediaResult) {
	if probe_data.Type != core.MediaTypeVideo && probe_data.Type != core.MediaTypeAudio {
		return // Not applicable
	}

	tmpPath, files, err := core.ExtractSubtitlesFiles(tempFile, probe_data)

	if err != nil {
		utils.LogError(err)

		return
	}

	for i := 0; i < len(files); i++ {
		// Encrypt the SRT file

		srt_encrypted_file, err := EncryptAssetFile(files[i].File, session.GetKey())

		if err != nil {
			utils.LogError(err)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		// Put the subtitles into the media assets

		media := core.GetVault().Media.AcquireMediaResource(media_id)

		if media == nil {
			_ = os.Remove(srt_encrypted_file)

			core.DeleteTemporalPath(tmpPath)
			return
		}

		meta, err := media.StartWrite(session.GetKey())

		if err != nil {
			utils.LogError(err)

			_ = os.Remove(srt_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		if meta == nil {
			media.CancelWrite()

			_ = os.Remove(srt_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		srt_asset := meta.NextAssetID
		meta.NextAssetID++

		success, asset_path, asset_lock := media.AcquireAsset(srt_asset, core.ASSET_SINGLE_FILE)

		if !success {
			media.CancelWrite()

			_ = os.Remove(srt_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		asset_lock.RequestWrite()
		asset_lock.StartWrite()

		// Move temp file
		err = utils.RenameAndReplace(srt_encrypted_file, asset_path)

		asset_lock.EndWrite()

		media.ReleaseAsset(srt_asset)

		if err != nil {
			utils.LogError(err)

			media.CancelWrite()

			_ = os.Remove(srt_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		// Change metadata
		if meta.FindSubtitle(files[i].Id) == -1 {
			meta.AddSubtitle(files[i].Id, files[i].Name, srt_asset)
		}

		// Save
		err = media.EndWrite(meta, session.GetKey(), false)

		if err != nil {
			utils.LogError(err)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)
	}

	core.DeleteTemporalPath(tmpPath) // Remove temp path for subtitles
}

func BackgroundTaskExtractAudios(session *core.ActiveSession, media_id uint64, tempFile string, probe_data *core.FFprobeMediaResult) {
	if probe_data.Type != core.MediaTypeVideo {
		return // Not applicable
	}

	tmpPath, files, err := core.ExtractAudioTracks(tempFile, probe_data)

	if err != nil {
		utils.LogError(err)

		return
	}

	for i := 0; i < len(files); i++ {
		// Encrypt the MP3 file

		mp3_encrypted_file, err := EncryptAssetFile(files[i].File, session.GetKey())

		if err != nil {
			utils.LogError(err)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		// Put the subtitles into the media assets

		media := core.GetVault().Media.AcquireMediaResource(media_id)

		if media == nil {
			_ = os.Remove(mp3_encrypted_file)

			core.DeleteTemporalPath(tmpPath)
			return
		}

		meta, err := media.StartWrite(session.GetKey())

		if err != nil {
			utils.LogError(err)

			_ = os.Remove(mp3_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		if meta == nil {
			media.CancelWrite()

			_ = os.Remove(mp3_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		audio_asset := meta.NextAssetID
		meta.NextAssetID++

		success, asset_path, asset_lock := media.AcquireAsset(audio_asset, core.ASSET_SINGLE_FILE)

		if !success {
			media.CancelWrite()

			_ = os.Remove(mp3_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		asset_lock.RequestWrite()
		asset_lock.StartWrite()

		// Move temp file
		err = utils.RenameAndReplace(mp3_encrypted_file, asset_path)

		asset_lock.EndWrite()

		media.ReleaseAsset(audio_asset)

		if err != nil {
			utils.LogError(err)

			media.CancelWrite()

			_ = os.Remove(mp3_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		// Change metadata
		if meta.FindAudioTrack(files[i].Id) == -1 {
			meta.AddAudioTrack(files[i].Id, files[i].Name, audio_asset)
		}

		// Save
		err = media.EndWrite(meta, session.GetKey(), false)

		if err != nil {
			utils.LogError(err)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			core.DeleteTemporalPath(tmpPath)

			return
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)
	}

	core.DeleteTemporalPath(tmpPath) // Remove temp path for subtitles
}

func BackgroundTaskSaveOriginal(session *core.ActiveSession, media_id uint64, tempFile string, ext string, probe_data *core.FFprobeMediaResult, originalFileName string, originalFileSize uint64, userConfig *core.UserConfig) {
	// Encrypt the original file

	preservingOriginal := !probe_data.Encoded && userConfig.PreserveOriginalBeforeEncoding

	original_encrypted_file, err := EncryptOriginalAssetFile(media_id, tempFile, session.GetKey(), preservingOriginal, false)

	if err != nil {
		utils.LogError(err)
		return
	}

	var original_preserved_encrypted_file string

	if preservingOriginal {
		// Media will be encoded, but user config
		// requires the original to be preserved

		original_preserved_encrypted_file, err = EncryptOriginalAssetFile(media_id, tempFile, session.GetKey(), true, true)

		if err != nil {
			utils.LogError(err)
			_ = os.Remove(original_encrypted_file)
			return
		}
	}

	// Put the original into the media assets

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		_ = os.Remove(original_encrypted_file)
		if original_preserved_encrypted_file != "" {
			_ = os.Remove(original_preserved_encrypted_file)
		}
		return
	}

	meta, err := media.StartWriteWithFullLock(session.GetKey())

	if err != nil {
		utils.LogError(err)

		_ = os.Remove(original_encrypted_file)

		if original_preserved_encrypted_file != "" {
			_ = os.Remove(original_preserved_encrypted_file)
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	if meta == nil {
		media.CancelWrite()

		_ = os.Remove(original_encrypted_file)

		if original_preserved_encrypted_file != "" {
			_ = os.Remove(original_preserved_encrypted_file)
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	original_asset := meta.NextAssetID
	meta.NextAssetID++

	success, asset_path, asset_lock := media.AcquireAsset(original_asset, core.ASSET_SINGLE_FILE)

	if !success {
		media.CancelWrite()

		_ = os.Remove(original_encrypted_file)

		if original_preserved_encrypted_file != "" {
			_ = os.Remove(original_preserved_encrypted_file)
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	asset_lock.RequestWrite()
	asset_lock.StartWrite()

	// Move temp file
	err = utils.RenameAndReplace(original_encrypted_file, asset_path)

	asset_lock.EndWrite()

	media.ReleaseAsset(original_asset)

	if err != nil {
		utils.LogError(err)

		media.CancelWrite()

		_ = os.Remove(original_encrypted_file)

		if original_preserved_encrypted_file != "" {
			_ = os.Remove(original_preserved_encrypted_file)
		}

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	// Original
	meta.OriginalReady = true

	// Add attachment if original must be preserved

	if preservingOriginal {
		attachment_asset := meta.NextAssetID
		meta.NextAssetID++

		success, asset_path, asset_lock := media.AcquireAsset(attachment_asset, core.ASSET_SINGLE_FILE)

		if !success {
			utils.LogError(err)

			media.CancelWrite()

			_ = os.Remove(original_preserved_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			return
		}

		asset_lock.RequestWrite()
		asset_lock.StartWrite()

		// Move temp file
		err = utils.RenameAndReplace(original_preserved_encrypted_file, asset_path)

		asset_lock.EndWrite()

		media.ReleaseAsset(attachment_asset)

		if err != nil {
			utils.LogError(err)

			media.CancelWrite()

			_ = os.Remove(original_preserved_encrypted_file)

			core.GetVault().Media.ReleaseMediaResource(media_id)

			return
		}

		meta.AddAttachment(originalFileName, attachment_asset, originalFileSize)
	}

	// Mark as encoded or create task

	if probe_data.Encoded {
		meta.OriginalEncoded = true
		meta.OriginalExtension = probe_data.EncodedExt
		meta.OriginalAsset = original_asset
		meta.OriginalTask = 0
	} else {
		// Must start a task to encode
		meta.OriginalEncoded = false
		meta.OriginalExtension = ext
		meta.OriginalAsset = original_asset
		meta.OriginalTask = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_ORIGINAL, nil, true)
	}

	if meta.Type == core.MediaTypeVideo {
		// Previews
		meta.PreviewsReady = false
		meta.PreviewsAsset = 0
		meta.PreviewsInterval = 0
		meta.PreviewsTask = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_IMAGE_PREVIEWS, nil, false)
	}

	// Other resolutions
	if meta.Type == core.MediaTypeVideo && userConfig.Resolutions != nil {
		for i := 0; i < len(userConfig.Resolutions); i++ {
			adaptedResolution := userConfig.Resolutions[i].Adapt(meta.Width, meta.Height)

			if adaptedResolution.Fits(meta.Width, meta.Height, probe_data.Fps) {
				// Spawn task

				task_id := core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_RESOLUTION, &core.UserConfigResolution{
					Width:  adaptedResolution.Width,
					Height: adaptedResolution.Height,
					Fps:    adaptedResolution.Fps,
				}, false)

				// Save resolution

				resolution := core.MediaResolution{
					Width:     adaptedResolution.Width,
					Height:    adaptedResolution.Height,
					Fps:       adaptedResolution.Fps,
					Ready:     false,
					Asset:     0,
					Extension: "",
					TaskId:    task_id,
				}

				meta.Resolutions = append(meta.Resolutions, resolution)
			}
		}
	} else if meta.Type == core.MediaTypeImage && userConfig.ImageResolutions != nil {
		for i := 0; i < len(userConfig.ImageResolutions); i++ {
			adaptedResolution := userConfig.ImageResolutions[i].Adapt(meta.Width, meta.Height)

			if adaptedResolution.Fits(meta.Width, meta.Height) {
				// Spawn task

				task_id := core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_RESOLUTION, &core.UserConfigResolution{
					Width:  adaptedResolution.Width,
					Height: adaptedResolution.Height,
					Fps:    1,
				}, false)

				// Save resolution

				resolution := core.MediaResolution{
					Width:     adaptedResolution.Width,
					Height:    adaptedResolution.Height,
					Fps:       1,
					Ready:     false,
					Asset:     0,
					Extension: "",
					TaskId:    task_id,
				}

				meta.Resolutions = append(meta.Resolutions, resolution)
			}
		}
	}

	// Save
	err = media.EndWrite(meta, session.GetKey(), true)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	// Index (semantic search)

	if meta.OriginalEncoded {
		semanticSearch := core.GetVault().SemanticSearch

		if semanticSearch != nil && semanticSearch.GetStatus().Available {
			semanticSearch.RequestMediaIndexing(media_id, session.GetKey(), false)
		}
	}
}

func AddMediaToMainIndex(media_id uint64) error {
	main_index, err := core.GetVault().Index.StartWrite()

	if err != nil {
		return err
	}

	_, _, err = main_index.File.AddValue(media_id)

	if err != nil {
		core.GetVault().Index.CancelWrite(main_index)

		return err
	}

	err = core.GetVault().Index.EndWrite(main_index)

	return err
}
