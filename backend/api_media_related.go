// Related media API

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/gorilla/mux"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Max size for related media
const RELATED_MEDIA_MAX_SIZE = 256

// API response for related media
type MediaAPIRelatedResponse struct {
	// Self list item
	Self *core.MediaListAPIItem `json:"self"`

	// Related media
	Related []*core.MediaListAPIItem `json:"related,omitempty"`
}

func api_getRelatedMedia(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	vars := mux.Vars(request)

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.ReadMetadata(session.GetKey())

	core.GetVault().Media.ReleaseMediaResource(media_id)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	var result MediaAPIRelatedResponse

	result.Self = &core.MediaListAPIItem{
		Id:       meta.Id,
		Type:     meta.Type,
		Title:    meta.Title,
		Tags:     meta.Tags,
		Duration: meta.MediaDuration,
	}

	if meta.ThumbnailReady {
		result.Self.Thumbnail = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.ThumbnailAsset) + "/thumbnail.jpg" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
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
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

func onDeletedRelatedMediaItem(session *core.ActiveSession, mid uint64, relatedMediaId uint64) {
	media := core.GetVault().Media.AcquireMediaResource(mid)

	if media == nil {
		return
	}

	meta, err := media.StartWrite(session.GetKey())

	if err != nil {
		core.GetVault().Media.ReleaseMediaResource(mid)

		utils.LogError(err)

		return
	}

	if meta == nil {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(mid)

		return
	}

	if len(meta.Related) == 0 {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(mid)

		return
	}

	newRelated := make([]uint64, 0)

	for _, id := range meta.Related {
		if id != relatedMediaId {
			newRelated = append(newRelated, id)
		}
	}

	meta.Related = newRelated

	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(mid)

		return
	}

	core.GetVault().Media.ReleaseMediaResource(mid)
}

func api_relatedMediaAdd(response http.ResponseWriter, request *http.Request) {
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

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	if media_id == p.Id {
		tools.ReturnAPIError(response, 400, "NOT_SELF_ALLOWED", "Related media list cannot contain the media itself")
		return
	}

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

	if slices.Contains(meta.Related, p.Id) {
		// Already added
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)

		response.WriteHeader(200)
		return
	}

	if len(meta.Related) >= RELATED_MEDIA_MAX_SIZE {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Related media max size reached: "+fmt.Sprint(RELATED_MEDIA_MAX_SIZE))
		return
	}

	meta.Related = append(meta.Related, p.Id)

	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}

func api_relatedMediaRemove(response http.ResponseWriter, request *http.Request) {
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

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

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

	if !slices.Contains(meta.Related, p.Id) {
		// Not in related media
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)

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

	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}

func api_relatedMediaMove(response http.ResponseWriter, request *http.Request) {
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

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	if media_id == p.Id {
		tools.ReturnAPIError(response, 400, "NOT_SELF_ALLOWED", "Related media list cannot contain the media itself")
		return
	}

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

	if !slices.Contains(meta.Related, p.Id) && len(meta.Related) >= RELATED_MEDIA_MAX_SIZE {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Related media max size reached: "+fmt.Sprint(RELATED_MEDIA_MAX_SIZE))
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

	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}

func api_relatedMediaSet(response http.ResponseWriter, request *http.Request) {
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

	media_id, err := strconv.ParseUint(vars["mid"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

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

	if len(p.List) >= RELATED_MEDIA_MAX_SIZE {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 400, "MAX_SIZE_REACHED", "Related media max size reached: "+fmt.Sprint(RELATED_MEDIA_MAX_SIZE))
		return
	}

	for _, id := range p.List {
		if id == media_id {
			media.CancelWrite()
			core.GetVault().Media.ReleaseMediaResource(media_id)

			tools.ReturnAPIError(response, 400, "NOT_SELF_ALLOWED", "The related media list cannot contain the media itself")
			return
		}
	}

	meta.Related = utils.IdListPruneRepeatedElements(p.List)

	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	response.WriteHeader(200)
}
