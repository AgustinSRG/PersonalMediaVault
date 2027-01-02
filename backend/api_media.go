// Media API

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	"github.com/gorilla/mux"
)

const MEDIA_TITLE_MAX_LENGTH = 255
const MEDIA_DESCRIPTION_MAX_LENGTH = 1024

// Gets media minified info (preview)
func GetMediaMinInfo(media_id uint64, session *core.ActiveSession, onDeletedItemFound func(uint64)) *core.MediaListAPIItem {
	info, deleted := core.GetVault().Media.GetPreviewCache().GetMediaPreview(media_id, session.GetKey())

	if deleted && onDeletedItemFound != nil {
		go onDeletedItemFound(media_id)
	}

	return info
}

// Gets media minified info (preview) for a single item in a list
// Runs in a co-routine
func GetMediaMinInfoListTask(list []uint64, session *core.ActiveSession, result []*core.MediaListAPIItem, index int, wg *sync.WaitGroup, onDeletedItemFound func(uint64)) {
	defer wg.Done()
	result[index] = GetMediaMinInfo(list[index], session, onDeletedItemFound)
}

// Gets media minified info (preview) for a list
// Uses co-routines
func GetMediaMinInfoList(list []uint64, session *core.ActiveSession, onDeletedItemFound func(uint64)) []*core.MediaListAPIItem {
	result := make([]*core.MediaListAPIItem, len(list))

	if len(list) == 0 {
		return result
	}

	wg := &sync.WaitGroup{}

	wg.Add(len(list))

	for i := range list {
		go GetMediaMinInfoListTask(list, session, result, i, wg, onDeletedItemFound)
	}

	wg.Wait()

	return result
}

type MediaAPIMetaResolution struct {
	Width  int32  `json:"width"`
	Height int32  `json:"height"`
	Fps    int32  `json:"fps"`
	Ready  bool   `json:"ready"`
	Url    string `json:"url"`
	Task   uint64 `json:"task"`
	Error  string `json:"error,omitempty"`
}

type MediaAPIMetaSubtitle struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Url  string `json:"url"`
}

type MediaAPIMetaAudio struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Url  string `json:"url"`
}

type MediaAPIMetaAttachment struct {
	Id   uint64 `json:"id"`
	Name string `json:"name"`
	Size uint64 `json:"size"`
	Url  string `json:"url"`
}

type MediaAPIMetaTimeSplit struct {
	Time float64 `json:"time"`
	Name string  `json:"name"`
}

type MediaAPIMetaResponse struct {
	Id   uint64         `json:"id"`
	Type core.MediaType `json:"type"`

	Title           string   `json:"title"`
	Tags            []uint64 `json:"tags"`
	UploadTimestamp int64    `json:"upload_time"`

	Thumbnail string `json:"thumbnail"`

	Duration float64 `json:"duration"`
	Width    int32   `json:"width"`
	Height   int32   `json:"height"`
	Fps      int32   `json:"fps"`

	Ready         bool   `json:"ready"`
	ReadyProgress int32  `json:"ready_p"`
	Encoded       bool   `json:"encoded"`
	Url           string `json:"url"`
	Task          uint64 `json:"task"`
	Error         string `json:"error,omitempty"`

	VideoPreviews         string  `json:"video_previews"`
	VideoPreviewsInterval float64 `json:"video_previews_interval"`

	Resolutions []MediaAPIMetaResolution `json:"resolutions"`

	Subtitles []MediaAPIMetaSubtitle `json:"subtitles"`

	Audios []MediaAPIMetaAudio `json:"audios"`

	Attachments []MediaAPIMetaAttachment `json:"attachments"`

	ForceStartBeginning bool `json:"force_start_beginning"`
	IsAnimation         bool `json:"is_anim"`

	TimeSlices []MediaAPIMetaTimeSplit `json:"time_slices"`

	HasImageNotes bool   `json:"img_notes"`
	ImageNotesURL string `json:"img_notes_url"`

	DescriptionURL string `json:"description_url"`

	HasRelated bool `json:"has_related,omitempty"`
}

