// Login API

package api_auth

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/models"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Controller for the login API
func ApiLoginController(response http.ResponseWriter, request *http.Request) {
	clientIP := utils.GetClientIP(request)

	request.Body = http.MaxBytesReader(response, request.Body, tools.AUTH_API_BODY_MAX_LENGTH)

	var p models.LoginAPIBody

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
	tools.LAST_INVALID_PASSWORD_MU.Lock()
	now := time.Now().UnixMilli()
	lastFailure := tools.LAST_INVALID_PASSWORD_MAP[clientIP]

	if now-lastFailure < core.AUTH_FAIL_COOLDOWN {
		tools.LAST_INVALID_PASSWORD_MU.Unlock()
		tools.ReturnAPIError(response, 403, "COOLDOWN", "You must wait 5 seconds after your last failed login request.")
		return
	}

	// Check password

	valid, _ := core.GetVault().Credentials.CheckPassword(p.Username, p.Password)

	if !valid {
		tools.LAST_INVALID_PASSWORD_MAP[clientIP] = now
		tools.LAST_INVALID_PASSWORD_MU.Unlock()
		tools.ReturnAPIError(response, 403, "INVALID_CREDENTIALS", "Invalid credentials provided.")
		utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Failed login attempt with credentials. Username = " + p.Username)
		return
	}

	tools.LAST_INVALID_PASSWORD_MU.Unlock()

	key, cred_info, tfaKey, err := core.GetVault().Credentials.UnlockVault(p.Username, p.Password)

	if err != nil {
		utils.LogError(err)
		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	// Check two factor auth

	if cred_info.Tfa {
		if p.TwoFactorAuthCode == "" {
			tools.ReturnAPIError(response, 403, "TFA_REQUIRED", "Two factor authentication code is required")
			return
		}

		tools.LAST_INVALID_PASSWORD_MU.Lock()

		now := time.Now().UnixMilli()

		lastFailure := tools.LAST_INVALID_PASSWORD_MAP[clientIP]

		if now-lastFailure < core.AUTH_FAIL_COOLDOWN {
			tools.LAST_INVALID_PASSWORD_MU.Unlock()
			tools.ReturnAPIError(response, 403, "COOLDOWN", "You must wait 5 seconds after your last failed login request.")
			return
		}

		if !core.ValidateTwoFactorAuthCode(cred_info.TfaMethod, tfaKey, p.TwoFactorAuthCode) {
			tools.LAST_INVALID_PASSWORD_MAP[clientIP] = now
			tools.LAST_INVALID_PASSWORD_MU.Unlock()
			tools.ReturnAPIError(response, 403, "INVALID_TFA_CODE", "Invalid two factor authentication code.")
			utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Failed login attempt due to two factor authentication. Username = " + p.Username + ", TFA method: " + cred_info.TfaMethod)
			return
		}

		tools.LAST_INVALID_PASSWORD_MU.Unlock()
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
		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	var r models.LoginAPIResponse

	r.SessionId = s
	r.VaultFingerprint = core.GetVault().Credentials.GetFingerprint()

	jsonResult, err := json.Marshal(r)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Successful login with credentials. Username: " + p.Username)

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
