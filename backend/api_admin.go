// Accounts admin API

package main

import (
	"encoding/json"
	"net/http"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	"github.com/gorilla/mux"
)

func api_getAccounts(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsRoot() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	accounts := core.GetVault().Credentials.GetAccountsInfo()

	jsonResult, err := json.Marshal(accounts)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

type ApiAdminCreateAccountBody struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Write    bool   `json:"write"`
}

func api_createAccount(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsRoot() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	if !tools.HandleAuthConfirmation(response, request, session, false) {
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p ApiAdminCreateAccountBody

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
		tools.ReturnAPIError(response, 400, "PASSWORD_INVALID", "Invalid password.")
		return
	}

	// Check username
	exists := core.GetVault().Credentials.CheckUserExists(p.Username)

	if exists {
		tools.ReturnAPIError(response, 400, "USERNAME_IN_USE", "The username is already in use.")
		return
	}

	err = core.GetVault().Credentials.InitAccountCredentials(p.Username, p.Password, session.GetKey(), p.Write)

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

	permissionsStr := "Read Only"

	if p.Write {
		permissionsStr = "Read & Write"
	}

	utils.LogSecurity("[ADMIN] [From IP: " + utils.GetClientIP(request) + "] Created account. Permissions: " + permissionsStr + ". Username: " + p.Username)

	response.WriteHeader(200)
}

type ApiAdminUpdateAccountBody struct {
	Username    string `json:"username"`
	NewUsername string `json:"newUsername"`
	Write       bool   `json:"write"`
}

func api_updateAccount(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsRoot() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	if !tools.HandleAuthConfirmation(response, request, session, false) {
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p ApiAdminUpdateAccountBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	// Check username
	exists := core.GetVault().Credentials.CheckUserExists(p.Username)

	if !exists {
		tools.ReturnAPIError(response, 404, "USER_NOT_FOUND", "User not found")
		return
	}

	// Check new username

	changedUsername := p.NewUsername != "" && p.NewUsername != p.Username

	if changedUsername {
		if len(p.NewUsername) == 0 || len(p.NewUsername) > 255 {
			tools.ReturnAPIError(response, 400, "USERNAME_INVALID", "Invalid username.")
			return
		}

		existsNew := core.GetVault().Credentials.CheckUserExists(p.NewUsername)

		if existsNew {
			tools.ReturnAPIError(response, 400, "USERNAME_IN_USE", "The username is already in use.")
			return
		}
	}

	// Update new username

	if changedUsername {
		err = core.GetVault().Credentials.ChangeUsername(p.Username, p.NewUsername)

		if err != nil {
			utils.LogError(err)
			tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
			return
		}

		utils.LogSecurity("[ADMIN] [From IP: " + utils.GetClientIP(request) + "] Updated account username. Old username: " + p.Username + ". New username: " + p.NewUsername)

		p.Username = p.NewUsername
	}

	// Update permissions

	err = core.GetVault().Credentials.UpdateWritePermission(p.Username, p.Write)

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

	core.GetVault().Sessions.UpdateUserSessionsWritePermission(p.Username, p.Write)

	permissionsStr := "Read Only"

	if p.Write {
		permissionsStr = "Read & Write"
	}

	utils.LogSecurity("[ADMIN] [From IP: " + utils.GetClientIP(request) + "] Updated account. Permissions: " + permissionsStr + ". Username: " + p.Username)

	response.WriteHeader(200)
}

type ApiAdminDeleteAccountBody struct {
	Username string `json:"username"`
}

func api_deleteAccount(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsRoot() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	if !tools.HandleAuthConfirmation(response, request, session, false) {
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p ApiAdminDeleteAccountBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	// Check username
	exists := core.GetVault().Credentials.CheckUserExists(p.Username)

	if !exists {
		tools.ReturnAPIError(response, 404, "USER_NOT_FOUND", "User not found")
		return
	}

	err = core.GetVault().Credentials.RemoveAccount(p.Username)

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

	core.GetVault().Sessions.RemoveUserSessions(p.Username)
	core.GetVault().Invites.ClearCode(p.Username)

	utils.LogSecurity("[ADMIN] [From IP: " + utils.GetClientIP(request) + "] Deleted account. Username: " + p.Username)

	response.WriteHeader(200)
}

var (
	LAUNCHER_TAG = ""
)

func api_checkLauncherTag(response http.ResponseWriter, request *http.Request) {
	vars := mux.Vars(request)

	if vars["tag"] == LAUNCHER_TAG {
		response.WriteHeader(200)
		return
	}

	response.WriteHeader(404)
}
