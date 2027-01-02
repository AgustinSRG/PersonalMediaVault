// API tools to generate responses

package tools

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/models"
	"github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Returns API standard JSON response
// response - HTTP response handler
// request - HTTP request handler
// result - JSON result
func ReturnAPI_JSON(response http.ResponseWriter, request *http.Request, result []byte) {
	hasher := sha256.New()
	hasher.Write(result)
	hash := hasher.Sum(nil)
	etag := hex.EncodeToString(hash)

	response.Header().Set("ETag", etag)
	response.Header().Set("Cache-Control", "no-cache")

	if request.Header.Get("If-None-Match") == etag {
		response.WriteHeader(304)
	} else {
		response.Header().Set("Content-Type", "application/json")
		response.WriteHeader(200)

		response.Write(result) //nolint:errcheck
	}
}

// Returns API standard error message
// response - HTTP response handler
// request - HTTP request handler
// status - HTTP status
// code - Error code
// message - Error message
func ReturnAPIError(response http.ResponseWriter, status int, code string, message string) {
	var m models.APIErrorResponse

	m.Code = code
	m.Message = message

	jsonRes, err := json.Marshal(m)

	if err != nil {
		utils.LogError(err)
		response.Header().Set("Cache-Control", "no-cache")
		response.WriteHeader(500)
		return
	}

	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-cache")
	response.WriteHeader(status)
	response.Write(jsonRes) //nolint:errcheck
}
