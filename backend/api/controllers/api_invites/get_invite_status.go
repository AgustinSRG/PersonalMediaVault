// API to get the invite status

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

// Controller for the API to get the invite code status
func ApiGetInviteCodeStatusController(response http.ResponseWriter, request *http.Request) {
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

	has_code, code, not_after, duration := core.GetVault().Invites.GetCodeByUser(session.GetUser())

	now := time.Now().UnixMilli()

	var expiration_remaining int64

	if now > not_after {
		expiration_remaining = 0
	} else {
		expiration_remaining = not_after - now
	}

	result := models.InviteStatusAPIResponse{
		HasCode:             has_code,
		Code:                code,
		Duration:            duration,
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
