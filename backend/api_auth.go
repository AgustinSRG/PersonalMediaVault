// Authentication API

package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

type LoginAPIBody struct {
	Username          string `json:"username"`
	Password          string `json:"password"`
	TwoFactorAuthCode string `json:"tfaCode"`
	Duration          string `json:"duration"`
}

type LoginAPIResponse struct {
	SessionId        string `json:"session_id"`
	VaultFingerprint string `json:"vault_fingerprint"`
}

var (
	LAST_INVALID_PASSWORD_MAP = make(map[string]int64)
	LAST_INVALID_PASSWORD_MU  = &sync.Mutex{}
)

func api_handleAuthLogin(response http.ResponseWriter, request *http.Request) {
	clientIP := utils.GetClientIP(request)

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p LoginAPIBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if len(p.Username) == 0 || len(p.Username) > 255 {
		response.WriteHeader(400)
		return
	}

	if len(p.Password) == 0 || len(p.Password) > 255 {
		response.WriteHeader(400)
		return
	}

	// Expiration time
	expirationTime := int64(core.SESSION_EXPIRATION_TIME_DAY)
	switch p.Duration {
	case "week":
		expirationTime = core.SESSION_EXPIRATION_TIME_WEEK
	case "month":
		expirationTime = core.SESSION_EXPIRATION_TIME_MONTH
	case "year":
		expirationTime = core.SESSION_EXPIRATION_TIME_YEAR
	}

	// Check last failure
	LAST_INVALID_PASSWORD_MU.Lock()
	now := time.Now().UnixMilli()
	lastFailure := LAST_INVALID_PASSWORD_MAP[clientIP]

	if now-lastFailure < core.AUTH_FAIL_COOLDOWN {
		LAST_INVALID_PASSWORD_MU.Unlock()
		ReturnAPIError(response, 403, "COOLDOWN", "You must wait 5 seconds after your last failed login request.")
		return
	}

	// Check password

	valid, _ := core.GetVault().Credentials.CheckPassword(p.Username, p.Password)

	if !valid {
		LAST_INVALID_PASSWORD_MAP[clientIP] = now
		LAST_INVALID_PASSWORD_MU.Unlock()
		ReturnAPIError(response, 403, "INVALID_CREDENTIALS", "Invalid credentials provided.")
		utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Failed login attempt with credentials. Username = " + p.Username)
		return
	}

	LAST_INVALID_PASSWORD_MU.Unlock()

	key, cred_info, tfaKey, err := core.GetVault().Credentials.UnlockVault(p.Username, p.Password)

	if err != nil {
		utils.LogError(err)
		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Check two factor auth

	if cred_info.Tfa {
		if p.TwoFactorAuthCode == "" {
			ReturnAPIError(response, 403, "TFA_REQUIRED", "Two factor authentication code is required")
			return
		}

		LAST_INVALID_PASSWORD_MU.Lock()

		now := time.Now().UnixMilli()

		lastFailure := LAST_INVALID_PASSWORD_MAP[clientIP]

		if now-lastFailure < core.AUTH_FAIL_COOLDOWN {
			LAST_INVALID_PASSWORD_MU.Unlock()
			ReturnAPIError(response, 403, "COOLDOWN", "You must wait 5 seconds after your last failed login request.")
			return
		}

		if !core.ValidateTwoFactorAuthCode(cred_info.TfaMethod, tfaKey, p.TwoFactorAuthCode) {
			LAST_INVALID_PASSWORD_MAP[clientIP] = now
			LAST_INVALID_PASSWORD_MU.Unlock()
			ReturnAPIError(response, 403, "INVALID_TFA_CODE", "Invalid two factor authentication code.")
			utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Failed login attempt due to two factor authentication. Username = " + p.Username + ", TFA method: " + cred_info.TfaMethod)
			return
		}

		LAST_INVALID_PASSWORD_MU.Unlock()
	}

	// Create session

	s, err := core.GetVault().Sessions.CreateSession(core.CreateSessionOptions{
		User:                    p.Username,
		Key:                     key,
		Root:                    cred_info.Root,
		Write:                   cred_info.Write,
		ExpirationTime:          expirationTime,
		InvitedBy:               "",
		Tfa:                     cred_info.Tfa,
		TfaKey:                  tfaKey,
		TfaMethod:               cred_info.TfaMethod,
		AuthConfirmationEnabled: cred_info.AuthConfirm,
		AuthConfirmationMethod:  cred_info.AuthConfirmMethod,
		AuthConfirmationPeriod:  cred_info.AuthConfirmPeriod,
	})

	if err != nil {
		utils.LogError(err)
		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	var r LoginAPIResponse

	r.SessionId = s
	r.VaultFingerprint = core.GetVault().Credentials.GetFingerprint()

	jsonResult, err := json.Marshal(r)

	if err != nil {
		utils.LogError(err)

		ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Successful login with credentials. Username: " + p.Username)

	ReturnAPI_JSON(response, request, jsonResult)
}

func api_handleAuthLogout(response http.ResponseWriter, request *http.Request) {
	session := GetSessionFromRequest(request)

	if session == nil {
		ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	core.GetVault().Sessions.CloseSession(session.GetId())

	response.WriteHeader(200)
}