func api_getMedia(response http.ResponseWriter, request *http.Request) {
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

	var result MediaAPIMetaResponse

	// Set result

	result.Id = media_id
	result.Type = meta.Type

	result.Title = meta.Title
	result.Tags = meta.Tags
	result.UploadTimestamp = meta.UploadTimestamp

	result.Duration = meta.MediaDuration
	result.Width = meta.Width
	result.Height = meta.Height
	result.Fps = meta.Fps

	// Thumbnail

	if meta.ThumbnailReady {
		result.Thumbnail = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.ThumbnailAsset) + "/thumbnail.jpg" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
	} else {
		result.Thumbnail = ""
	}

	// Original

	if meta.OriginalReady && meta.OriginalEncoded {
		result.Ready = true
		result.Encoded = true
		result.Task = meta.OriginalTask
		result.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.OriginalAsset) + "/original_" + fmt.Sprint(media_id) + "." + meta.OriginalExtension + "?fp=" + core.GetVault().Credentials.GetFingerprint()
	} else if meta.OriginalReady {
		result.Ready = true
		result.Encoded = false
		result.Task = meta.OriginalTask
		result.Error = meta.OriginalError
		result.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.OriginalAsset) + "/original_" + fmt.Sprint(media_id) + "." + meta.OriginalExtension + "?fp=" + core.GetVault().Credentials.GetFingerprint()
	} else {
		result.Ready = false
		result.ReadyProgress = core.GetVault().Media.GetProgress(media_id)
		result.Encoded = false
		result.Task = meta.OriginalTask
		result.Error = meta.OriginalError
		result.Url = ""
	}

	// Video previews

	if meta.PreviewsReady {
		result.VideoPreviewsInterval = meta.PreviewsInterval
		result.VideoPreviews = "/assets/p/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.PreviewsAsset) + "/preview_{INDEX}.jpg" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
	} else {
		result.VideoPreviewsInterval = 0
		result.VideoPreviews = ""
	}

	// Image notes

	if meta.HasImageNotes {
		result.HasImageNotes = true
		result.ImageNotesURL = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.ImageNotesAsset) + "/notes.json" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
	} else {
		result.HasImageNotes = false
		result.ImageNotesURL = ""
	}

	// Description

	if meta.HasDescription {
		result.DescriptionURL = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.DescriptionAsset) + "/description.txt" + "?fp=" + core.GetVault().Credentials.GetFingerprint()
	} else {
		result.DescriptionURL = ""
	}

	// Resolutions

	var resolutions []MediaAPIMetaResolution

	if meta.Resolutions != nil {
		resolutions = make([]MediaAPIMetaResolution, len(meta.Resolutions))
		for i := 0; i < len(meta.Resolutions); i++ {
			var r MediaAPIMetaResolution

			r.Width = meta.Resolutions[i].Width
			r.Height = meta.Resolutions[i].Height
			r.Fps = meta.Resolutions[i].Fps

			if meta.Resolutions[i].Ready {
				r.Ready = true
				r.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.Resolutions[i].Asset) + "/video." + meta.Resolutions[i].Extension + "?fp=" + core.GetVault().Credentials.GetFingerprint()
			} else {
				r.Ready = false
				r.Url = ""
				r.Task = meta.Resolutions[i].TaskId
				r.Error = meta.Resolutions[i].Error
			}

			resolutions[i] = r
		}
	} else {
		resolutions = make([]MediaAPIMetaResolution, 0)
	}

	sort.Slice(resolutions, func(i, j int) bool {
		areaI := resolutions[i].Width * resolutions[i].Height
		areaJ := resolutions[j].Width * resolutions[j].Height
		if areaI > areaJ {
			return true
		} else if areaI < areaJ {
			return false
		} else {
			return resolutions[i].Fps > resolutions[j].Fps
		}
	})

	result.Resolutions = resolutions

	// Subtitles

	var subtitles []MediaAPIMetaSubtitle

	if meta.Subtitles != nil {
		subtitles = make([]MediaAPIMetaSubtitle, len(meta.Subtitles))

		for i := 0; i < len(meta.Subtitles); i++ {
			var s MediaAPIMetaSubtitle

			s.Id = meta.Subtitles[i].Id
			s.Name = meta.Subtitles[i].Name

			s.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.Subtitles[i].Asset) + "/subrip.srt" + "?fp=" + core.GetVault().Credentials.GetFingerprint()

			subtitles[i] = s
		}
	} else {
		subtitles = make([]MediaAPIMetaSubtitle, 0)
	}

	result.Subtitles = subtitles

	// Audios

	var audios []MediaAPIMetaAudio

	if meta.Subtitles != nil {
		audios = make([]MediaAPIMetaAudio, len(meta.AudioTracks))

		for i := 0; i < len(meta.AudioTracks); i++ {
			var s MediaAPIMetaAudio

			s.Id = meta.AudioTracks[i].Id
			s.Name = meta.AudioTracks[i].Name

			s.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.AudioTracks[i].Asset) + "/audio.mp3" + "?fp=" + core.GetVault().Credentials.GetFingerprint()

			audios[i] = s
		}
	} else {
		audios = make([]MediaAPIMetaAudio, 0)
	}

	result.Audios = audios

	// Attachments

	var attachments []MediaAPIMetaAttachment

	if meta.Attachments != nil {
		attachments = make([]MediaAPIMetaAttachment, len(meta.Attachments))

		for i := 0; i < len(meta.Attachments); i++ {
			var s MediaAPIMetaAttachment

			s.Id = meta.Attachments[i].Asset

			s.Name = meta.Attachments[i].Name

			s.Size = meta.Attachments[i].Size

			s.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.Attachments[i].Asset) + "/" + url.PathEscape(meta.Attachments[i].Name) + "?fp=" + core.GetVault().Credentials.GetFingerprint()

			attachments[i] = s
		}
	} else {
		attachments = make([]MediaAPIMetaAttachment, 0)
	}

	result.Attachments = attachments

	// Extra

	result.ForceStartBeginning = meta.ForceStartBeginning
	result.IsAnimation = meta.IsAnimation

	// Related media

	result.HasRelated = len(meta.Related) > 0

	// Time slices

	var timeSlices []MediaAPIMetaTimeSplit

	if meta.Splits != nil {
		timeSlices = make([]MediaAPIMetaTimeSplit, len(meta.Splits))

		for i := 0; i < len(meta.Splits); i++ {
			var s MediaAPIMetaTimeSplit

			s.Time = meta.Splits[i].Time
			s.Name = meta.Splits[i].Name

			timeSlices[i] = s
		}
	} else {
		timeSlices = make([]MediaAPIMetaTimeSplit, 0)
	}

	result.TimeSlices = timeSlices

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

