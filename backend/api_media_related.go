// Related media API

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/gorilla/mux"

	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Max size for related media
const RELATED_MEDIA_MAX_SIZE = 256

// API response for related media
type MediaAPIRelatedResponse struct {
	// Self list item
	Self *MediaListAPIItem `json:"self"`

	// Related media
	Related []*MediaListAPIItem `json:"related,omitempty"`
}

func api_getRelatedMedia(response http.ResponseWriter, request *http.Request) {
	session := GetSessionFromRequest(request)

	if session == nil {
		ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	media := GetVault().media.AcquireMediaResource(media_id)

	if media == nil {
		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.ReadMetadata(session.key)

	GetVault().media.ReleaseMediaResource(media_id)

	if err != nil {
		LogError(err)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	var result MediaAPIRelatedResponse

	result.Self = &MediaListAPIItem{
		Id:       meta.Id,
		Type:     meta.Type,
		Title:    meta.Title,
		Tags:     meta.Tags,
		Duration: meta.MediaDuration,
	}

	if meta.ThumbnailReady {
		result.Self.Thumbnail = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.ThumbnailAsset) + "/thumbnail.jpg" + "?fp=" + GetVault().credentials.GetFingerprint()
	}

	finalRelatedMediaList := make([]uint64, 0)

	for _, id := range meta.Related {
		if id != media_id {
			finalRelatedMediaList = append(finalRelatedMediaList, id)
		} else {
			onDeletedRelatedMediaItem(session, media_id, id)
		}
	}

	if len(finalRelatedMediaList) > 0 {
		result.Related = GetMediaMinInfoList(finalRelatedMediaList, session, func(relatedMediaId uint64) {
			onDeletedRelatedMediaItem(session, media_id, relatedMediaId)
		})
	}

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		LogError(err)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	ReturnAPI_JSON(response, request, jsonResult)
}

func onDeletedRelatedMediaItem(session *ActiveSession, mid uint64, relatedMediaId uint64) {
	media := GetVault().media.AcquireMediaResource(mid)

	if media == nil {
		return
	}

	meta, err := media.StartWrite(session.key)

	if err != nil {
		GetVault().media.ReleaseMediaResource(mid)

		LogError(err)

		return
	}

	if meta == nil {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(mid)

		return
	}

	if len(meta.Related) == 0 {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(mid)

		return
	}

	newRelated := make([]uint64, 0)

	for _, id := range meta.Related {
		if id != relatedMediaId {
			newRelated = append(newRelated, id)
		}
	}

	meta.Related = newRelated

	err = media.EndWrite(meta, session.key, false)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(mid)

		return
	}

	GetVault().media.ReleaseMediaResource(mid)
}

func api_relatedMediaAdd(response http.ResponseWriter, request *http.Request) {
	session := GetSessionFromRequest(request)

	if session == nil {
		ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, JSON_BODY_MAX_LENGTH)

	var p AlbumMediaAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	if media_id == p.Id {
		ReturnAPIError(response, 400, "NOT_SELF_ALLOWED", "Related media list cannot contain the media itself")
		return
	}

	media := GetVault().media.AcquireMediaResource(media_id)

	if media == nil {
		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWrite(session.key)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	if slices.Contains(meta.Related, p.Id) {
		// Already added
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		response.WriteHeader(200)
		return
	}

	if len(meta.Related) >= RELATED_MEDIA_MAX_SIZE {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Related media max size reached: "+fmt.Sprint(RELATED_MEDIA_MAX_SIZE))
		return
	}

	meta.Related = append(meta.Related, p.Id)

	err = media.EndWrite(meta, session.key, false)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	GetVault().media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}

func api_relatedMediaRemove(response http.ResponseWriter, request *http.Request) {
	session := GetSessionFromRequest(request)

	if session == nil {
		ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, JSON_BODY_MAX_LENGTH)

	var p AlbumMediaAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	media := GetVault().media.AcquireMediaResource(media_id)

	if media == nil {
		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWrite(session.key)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	if !slices.Contains(meta.Related, p.Id) {
		// Not in related media
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		response.WriteHeader(200)
		return
	}

	newRelatedMedia := make([]uint64, 0)

	for _, id := range meta.Related {
		if id != p.Id {
			newRelatedMedia = append(newRelatedMedia, id)
		}
	}

	meta.Related = newRelatedMedia

	err = media.EndWrite(meta, session.key, false)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	GetVault().media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}

func api_relatedMediaMove(response http.ResponseWriter, request *http.Request) {
	session := GetSessionFromRequest(request)

	if session == nil {
		ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, JSON_BODY_MAX_LENGTH)

	var p AlbumMediaMoveAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	if media_id == p.Id {
		ReturnAPIError(response, 400, "NOT_SELF_ALLOWED", "Related media list cannot contain the media itself")
		return
	}

	media := GetVault().media.AcquireMediaResource(media_id)

	if media == nil {
		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWrite(session.key)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	if !slices.Contains(meta.Related, p.Id) && len(meta.Related) >= RELATED_MEDIA_MAX_SIZE {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Related media max size reached: "+fmt.Sprint(RELATED_MEDIA_MAX_SIZE))
		return
	}

	oldList := meta.Related

	position := p.Position

	if position < 0 {
		position = 0
	}

	if position > len(oldList) {
		position = len(oldList)
	}

	newRelatedMedia := make([]uint64, 0)

	j := 0 // Position in the new list

	for _, id := range oldList {
		if j == position {
			newRelatedMedia = append(newRelatedMedia, p.Id)
			j++
		}
		if id != p.Id {
			newRelatedMedia = append(newRelatedMedia, id)
			j++
		}
	}

	if position >= len(newRelatedMedia) {
		newRelatedMedia = append(newRelatedMedia, p.Id)
	}

	meta.Related = newRelatedMedia

	err = media.EndWrite(meta, session.key, false)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	GetVault().media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}

func api_relatedMediaSet(response http.ResponseWriter, request *http.Request) {
	session := GetSessionFromRequest(request)

	if session == nil {
		ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.CanWrite() {
		ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, JSON_BODY_MAX_LENGTH)

	var p AlbumSetListAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if p.List == nil {
		ReturnAPIError(response, 400, "INVALID_LIST", "Invalid list provided")
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	media := GetVault().media.AcquireMediaResource(media_id)

	if media == nil {
		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.StartWrite(session.key)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	if len(p.List) >= RELATED_MEDIA_MAX_SIZE {
		media.CancelWrite()
		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Related media max size reached: "+fmt.Sprint(RELATED_MEDIA_MAX_SIZE))
		return
	}

	for _, id := range p.List {
		if id == media_id {
			media.CancelWrite()
			GetVault().media.ReleaseMediaResource(media_id)

			ReturnAPIError(response, 400, "NOT_SELF_ALLOWED", "The related media list cannot contain the media itself")
			return
		}
	}

	meta.Related = utils.IdListPruneRepeatedElements(p.List)

	err = media.EndWrite(meta, session.key, false)

	if err != nil {
		LogError(err)

		GetVault().media.ReleaseMediaResource(media_id)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	GetVault().media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}
