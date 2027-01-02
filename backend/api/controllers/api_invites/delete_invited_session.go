// API to delete an invited session

package api_invites

import (
	"net/http"
	"strconv"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	"github.com/gorilla/mux"
)

// Controller of the API to delete an invited session
func ApiDeleteInvitedSessionController(response http.ResponseWriter, request *http.Request) {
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

	vars := mux.Vars(request)

	index, err := strconv.ParseUint(vars["index"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	core.GetVault().Sessions.RemoveInviteSession(session.GetUser(), index)

	response.WriteHeader(200)
}