type AssetSizeAPIResponse struct {
	Id   uint64 `json:"id"`
	Type string `json:"type"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type MediaSizeAPIResponse struct {
	MetaSize  int64                  `json:"meta_size"`
	AssetSize []AssetSizeAPIResponse `json:"assets"`
}

func api_getMediaSizeStats(response http.ResponseWriter, request *http.Request) {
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

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		core.GetVault().Media.ReleaseMediaResource(media_id)
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	metaSize, err := media.GetMetadataSize()

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	var result MediaSizeAPIResponse

	result.MetaSize = metaSize
	result.AssetSize = make([]AssetSizeAPIResponse, 0)

	if meta.OriginalReady {
		result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
			Id:   meta.OriginalAsset,
			Type: core.ASSET_SINGLE_FILE,
			Name: "ORIGINAL",
			Size: 0,
		})
	}

	if meta.ThumbnailReady {
		result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
			Id:   meta.ThumbnailAsset,
			Type: core.ASSET_SINGLE_FILE,
			Name: "THUMBNAIL",
			Size: 0,
		})
	}

	if meta.PreviewsReady {
		result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
			Id:   meta.PreviewsAsset,
			Type: core.ASSET_MULTI_FILE,
			Name: "VIDEO_PREVIEWS",
			Size: 0,
		})
	}

	if meta.Resolutions != nil {
		for i := 0; i < len(meta.Resolutions); i++ {
			result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
				Id:   meta.Resolutions[i].Asset,
				Type: core.ASSET_SINGLE_FILE,
				Name: fmt.Sprintf("RESIZED_%vx%v:%v", meta.Resolutions[i].Width, meta.Resolutions[i].Height, meta.Resolutions[i].Fps),
				Size: 0,
			})
		}
	}

	if meta.Subtitles != nil {
		for i := 0; i < len(meta.Subtitles); i++ {
			result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
				Id:   meta.Subtitles[i].Asset,
				Type: core.ASSET_SINGLE_FILE,
				Name: fmt.Sprintf("SUBTITLES_%v", strings.ToUpper(meta.Subtitles[i].Id)),
				Size: 0,
			})
		}
	}

	if meta.AudioTracks != nil {
		for i := 0; i < len(meta.AudioTracks); i++ {
			result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
				Id:   meta.AudioTracks[i].Asset,
				Type: core.ASSET_SINGLE_FILE,
				Name: fmt.Sprintf("AUDIO_TRACK_%v", strings.ToUpper(meta.AudioTracks[i].Id)),
				Size: 0,
			})
		}
	}

	if meta.Attachments != nil {
		for i := 0; i < len(meta.Attachments); i++ {
			result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
				Id:   meta.Attachments[i].Asset,
				Type: core.ASSET_SINGLE_FILE,
				Name: fmt.Sprintf("ATTACHMENT: %v", strings.ToUpper(meta.Attachments[i].Name)),
				Size: 0,
			})
		}
	}

	if meta.HasImageNotes {
		result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
			Id:   meta.ImageNotesAsset,
			Type: core.ASSET_SINGLE_FILE,
			Name: "IMG_NOTES",
			Size: 0,
		})
	}

	if meta.HasDescription {
		result.AssetSize = append(result.AssetSize, AssetSizeAPIResponse{
			Id:   meta.DescriptionAsset,
			Type: core.ASSET_SINGLE_FILE,
			Name: "DESCRIPTION",
			Size: 0,
		})
	}

	for i := 0; i < len(result.AssetSize); i++ {
		found, asset_path, asset_lock := media.AcquireAsset(result.AssetSize[i].Id, result.AssetSize[i].Type)

		if !found {
			continue
		}

		asset_lock.StartRead() // Start reading the asset

		stats, err := os.Stat(asset_path)

		if err != nil {
			asset_lock.EndRead()
			continue
		}

		asset_lock.EndRead()

		result.AssetSize[i].Size = stats.Size()
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

type MediaPreviewAPIResponse struct {
	Url string `json:"url"`
}

func api_getMediaPreview(response http.ResponseWriter, request *http.Request) {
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

	if meta.Type != core.MediaTypeVideo {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media is not a video")
		return
	}

	hasPreview := false
	previewWidth := int32(0)
	previewAsset := uint64(0)
	previewExtension := ".mp4"

	if meta.OriginalReady && meta.OriginalEncoded {
		hasPreview = true
		previewAsset = meta.OriginalAsset
		previewExtension = meta.OriginalExtension
		previewWidth = meta.Width
	}

	for _, res := range meta.Resolutions {
		if res.Ready && (!hasPreview || res.Width < previewWidth) {
			hasPreview = true
			previewAsset = res.Asset
			previewExtension = res.Extension
			previewWidth = res.Width
		}
	}

	if !hasPreview {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Preview not available")
		return
	}

	var result MediaPreviewAPIResponse

	result.Url = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(previewAsset) + "/preview_" + fmt.Sprint(media_id) + "." + previewExtension + "?fp=" + core.GetVault().Credentials.GetFingerprint()

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

func api_getMediaAlbums(response http.ResponseWriter, request *http.Request) {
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

	albumsData, err := core.GetVault().Albums.ReadData(session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	albums := make([]uint64, 0)

	if albumsData.Albums != nil {
		for id, album := range albumsData.Albums {
			if album.HasMedia(media_id) {
				albums = append(albums, id)
			}
		}
	}

	// Response

	jsonResult, err := json.Marshal(albums)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

type MediaAPIEditTitleBody struct {
	Title string `json:"title"`
}

func api_editMediaTitle(response http.ResponseWriter, request *http.Request) {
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

	var p MediaAPIEditTitleBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if len(p.Title) == 0 || len(p.Title) > MEDIA_TITLE_MAX_LENGTH {
		tools.ReturnAPIError(response, 400, "INVALID_TITLE", "Invalid title provided")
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

	meta.Title = p.Title

	err = media.EndWrite(meta, session.GetKey(), false)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	// Clear cache

	core.GetVault().Media.GetPreviewCache().RemoveEntryOrMarkInvalid(media_id)

	response.WriteHeader(200)
}

type MediaAPIEditExtraParams struct {
	ForceStartBeginning *bool `json:"force_start_beginning"`
	IsAnimation         *bool `json:"is_anim"`
}

func api_editMediaExtraParams(response http.ResponseWriter, request *http.Request) {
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

	var p MediaAPIEditExtraParams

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

	if p.ForceStartBeginning != nil {
		meta.ForceStartBeginning = *p.ForceStartBeginning
	}

	if p.IsAnimation != nil {
		meta.IsAnimation = *p.IsAnimation
	}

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

func api_editMediaTimelineSplices(response http.ResponseWriter, request *http.Request) {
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

	var p []MediaAPIMetaTimeSplit

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if p == nil {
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

	timeSplits := make([]core.MediaSplit, 0)

	for i := 0; i < len(p) && i < 1024; i++ {
		timeSplits = append(timeSplits, core.MediaSplit{
			Time: p[i].Time,
			Name: LimitStringSize(p[i].Name, 80),
		})
	}

	meta.Splits = timeSplits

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

func api_mediaRequestEncode(response http.ResponseWriter, request *http.Request) {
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

	// Check for unattended encoded assets

	// Check original

	if meta.OriginalReady && !meta.OriginalEncoded {
		// Check task

		task_info := core.GetVault().Tasks.GetTaskInfo(meta.OriginalTask)

		if task_info == nil {
			// Task crashed or was never spawned, make a new one

			meta.OriginalTask = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_ORIGINAL, nil, false)
		}
	} else if meta.OriginalReady && meta.OriginalEncoded {
		meta.OriginalEncoded = false
		meta.OriginalTask = core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_ORIGINAL, nil, false)
	}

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

type ApiMediaResolutionBody struct {
	Width  int32 `json:"width"`
	Height int32 `json:"height"`
	Fps    int32 `json:"fps"`
}

func api_mediaAddResolution(response http.ResponseWriter, request *http.Request) {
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

	var p ApiMediaResolutionBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if p.Width <= 0 || p.Height <= 0 {
		response.WriteHeader(400)
		return
	}

	if p.Fps <= 0 {
		p.Fps = 1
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

	if meta.Type != core.MediaTypeVideo && meta.Type != core.MediaTypeImage {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)
		tools.ReturnAPIError(response, 400, "NOT_SUPPORTED", "This feature is not supported for the media type. Only for videos and images.")
		return
	}

	if meta.Type == core.MediaTypeImage {
		p.Fps = 1
	}

	if meta.Resolutions == nil {
		meta.Resolutions = make([]core.MediaResolution, 0)
	}

	if meta.FindResolution(p.Width, p.Height, p.Fps) != -1 {
		media.CancelWrite()
		core.GetVault().Media.ReleaseMediaResource(media_id)
		tools.ReturnAPIError(response, 400, "DUPLICATED_RESOLUTION", "Duplicated resolution.")
		return
	}

	// Spawn task

	task_id := core.GetVault().Tasks.AddTask(session, media_id, core.TASK_ENCODE_RESOLUTION, &core.UserConfigResolution{
		Width:  p.Width,
		Height: p.Height,
		Fps:    p.Fps,
	}, false)

	// Save resolution

	resolution := core.MediaResolution{
		Width:     p.Width,
		Height:    p.Height,
		Fps:       p.Fps,
		Ready:     false,
		Asset:     0,
		Extension: "",
		TaskId:    task_id,
	}

	meta.Resolutions = append(meta.Resolutions, resolution)

	err = media.EndWrite(meta, session.GetKey(), true)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Media.ReleaseMediaResource(media_id)

	var result MediaAPIMetaResolution

	result.Width = p.Width
	result.Height = p.Height
	result.Fps = p.Fps
	result.Ready = false
	result.Task = task_id
	result.Url = ""

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

func api_mediaRemoveResolution(response http.ResponseWriter, request *http.Request) {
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

	var p ApiMediaResolutionBody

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

	if meta.Resolutions == nil {
		meta.Resolutions = make([]core.MediaResolution, 0)
	}

	res_index := meta.FindResolution(p.Width, p.Height, p.Fps)

	if res_index >= 0 {
		r := meta.Resolutions[res_index]

		if r.Ready {
			// Remove asset
			core.GetVault().AssetDeletionManager.DeleteMediaAsset(media_id, r.Asset, core.ASSET_SINGLE_FILE)
		} else {
			// Kill Task
			core.GetVault().Tasks.KillTask(r.TaskId)
		}

		// Remove resolution from metadata
		meta.RemoveResolution(res_index)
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

func api_deleteMedia(response http.ResponseWriter, request *http.Request) {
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

	media := core.GetVault().Media.AcquireMediaResource(media_id)

	if media == nil {
		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	meta, err := media.ReadMetadata(session.GetKey())

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	if meta == nil {
		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 404, "NOT_FOUND", "Media not found")
		return
	}

	// Untag

	if meta.Tags != nil {
		for i := 0; i < len(meta.Tags); i++ {
			err, _ = core.GetVault().Tags.UnTagMedia(media_id, meta.Tags[i], session.GetKey())

			if err != nil {
				utils.LogError(err)

				core.GetVault().Media.ReleaseMediaResource(media_id)

				tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
				return
			}
		}
	}

	// Remove from main index
	main_index, err := core.GetVault().Index.StartWrite()

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	_, _, err = main_index.File.RemoveValue(media_id)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Index.CancelWrite(main_index)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	err = core.GetVault().Index.EndWrite(main_index)

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Remove from albums

	err = core.GetVault().Albums.OnMediaDelete(media_id, session.GetKey())

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Remove from home page

	err = core.GetVault().HomePage.OnElementDelete(session.GetKey(), core.HomePageElement{
		ElementType: core.HOME_PAGE_ELEMENT_TYPE_MEDIA,
		Id:          media_id,
	})

	if err != nil {
		utils.LogError(err)

		core.GetVault().Media.ReleaseMediaResource(media_id)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Remove from semantic search index

	semanticSearch := core.GetVault().SemanticSearch

	if semanticSearch != nil && semanticSearch.GetStatus().Available {
		semanticSearch.RequestMediaIndexRemoval(media_id, session.GetKey(), true)
	}

	// Delete
	media.Delete()

	core.GetVault().Media.ReleaseMediaResource(media_id)

	// Clear cache

	core.GetVault().Media.GetPreviewCache().RemoveEntryOrMarkInvalid(media_id)

	// Kill any task pending for that media
	core.GetVault().Tasks.KillTaskByMedia(media_id)

	response.WriteHeader(200)
}
