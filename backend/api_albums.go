// Albums API

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	"github.com/gorilla/mux"
)

type AlbumAPIItem struct {
	Id           uint64 `json:"id"`
	Name         string `json:"name"`
	Size         int    `json:"size"`
	Thumbnail    string `json:"thumbnail"` // This thumbnail is from the first media asset in the album
	LastModified int64  `json:"lm"`        // Last modified timestamp
}

type AlbumAPIItemMinified struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
}

func getAlbumThumbnail(album_id uint64, metadata *core.VaultAlbumData, session *core.ActiveSession) string {
	if metadata != nil && metadata.Thumbnail != nil {
		return "/assets/album_thumb/" + fmt.Sprint(*metadata.Thumbnail) + "/thumbnail.jpg" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
	}

	has_thumbnail, media_id, thumbnail_asset, has_asset_thumbnail := core.GetVault().Albums.GetThumbnailCache().GetAlbumThumbnail(album_id, session.GetKey())

	if has_thumbnail {
		if has_asset_thumbnail {
			return "/assets/album_thumb/" + fmt.Sprint(thumbnail_asset) + "/thumbnail.jpg" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
		} else {
			return "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(thumbnail_asset) + "/thumbnail.jpg" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
		}
	} else {
		return ""
	}
}

func api_getAlbums(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	minMode := request.URL.Query().Get("mode") == "min"

	albums, err := core.GetVault().Albums.ReadAlbums(session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if !minMode {
		result := make([]AlbumAPIItem, len(albums.Albums))

		i := 0

		for album_id, album := range albums.Albums {

			result[i] = AlbumAPIItem{
				Id:           album_id,
				Name:         album.Name,
				Size:         len(album.List),
				Thumbnail:    getAlbumThumbnail(album_id, album, session),
				LastModified: album.LastModified,
			}

			i++
		}

		jsonResult, err := json.Marshal(result)

		if err != nil {
			utils.LogError(err)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		tools.ReturnAPI_JSON(response, request, jsonResult)
	} else {
		result := make([]AlbumAPIItemMinified, len(albums.Albums))

		i := 0

		for album_id, album := range albums.Albums {
			result[i] = AlbumAPIItemMinified{
				Id:   album_id,
				Name: album.Name,
			}

			i++
		}

		jsonResult, err := json.Marshal(result)

		if err != nil {
			utils.LogError(err)

			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		tools.ReturnAPI_JSON(response, request, jsonResult)
	}
}

type AlbumAPIDetail struct {
	Id           uint64                   `json:"id"`
	Name         string                   `json:"name"`
	List         []*core.MediaListAPIItem `json:"list"`
	LastModified int64                    `json:"lm"`        // Last modified timestamp
	Thumbnail    string                   `json:"thumbnail"` // This thumbnail is from the first media asset in the album
}

func api_getAlbum(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	vars := mux.Vars(request)

	album_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	albums, err := core.GetVault().Albums.ReadAlbums(session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	album := albums.Albums[album_id]

	if album == nil {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Album not found")
		return
	}

	result := AlbumAPIDetail{
		Id:           album_id,
		Name:         album.Name,
		LastModified: album.LastModified,
		Thumbnail:    getAlbumThumbnail(album_id, album, session),
	}

	result.List = GetMediaMinInfoList(album.List, session, nil)

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

type CreateAlbumAPIBody struct {
	Name string `json:"name"`
}

type CreateAlbumAPIResponse struct {
	Id uint64 `json:"album_id"`
}

func api_createAlbum(response http.ResponseWriter, request *http.Request) {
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

	var p RenameAlbumAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if len(p.Name) == 0 || len(p.Name) > 255 {
		tools.ReturnAPIError(response, 400, "INVALID_NAME", "Invalid album name provided")
		return
	}

	album_id, err := core.GetVault().Albums.CreateAlbum(p.Name, session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	var result CreateAlbumAPIResponse

	result.Id = album_id

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

func api_deleteAlbum(response http.ResponseWriter, request *http.Request) {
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

	album_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	// Remove from home page

	err = core.GetVault().HomePage.OnElementDelete(session.GetKey(), core.HomePageElement{
		ElementType: core.HOME_PAGE_ELEMENT_TYPE_ALBUM,
		Id:          album_id,
	})

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Remove from vault

	err = core.GetVault().Albums.DeleteAlbum(album_id, session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	response.WriteHeader(200)
}

type RenameAlbumAPIBody struct {
	Name string `json:"name"`
}

func api_renameAlbum(response http.ResponseWriter, request *http.Request) {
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

	var p RenameAlbumAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if len(p.Name) == 0 || len(p.Name) > 255 {
		tools.ReturnAPIError(response, 400, "INVALID_NAME", "Invalid album name provided")
		return
	}

	vars := mux.Vars(request)

	album_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	// Start Write
	album_found, err := core.GetVault().Albums.RenameAlbum(album_id, p.Name, session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if album_found {
		response.WriteHeader(200)
	} else {
		response.WriteHeader(404)
	}
}

type AlbumSetListAPIBody struct {
	List []uint64 `json:"list"`
}

func api_setAlbumList(response http.ResponseWriter, request *http.Request) {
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

	var p AlbumSetListAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if p.List == nil {
		tools.ReturnAPIError(response, 400, "INVALID_LIST", "Invalid list provided")
		return
	}

	vars := mux.Vars(request)

	album_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	// Start Write
	album_found, err := core.GetVault().Albums.SetAlbumList(album_id, p.List, session.GetKey())

	if err != nil {
		if err == core.ErrAlbumMaxSizeReached {
			tools.ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Album max size reached: "+fmt.Sprint(core.ALBUM_MAX_SIZE))
			return
		}

		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if album_found {
		response.WriteHeader(200)
	} else {
		response.WriteHeader(404)
	}
}

type AlbumMediaAPIBody struct {
	Id uint64 `json:"media_id"`
}

func api_albumAddMedia(response http.ResponseWriter, request *http.Request) {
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

	var p AlbumMediaAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	vars := mux.Vars(request)

	album_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	// Start Write
	album_found, err := core.GetVault().Albums.AddMediaToAlbum(album_id, p.Id, session.GetKey())

	if err != nil {
		if err == core.ErrAlbumMaxSizeReached {
			tools.ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Album max size reached: "+fmt.Sprint(core.ALBUM_MAX_SIZE))
			return
		}

		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if album_found {
		response.WriteHeader(200)
	} else {
		response.WriteHeader(404)
	}
}

func api_albumRemoveMedia(response http.ResponseWriter, request *http.Request) {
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

	var p AlbumMediaAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	vars := mux.Vars(request)

	album_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	album_found, err := core.GetVault().Albums.RemoveMediaFromAlbum(album_id, p.Id, session.GetKey())

	if err != nil {
		utils.LogError(err)
		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if album_found {
		response.WriteHeader(200)
	} else {
		response.WriteHeader(404)
	}
}

type AlbumMediaMoveAPIBody struct {
	Id       uint64 `json:"media_id"`
	Position int    `json:"position"`
}

func api_albumMoveMedia(response http.ResponseWriter, request *http.Request) {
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

	var p AlbumMediaMoveAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	vars := mux.Vars(request)

	album_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	// Start Write
	album_found, err := core.GetVault().Albums.MoveMediaToPositionInAlbum(album_id, p.Id, p.Position, session.GetKey())

	if err != nil {
		if err == core.ErrAlbumMaxSizeReached {
			tools.ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Album max size reached: "+fmt.Sprint(core.ALBUM_MAX_SIZE))
			return
		}

		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if album_found {
		response.WriteHeader(200)
	} else {
		response.WriteHeader(404)
	}
}
