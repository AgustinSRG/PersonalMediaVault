// API to login with invite code

package api_invites

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/models"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Controller for the API to login with invite code
func ApiLoginWithInviteCodeController(response http.ResponseWriter, request *http.Request) {
	clientIP := utils.GetClientIP(request)

	var p models.LoginWithInviteCodeBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if p.Code == "" {
		tools.ReturnAPIError(response, 400, "INVALID_CODE", "The code must not be blank.")
		return
	}

	if len(p.Code) != 6 {
		tools.ReturnAPIError(response, 400, "INVALID_CODE", "The code must be 6 characters long.")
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

	// Check code
	valid, invitedBy, key, duration := core.GetVault().Invites.UseCode(p.Code)

	if !valid {
		tools.LAST_INVALID_PASSWORD_MAP[clientIP] = now
		tools.LAST_INVALID_PASSWORD_MU.Unlock()
		utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Failed login attempt with an invite code")
		tools.ReturnAPIError(response, 403, "INVALID_CODE", "Invalid code provided.")
		return
	}

	tools.LAST_INVALID_PASSWORD_MU.Unlock()

	s, err := core.GetVault().Sessions.CreateSession(core.CreateSessionOptions{
		User:           "",
		Key:            key,
		Root:           false,
		Write:          false,
		ExpirationTime: duration,
		InvitedBy:      invitedBy,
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

	utils.LogSecurity("[LOGIN] [From IP: " + utils.GetClientIP(request) + "] Successful login with invite code. Invited By: " + invitedBy)

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
