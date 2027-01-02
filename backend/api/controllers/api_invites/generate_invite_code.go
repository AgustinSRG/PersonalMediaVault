// API to generate an invite code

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

// Max number of invited sessions per user
const DEFAULT_INVITE_LIMIT = 10

// Controller for the API to generate an invite code
func ApiGenerateInviteCodeController(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsUser() {
		// Invited users cannot invite
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	config, err := core.GetVault().Config.Read(session.GetKey())

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	inviteLimit := int(config.InviteLimitPerUser)

	if inviteLimit <= 0 {
		inviteLimit = DEFAULT_INVITE_LIMIT
	}

	currentInvites := len(core.GetVault().Sessions.FindInviteSessions(session.GetUser()))

	if currentInvites >= inviteLimit {
		tools.ReturnAPIError(response, 400, "LIMIT", "You reached the limit of invite codes for your account.")
		return
	}

	var p models.GenerateInviteCodeBody

	err = json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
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

	code, not_after, err := core.GetVault().Invites.GenerateCode(session.GetUser(), session.GetKey(), expirationTime)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	now := time.Now().UnixMilli()

	var expiration_remaining int64

	if now > not_after {
		expiration_remaining = 0
	} else {
		expiration_remaining = not_after - now
	}

	result := models.InviteStatusAPIResponse{
		HasCode:             true,
		Code:                code,
		Duration:            expirationTime,
		ExpirationRemaining: expiration_remaining,
	}

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
