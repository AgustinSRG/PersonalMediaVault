// API to clear the current invite code

package api_invites

import (
	"net/http"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
)

// Controller of the API to clear the current invite code
func ApiClearInviteCodeController(response http.ResponseWriter, request *http.Request) {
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

	core.GetVault().Invites.ClearCode(session.GetUser())

	response.WriteHeader(200)
}
