// API routes

// cSpell:ignore Subrouter

package api

import (
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/controllers/api_about"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/controllers/api_auth"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/controllers/api_config"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/controllers/api_invites"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/controllers/api_tasks"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/controllers/assets"
	handlers "github.com/AgustinSRG/gorilla-handlers"
	"github.com/gorilla/mux"
)

// Registers API routes
func registerApiRoutes(router *mux.Router) {
	// Assets (get encrypted media files)

	router.HandleFunc("/assets/b/{mid:[0-9]+}/{asset:[0-9]+}/{filename}", assets.GetAssetSingleController).Methods("GET", "HEAD")
	router.HandleFunc("/assets/p/{mid:[0-9]+}/{asset:[0-9]+}/{filename}", assets.GetAssetMultiController).Methods("GET")
	router.HandleFunc("/assets/album_thumb/{asset:[0-9]+}/{filename}", assets.GetAlbumThumbnailController).Methods("GET", "HEAD")

	// API routes

	apiRouter := router.PathPrefix("/api/").Subrouter()
	apiRouter.Use(handlers.CompressHandler)

	// Auth API
	apiRouter.HandleFunc("/auth/login", api_auth.ApiLoginController).Methods("POST")
	apiRouter.HandleFunc("/auth/logout", api_auth.ApiLogoutController).Methods("POST")

	// Account API (changing credentials)
	apiRouter.HandleFunc("/account", api_getAccountContext).Methods("GET")

	apiRouter.HandleFunc("/account/username", api_getAccountContext).Methods("GET")
	apiRouter.HandleFunc("/account/username", api_changeUsername).Methods("POST")

	apiRouter.HandleFunc("/account/password", api_changePassword).Methods("POST")

	apiRouter.HandleFunc("/account/security", api_getSecurityOptions).Methods("GET")
	apiRouter.HandleFunc("/account/security", api_setSecurityOptions).Methods("POST")

	apiRouter.HandleFunc("/account/security/tfa/totp", api_getParametersTwoFactorAuthTimeOtp).Methods("GET")
	apiRouter.HandleFunc("/account/security/tfa/totp", api_enableTwoFactorAuthTimeOtp).Methods("POST")

	apiRouter.HandleFunc("/account/security/tfa/disable", api_disableTwoFactorAuth).Methods("POST")

	// Invite codes API
	apiRouter.HandleFunc("/invites", api_invites.ApiGetInviteCodeStatusController).Methods("GET")
	apiRouter.HandleFunc("/invites/sessions", api_invites.ApiListInviteCodeSessionsController).Methods("GET")
	apiRouter.HandleFunc("/invites/login", api_invites.ApiLoginWithInviteCodeController).Methods("POST")
	apiRouter.HandleFunc("/invites/generate", api_invites.ApiGenerateInviteCodeController).Methods("POST")
	apiRouter.HandleFunc("/invites/clear", api_invites.ApiClearInviteCodeController).Methods("POST")
	apiRouter.HandleFunc("/invites/sessions/{index}", api_invites.ApiDeleteInvitedSessionController).Methods("DELETE")

	// Admin API (Manage accounts)
	apiRouter.HandleFunc("/admin/accounts", api_getAccounts).Methods("GET")
	apiRouter.HandleFunc("/admin/accounts", api_createAccount).Methods("POST")
	apiRouter.HandleFunc("/admin/accounts/delete", api_deleteAccount).Methods("POST")
	apiRouter.HandleFunc("/admin/accounts/update", api_updateAccount).Methods("POST")
	apiRouter.HandleFunc("/admin/launcher/{tag}", api_checkLauncherTag).Methods("GET")

	// Media API
	apiRouter.HandleFunc("/media/{mid:[0-9]+}", api_getMedia).Methods("GET")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/albums", api_getMediaAlbums).Methods("GET")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/size_stats", api_getMediaSizeStats).Methods("GET")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/preview", api_getMediaPreview).Methods("GET")

	apiRouter.HandleFunc("/upload", api_uploadMedia).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/edit/title", api_editMediaTitle).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/edit/extra", api_editMediaExtraParams).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/edit/thumbnail", api_editMediaThumbnail).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/edit/notes", api_setImageNotes).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/edit/description", api_setDescription).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/edit/time_slices", api_editMediaTimelineSplices).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/related", api_getRelatedMedia).Methods("GET")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/related/add", api_relatedMediaAdd).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/related/remove", api_relatedMediaRemove).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/related/move", api_relatedMediaMove).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/related/set", api_relatedMediaSet).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/delete", api_deleteMedia).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/encode", api_mediaRequestEncode).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/replace", api_replaceMedia).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/pre_replace", api_replaceMediaPreCheck).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/resolution/add", api_mediaAddResolution).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/resolution/remove", api_mediaRemoveResolution).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/subtitles/set", api_addMediaSubtitles).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/subtitles/remove", api_removeMediaSubtitles).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/subtitles/rename", api_renameMediaSubtitles).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/audios/set", api_addMediaAudioTrack).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/audios/remove", api_removeMediaAudioTrack).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/audios/rename", api_renameMediaAudioTrack).Methods("POST")

	apiRouter.HandleFunc("/media/{mid:[0-9]+}/attachments/add", api_addMediaAttachment).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/attachments/rename", api_updateMediaAttachment).Methods("POST")
	apiRouter.HandleFunc("/media/{mid:[0-9]+}/attachments/remove", api_removeMediaAttachment).Methods("POST")

	// Search API
	apiRouter.HandleFunc("/search", api_searchMedia).Methods("GET")
	apiRouter.HandleFunc("/search/advanced", api_advancedSearch).Methods("GET")
	apiRouter.HandleFunc("/random", api_randomMedia).Methods("GET")

	// Tags API
	apiRouter.HandleFunc("/tags", api_getTags).Methods("GET")

	apiRouter.HandleFunc("/tags/add", api_tagMedia).Methods("POST")
	apiRouter.HandleFunc("/tags/remove", api_untagMedia).Methods("POST")

	apiRouter.HandleFunc("/tags/add_bulk", api_tagMediaBulk).Methods("POST")
	apiRouter.HandleFunc("/tags/remove_bulk", api_untagMediaBulk).Methods("POST")

	// Albums API
	apiRouter.HandleFunc("/albums", api_getAlbums).Methods("GET")
	apiRouter.HandleFunc("/albums/{id:[0-9]+}", api_getAlbum).Methods("GET")

	apiRouter.HandleFunc("/albums", api_createAlbum).Methods("POST")

	apiRouter.HandleFunc("/albums/{id:[0-9]+}/delete", api_deleteAlbum).Methods("POST")

	apiRouter.HandleFunc("/albums/{id:[0-9]+}/rename", api_renameAlbum).Methods("POST")

	apiRouter.HandleFunc("/albums/{id:[0-9]+}/set", api_setAlbumList).Methods("POST")

	apiRouter.HandleFunc("/albums/{id:[0-9]+}/add", api_albumAddMedia).Methods("POST")
	apiRouter.HandleFunc("/albums/{id:[0-9]+}/remove", api_albumRemoveMedia).Methods("POST")
	apiRouter.HandleFunc("/albums/{id:[0-9]+}/move", api_albumMoveMedia).Methods("POST")

	apiRouter.HandleFunc("/albums/{id:[0-9]+}/thumbnail", api_editAlbumThumbnail).Methods("POST")

	// Config API
	apiRouter.HandleFunc("/config", api_config.ApiGetConfigController).Methods("GET")
	apiRouter.HandleFunc("/config", api_config.ApiSetConfigController).Methods("POST")

	// Home page API
	apiRouter.HandleFunc("/home", api_listHomePageGroups).Methods("GET")
	apiRouter.HandleFunc("/home", api_createHomePageGroup).Methods("POST")
	apiRouter.HandleFunc("/home/{id:[0-9]+}/elements", api_getHomePageGroupElements).Methods("GET")
	apiRouter.HandleFunc("/home/{id:[0-9]+}/name", api_renameHomePageGroup).Methods("POST")
	apiRouter.HandleFunc("/home/{id:[0-9]+}/move", api_moveHomePageGroup).Methods("POST")
	apiRouter.HandleFunc("/home/{id:[0-9]+}/elements", api_setElementsHomePageGroup).Methods("POST")
	apiRouter.HandleFunc("/home/{id:[0-9]+}", api_deleteHomePageGroup).Methods("DELETE")

	// Tasks API
	apiRouter.HandleFunc("/tasks", api_tasks.ApiListTasksController).Methods("GET")
	apiRouter.HandleFunc("/tasks/{id:[0-9]+}", api_tasks.ApiGetTaskController).Methods("GET")

	// About API
	apiRouter.HandleFunc("/about", api_about.ApiAboutController).Methods("GET")
	apiRouter.HandleFunc("/about/disk_usage", api_about.ApiGetDiskUsageController).Methods("GET")

	// Semantic search API
	apiRouter.HandleFunc("/search/semantic", api_searchMediaSemantic).Methods("POST")
	apiRouter.HandleFunc("/search/semantic/encoder/text", api_searchMediaSemanticEncodeText).Methods("POST")
	apiRouter.HandleFunc("/search/semantic/encoder/image", api_searchMediaSemanticEncodeImage).Methods("POST")
	apiRouter.HandleFunc("/search/semantic/embeddings/{id:[0-9]+}", api_searchMediaSemanticGetMediaEmbeddings).Methods("GET")
}
