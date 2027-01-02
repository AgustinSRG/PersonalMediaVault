// Disk usage API

package api_about

import (
	"encoding/json"
	"net/http"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/models"
	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	du "github.com/AgustinSRG/go-disk-usage"
)

// Controller for the disk usage API
func ApiGetDiskUsageController(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	result := models.DiskUsage{
		Usage:     0.0,
		Available: 0,
		Free:      0,
		Total:     0,
	}

	usage := du.NewDiskUsage(core.GetVault().Path)

	if usage != nil {
		result.Usage = usage.Usage() * 100
		result.Available = usage.Available()
		result.Free = usage.Free()
		result.Total = usage.Size()
	}

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
