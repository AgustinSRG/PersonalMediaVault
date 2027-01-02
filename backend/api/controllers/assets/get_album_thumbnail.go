// Get album thumbnail asset

package assets

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	encrypted_storage "github.com/AgustinSRG/encrypted-storage"
	"github.com/gorilla/mux"
)

// Controller to request an album thumbnail
func GetAlbumThumbnailController(response http.ResponseWriter, request *http.Request) {
	vars := mux.Vars(request)

	onlyHeader := request.Method == "HEAD"

	// Range header

	start, end := tools.ParseRangeHeader(request)

	// Params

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
	ext := utils.GetExtensionFromFileName(filename)
	mimeType := "application/octet-stream"

	switch ext {
	// Image
	case "png":
		mimeType = "image/png"
	case "jpeg":
	case "jpg":
		mimeType = "image/jpeg"
	case "gif":
		mimeType = "image/gif"
	case "bmp":
		mimeType = "image/bmp"
	case "webp":
		mimeType = "image/webp"
	}

	found, asset_path, asset_lock := core.GetVault().Albums.AcquireThumbnailAsset(asset_id)

	if !found {
		response.WriteHeader(404)
		return
	}

	asset_lock.StartRead() // Start reading the asset

	s, err := encrypted_storage.CreateFileBlockEncryptReadStream(asset_path, session.GetKey(), utils.FILE_PERMISSION)

	if err != nil {
		asset_lock.EndRead()
		core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)

		response.WriteHeader(404)
		return
	}

	fileSeek := int64(0)
	fileEnding := s.FileSize() - 1
	contentLength := s.FileSize()
	hasRange := false

	if start < 0 && end > 0 {
		// Only end
		fileSeek = s.FileSize() - end
		contentLength = end
		hasRange = true
	} else if start >= 0 && end < 0 {
		// Only start point
		fileSeek = start
		contentLength = s.FileSize() - start
		hasRange = true
	} else if start >= 0 && end > 0 {
		// Both start and end
		fileSeek = start
		fileEnding = end
		contentLength = end - start + 1
		hasRange = true
	}

	if fileSeek < 0 || fileSeek >= s.FileSize() || fileEnding >= s.FileSize() || fileEnding < fileSeek {
		// Invalid range
		s.Close()

		asset_lock.EndRead()
		core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)

		response.Header().Set("Content-Range", "bytes */"+fmt.Sprint(s.FileSize()))

		response.WriteHeader(416)
		return
	}

	if fileSeek > 0 {
		_, err := s.Seek(fileSeek, 0)
		if err != nil {
			// Seek error
			s.Close()

			asset_lock.EndRead()
			core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)

			utils.LogError(err)
			response.WriteHeader(500)
			return
		}
	}

	// Send response

	response.Header().Set("Content-Type", mimeType)
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.Header().Set("Content-Length", fmt.Sprint(contentLength))
	response.Header().Set("Cache-Control", "max-age=31536000")

	if request.URL.Query().Get("download") == "force" {
		fileName := request.URL.Query().Get("filename")
		extPart := ext

		if len(extPart) > 0 {
			extPart = "." + extPart
		}

		if len(fileName) > 0 {
			response.Header().Set("Content-Disposition", "attachment; filename=\""+url.PathEscape(fileName)+extPart+"\"")
		} else {
			response.Header().Set("Content-Disposition", "attachment")
		}
	}

	if hasRange {
		response.Header().Set("Content-Range", "bytes "+fmt.Sprint(fileSeek)+"-"+fmt.Sprint(fileEnding)+"/"+fmt.Sprint(s.FileSize()))
		response.WriteHeader(206)
	} else {
		response.Header().Set("Transfer-Encoding", "identity")
		response.WriteHeader(200)
	}

	if onlyHeader {
		s.Close()

		asset_lock.EndRead()
		core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)

		return
	}

	// Setup buffer
	buf := make([]byte, 1024*1024)
	bytesRead := int64(0)

	// Read

	for bytesRead < contentLength {
		c, err := s.Read(buf)

		if err != nil {
			utils.LogError(err)

			s.Close()

			asset_lock.EndRead()
			core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)

			return
		}

		if c <= 0 {
			s.Close()

			asset_lock.EndRead()
			core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)
			return
		}

		bytesToRead := int64(c)

		if bytesToRead > (contentLength - bytesRead) {
			bytesToRead = contentLength - bytesRead
		}

		bytesRead += bytesToRead

		_, err = response.Write(buf[:bytesToRead])

		if err != nil {
			s.Close()

			asset_lock.EndRead()
			core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)

			return
		}
	}

	s.Close()

	asset_lock.EndRead()
	core.GetVault().Albums.ReleaseThumbnailAsset(asset_id)
}
