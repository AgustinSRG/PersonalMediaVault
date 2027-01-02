// API authentication tools

package tools

import (
	"net/http"
	"sync"

	"github.com/AgustinSRG/PersonalMediaVault/backend/core"
)

var (
	// Map to keep track of invalid password attempts
	LAST_INVALID_PASSWORD_MAP = make(map[string]int64)

	// Mutex to access LAST_INVALID_PASSWORD_MAP
	LAST_INVALID_PASSWORD_MU = &sync.Mutex{}
)

// Finds session from request headers
// request - HTTP request
// Returns the reference to the session, or nil if unauthorized
func GetSessionFromRequest(request *http.Request) *core.ActiveSession {
	sessionToken := request.Header.Get("x-session-token")

	return core.GetVault().Sessions.FindSession(sessionToken)
}

// Finds session from request headers
// Uses cookie if header not set
// Use only for GET requests, to avoid CSRF
// request - HTTP request
// Returns the reference to the session, or nil if unauthorized
func GetSessionFromRequestCookie(request *http.Request) *core.ActiveSession {
	sessionToken := request.Header.Get("x-session-token")

	if sessionToken != "" {
		return core.GetVault().Sessions.FindSession(sessionToken)
	}

	sessionToken = request.URL.Query().Get("session_token")

	if sessionToken != "" {
		return core.GetVault().Sessions.FindSession(sessionToken)
	}

	sessionCookieName := "st-" + core.GetVault().Credentials.GetFingerprint()

	cookie, err := request.Cookie(sessionCookieName)

	if err != nil || cookie == nil {
		return nil
	}

	return core.GetVault().Sessions.FindSession(cookie.Value)
}

// Handles auth confirmation for an API
// response - The response
// request - The request
// session - The session
// onlyTfa - True in case only two factor authentication confirmation is needed
// Returns true only in case of success. It this function returns false, the API handler must return
func HandleAuthConfirmation(response http.ResponseWriter, request *http.Request, session *core.ActiveSession, onlyTfa bool) bool {
	password := request.Header.Get("x-auth-confirmation-pw")
	tfaCode := request.Header.Get("x-auth-confirmation-tfa")

	success, cooldown, requiredMethod := session.CheckAuthConfirmation(core.GetVault(), password, tfaCode, onlyTfa)

	if success {
		return true
	}

	if cooldown {
		ReturnAPIError(response, 403, "COOLDOWN", "Auth confirmation is in cooldown")
		return false
	}

	if requiredMethod == "tfa" {
		if len(tfaCode) == 0 {
			ReturnAPIError(response, 403, "AUTH_CONFIRMATION_REQUIRED_TFA", "Auth confirmation is required: Include the two factor authentication code")
		} else {
			ReturnAPIError(response, 403, "INVALID_TFA_CODE", "Invalid two factor authentication code")
		}
	} else {
		if len(password) == 0 {
			ReturnAPIError(response, 403, "AUTH_CONFIRMATION_REQUIRED_PW", "Auth confirmation is required: Include the account password")
		} else {
			ReturnAPIError(response, 403, "INVALID_PASSWORD", "Invalid account password")
		}
	}

	return false
}
