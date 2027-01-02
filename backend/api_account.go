// Account API

package main

import (
	"encoding/json"
	"net/http"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

type AccountContextAPIResponse struct {
	Username              string `json:"username"`
	Root                  bool   `json:"root"`
	Write                 bool   `json:"write"`
	Title                 string `json:"title"`
	Logo                  string `json:"logo"`
	Style                 string `json:"css"`
	Version               string `json:"version"`
	SemanticSearchEnabled bool   `json:"semanticSearch,omitempty"`
}

type ChangeUsernameBody struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ChangePasswordBody struct {
	Password    string `json:"password"`
	OldPassword string `json:"old_password"`
}

func api_getAccountContext(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	user, root, write := session.GetContextDetails()

	config, err := core.GetVault().Config.Read(session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	var result AccountContextAPIResponse

	result.Username = user
	result.Root = root
	result.Write = write

	result.Title = config.CustomTitle
	result.Logo = config.CustomLogo
	result.Style = config.CustomCSS
	result.Version = BACKEND_VERSION
	result.SemanticSearchEnabled = core.GetVault().SemanticSearch != nil

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

func api_changeUsername(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsRoot() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	if !tools.HandleAuthConfirmation(response, request, session, true) {
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p ChangeUsernameBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if len(p.Username) == 0 || len(p.Username) > 255 {
		tools.ReturnAPIError(response, 400, "USERNAME_INVALID", "Invalid username.")
		return
	}

	if len(p.Password) == 0 || len(p.Password) > 255 {
		tools.ReturnAPIError(response, 403, "INVALID_PASSWORD", "Invalid password.")
		return
	}

	// Check password
	valid, _ := core.GetVault().Credentials.CheckPassword(session.GetUser(), p.Password)

	if !valid {
		tools.ReturnAPIError(response, 403, "INVALID_PASSWORD", "Invalid password.")
		return
	}

	// Check username
	exists := core.GetVault().Credentials.CheckUserExists(p.Username)

	if exists {
		tools.ReturnAPIError(response, 400, "USERNAME_IN_USE", "The username is already in use.")
		return
	}

	// Change username
	user := session.GetUser()

	err = core.GetVault().Credentials.ChangeUsername(user, p.Username)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	err = core.GetVault().Credentials.SaveCredentials()

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Sessions.ChangeUsername(user, p.Username)
	core.GetVault().Invites.ChangeUsername(user, p.Username)

	response.WriteHeader(200)
}

func api_changePassword(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsUser() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	if !tools.HandleAuthConfirmation(response, request, session, true) {
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p ChangePasswordBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if len(p.OldPassword) == 0 || len(p.OldPassword) > 255 {
		response.WriteHeader(400)
		return
	}

	if len(p.Password) == 0 || len(p.Password) > 255 {
		response.WriteHeader(400)
		return
	}

	// Check password
	user := session.GetUser()

	valid, _ := core.GetVault().Credentials.CheckPassword(user, p.OldPassword)

	if !valid {
		tools.ReturnAPIError(response, 403, "INVALID_PASSWORD", "Invalid password.")
		return
	}

	// Change password
	err = core.GetVault().Credentials.ChangePassword(user, p.OldPassword, p.Password)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	err = core.GetVault().Credentials.SaveCredentials()

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	response.WriteHeader(200)
}
