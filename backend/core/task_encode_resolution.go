// Task: Encode resolution

package core

import (
	"io"
	"math"
	"os"
	"os/exec"
	"path"

	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	encrypted_storage "github.com/AgustinSRG/encrypted-storage"
)

// Sets the error trace to media
// for the original encoding process
func (task *ActiveTask) SetResolutionErrorToMedia(vault *Vault, errorTrace string) {
	media := vault.Media.AcquireMediaResource(task.definition.MediaId)

	meta, err := media.StartWrite(task.session.GetKey())

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	if meta == nil {
		media.CancelWrite()

		utils.LogTaskError(task.definition.Id, "Error: Media not found")

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	var resToWrite *MediaResolution = nil

	for i := 0; i < len(meta.Resolutions); i++ {
		if meta.Resolutions[i].Width == task.definition.Resolution.Width && meta.Resolutions[i].Height == task.definition.Resolution.Height && meta.Resolutions[i].Fps == task.definition.Resolution.Fps {
			resToWrite = &meta.Resolutions[i]
			break
		}
	}

	if resToWrite != nil {
		resToWrite.Error = errorTrace
	}

	err = media.EndWrite(meta, task.session.GetKey(), false)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	vault.Media.ReleaseMediaResource(task.definition.MediaId)
}

// This task encodes the media file to a specific resolution
// Only available for images and for videos
func (task *ActiveTask) RunEncodeResolutionMediaTask(vault *Vault) {
	// Read media metadata

	task.status.SetStage("PREPARE")

	userConfig, err := vault.Config.Read(task.session.GetKey())

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())
		return
	}

	media := vault.Media.AcquireMediaResource(task.definition.MediaId)

	meta, err := media.ReadMetadata(task.session.GetKey())

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	if meta == nil {
		utils.LogTaskError(task.definition.Id, "Error: Media not found")

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	// check if resolution is available

	// Original asset must be ready for the task, not ready means broken media
	for !meta.OriginalReady {
		utils.LogTaskError(task.definition.Id, "Error: Media not ready, but task was somehow started")

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	if meta.Resolutions == nil {
		utils.LogTaskError(task.definition.Id, "Error: No resolutions available.")

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	var foundResolution = false

	for i := 0; i < len(meta.Resolutions); i++ {
		if meta.Resolutions[i].Width == task.definition.Resolution.Width && meta.Resolutions[i].Height == task.definition.Resolution.Height && meta.Resolutions[i].Fps == task.definition.Resolution.Fps {

			foundResolution = true

			if meta.Resolutions[i].Ready {
				// Resolution is already done, no need to continue
				vault.Media.ReleaseMediaResource(task.definition.MediaId)

				return
			}

			break
		}
	}

	if !foundResolution {
		utils.LogTaskError(task.definition.Id, "Error: No resolution available.")

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	found, asset_path, asset_lock := media.AcquireAsset(meta.OriginalAsset, ASSET_SINGLE_FILE)

	if !found {
		utils.LogTaskError(task.definition.Id, "Error: Original not found.")

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	// Copy the original to a temp file and decrypt it, so ffmpeg can actually read it

	task.status.SetStage("COPY")

	if task.killed {
		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	tempFolder, err := GetTemporalFolder(false)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		media.ReleaseAsset(meta.OriginalAsset)

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		return
	}

	originalTemp := path.Join(tempFolder, "original")

	f, err := os.OpenFile(originalTemp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, utils.FILE_PERMISSION)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		media.ReleaseAsset(meta.OriginalAsset)

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		DeleteTemporalPath(tempFolder)

		return
	}

	asset_lock.StartRead()

	s, err := encrypted_storage.CreateFileBlockEncryptReadStream(asset_path, task.session.GetKey(), utils.FILE_PERMISSION)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		_ = f.Close()

		asset_lock.EndRead()

		media.ReleaseAsset(meta.OriginalAsset)

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		DeleteTemporalPath(tempFolder)

		return
	}

	buf := make([]byte, 1024*1024)

	var finished = false
	var bytesCopied int64 = 0

	for !finished {
		c, err := s.Read(buf)

		if err != nil && err != io.EOF {
			utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

			_ = f.Close()
			s.Close()

			asset_lock.EndRead()

			media.ReleaseAsset(meta.OriginalAsset)

			vault.Media.ReleaseMediaResource(task.definition.MediaId)

			DeleteTemporalPath(tempFolder)

			return
		}

		if err == io.EOF {
			finished = true
		}

		if c == 0 {
			continue
		}

		_, err = f.Write(buf[:c])

		if err != nil {
			utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

			_ = f.Close()
			s.Close()

			asset_lock.EndRead()

			media.ReleaseAsset(meta.OriginalAsset)

			vault.Media.ReleaseMediaResource(task.definition.MediaId)

			DeleteTemporalPath(tempFolder)

			return
		}

		bytesCopied += int64(c)
		task.status.SetProgress(float64(bytesCopied) * 100 / math.Max(1, float64(s.FileSize())))

		if task.killed {
			_ = f.Close()
			s.Close()

			asset_lock.EndRead()

			media.ReleaseAsset(meta.OriginalAsset)

			vault.Media.ReleaseMediaResource(task.definition.MediaId)

			DeleteTemporalPath(tempFolder)

			return
		}
	}

	_ = f.Close()
	s.Close()

	asset_lock.EndRead()

	media.ReleaseAsset(meta.OriginalAsset)

	// Original is now decrypted
	// Get probe data

	task.status.SetStage("PROBE")

	if task.killed {
		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		DeleteTemporalPath(tempFolder)

		return
	}

	probe_data, err := ProbeMediaFileWithFFProbe(originalTemp)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		DeleteTemporalPath(tempFolder)

		return
	}

	var encoded_temp string
	var encoded_ext string
	var cmd *exec.Cmd

	resolution := UserConfigResolution{
		Width:  task.definition.Resolution.Width,
		Height: task.definition.Resolution.Height,
		Fps:    task.definition.Resolution.Fps,
	}

	switch probe_data.Type {
	case MediaTypeVideo:
		encoded_temp = path.Join(tempFolder, "video.mp4")
		encoded_ext = "mp4"
		cmd = MakeFFMpegEncodeToMP4Command(originalTemp, probe_data.Format, probe_data.Duration, tempFolder, &resolution, probe_data.Width, probe_data.Height, userConfig)
	case MediaTypeImage:
		encoded_temp = path.Join(tempFolder, "image.png")
		encoded_ext = "png"
		cmd = MakeFFMpegEncodeToPNGCommand(originalTemp, probe_data.Format, tempFolder, &resolution, probe_data.Width, probe_data.Height, userConfig)
	default:
		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		return
	}

	// Encode media file

	task.status.SetStage("ENCODE")

	if task.killed {
		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		DeleteTemporalPath(tempFolder)

		return
	}

	err = RunFFMpegCommandAsync(cmd, probe_data.Duration, func(p float64) bool {
		task.status.SetProgress(p)

		return task.killed
	})

	if err != nil {
		if !task.killed {
			utils.LogTaskError(task.definition.Id, err.Error())
		}

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)

		if !task.killed {
			task.SetResolutionErrorToMedia(vault, err.Error())
		}

		return
	}

	// Encrypt the file

	task.status.SetStage("ENCRYPT")

	if task.killed {
		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		DeleteTemporalPath(tempFolder)

		return
	}

	f, err = os.OpenFile(encoded_temp, os.O_RDONLY, utils.FILE_PERMISSION)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		return
	}

	f_info, err := f.Stat()

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		_ = f.Close()

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		return
	}

	encrypted_temp := GetTemporalFileName("pma", true)

	ws, err := encrypted_storage.CreateFileBlockEncryptWriteStream(encrypted_temp, utils.FILE_PERMISSION)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		_ = f.Close()

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		return
	}

	encodedSize := f_info.Size()
	err = ws.Initialize(encodedSize, ENCRYPTED_BLOCK_MAX_SIZE, task.session.GetKey())

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		_ = f.Close()
		_ = ws.Close()

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)

		_ = os.Remove(encrypted_temp)
		return
	}

	bytesCopied = 0
	finished = false

	for !finished {
		c, err := f.Read(buf)

		if err != nil && err != io.EOF {
			utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

			_ = f.Close()
			_ = ws.Close()

			vault.Media.ReleaseMediaResource(task.definition.MediaId)
			DeleteTemporalPath(tempFolder)

			_ = os.Remove(encrypted_temp)
			return
		}

		if err == io.EOF {
			finished = true
		}

		if c == 0 {
			continue
		}

		err = ws.Write(buf[:c])

		if err != nil {
			utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

			_ = f.Close()
			_ = ws.Close()

			vault.Media.ReleaseMediaResource(task.definition.MediaId)
			DeleteTemporalPath(tempFolder)
			_ = os.Remove(encrypted_temp)
			return
		}

		bytesCopied += int64(c)
		task.status.SetProgress(float64(bytesCopied) * 100 / math.Max(1, float64(encodedSize)))

		if task.killed {
			_ = f.Close()
			_ = ws.Close()

			vault.Media.ReleaseMediaResource(task.definition.MediaId)
			DeleteTemporalPath(tempFolder)
			_ = os.Remove(encrypted_temp)
			return
		}
	}

	_ = f.Close()
	_ = ws.Close()

	// Write changes to metadata

	task.status.SetStage("UPDATE")

	if task.killed {
		vault.Media.ReleaseMediaResource(task.definition.MediaId)

		DeleteTemporalPath(tempFolder)
		_ = os.Remove(encrypted_temp)

		return
	}

	metaToWrite, err := media.StartWrite(task.session.GetKey())

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		_ = os.Remove(encrypted_temp)
		return
	}

	var resToWrite *MediaResolution
	foundResolution = false

	for i := 0; i < len(metaToWrite.Resolutions); i++ {
		if metaToWrite.Resolutions[i].Width == task.definition.Resolution.Width && meta.Resolutions[i].Height == task.definition.Resolution.Height && meta.Resolutions[i].Fps == task.definition.Resolution.Fps {

			foundResolution = true
			resToWrite = &metaToWrite.Resolutions[i]

			break
		}
	}

	if !foundResolution {
		utils.LogTaskError(task.definition.Id, "Error: Could not find resolution in metadata")

		media.CancelWrite()

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		_ = os.Remove(encrypted_temp)
		return
	}

	asset_id := metaToWrite.NextAssetID
	metaToWrite.NextAssetID++

	found, asset_path, asset_lock = media.AcquireAsset(asset_id, ASSET_SINGLE_FILE)

	if !found {
		utils.LogTaskError(task.definition.Id, "Error: Could not find asset to write")

		media.CancelWrite()

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		_ = os.Remove(encrypted_temp)
		return
	}

	asset_lock.RequestWrite()
	asset_lock.StartWrite()

	// Move temp file
	err = utils.RenameAndReplace(encrypted_temp, asset_path)

	asset_lock.EndWrite()

	media.ReleaseAsset(asset_id)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		media.CancelWrite()

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		_ = os.Remove(encrypted_temp)
		return
	}

	// Write metadata
	resToWrite.Ready = true
	resToWrite.Asset = asset_id
	resToWrite.Extension = encoded_ext
	resToWrite.TaskId = 0
	resToWrite.Error = ""

	err = media.EndWrite(metaToWrite, task.session.GetKey(), false)

	if err != nil {
		utils.LogTaskError(task.definition.Id, "Error: "+err.Error())

		vault.Media.ReleaseMediaResource(task.definition.MediaId)
		DeleteTemporalPath(tempFolder)
		return
	}

	task.status.SetStage("FINISH")

	// Finish task
	vault.Media.ReleaseMediaResource(task.definition.MediaId)
	DeleteTemporalPath(tempFolder)
}
