// Get task API

package api_tasks

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	"github.com/gorilla/mux"
)

// Controller for the API to get a task
func ApiGetTaskController(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	vars := mux.Vars(request)

	task_id, err := strconv.ParseUint(vars["id"], 10, 64)

	if err != nil {
		response.WriteHeader(400)
		return
	}

	taskInfo := core.GetVault().Tasks.GetTaskInfo(task_id)

	if taskInfo == nil {
		tools.ReturnAPIError(response, 404, "TASK_NOT_FOUND", "Task not found.")
		return
	}

	jsonResult, err := json.Marshal(taskInfo)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}
