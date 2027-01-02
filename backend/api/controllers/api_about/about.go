// App information API

package api_about

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os/exec"
	"strings"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/models"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Expected response of the remote file containing the latest version
type LastReleaseFile struct {
	Version string `json:"version"`
}

// Controller for the about (app information) API
func ApiAboutController(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	result := models.AboutResult{
		Version:       utils.BACKEND_VERSION,
		LastRelease:   utils.BACKEND_VERSION,
		FFmpegVersion: "unknown",
	}

	// Fetch FFmpeg version

	var out_ffmpeg bytes.Buffer
	cmd := exec.Command(core.FFMPEG_BINARY_PATH, "-version")

	cmd.Stdout = &out_ffmpeg

	err := cmd.Run()

	if err != nil {
		utils.LogError(err)
	} else {
		first_line_parts := strings.Split(strings.Split(out_ffmpeg.String(), "\n")[0], " ")

		if len(first_line_parts) >= 3 {
			result.FFmpegVersion = first_line_parts[2]
		}
	}

	// Fetch latest release

	resp, err := http.Get("https://agustinsrg.github.io/pmv-site/last_release.json")

	if err != nil {
		utils.LogError(err)
	} else {
		var p LastReleaseFile

		err := json.NewDecoder(resp.Body).Decode(&p)

		if err != nil {
			utils.LogError(err)
		} else {
			result.LastRelease = p.Version
		}
	}

	// Response

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
