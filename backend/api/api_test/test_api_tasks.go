// API Test

package api_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	"github.com/AgustinSRG/PersonalMediaVault/backend/test_utils"
)

func Tasks_API_Test(server *httptest.Server, session string, t *testing.T) {
	ready := false

	for !ready {
		statusCode, bodyResponseBytes, err := test_utils.DoTestRequest(server, "GET", "/api/tasks", nil, session)

		if err != nil {
			t.Error(err)
			return
		}

		if statusCode != 200 {
			t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
		}

		taskList := make([]*core.TaskListInfoEntry, 0)

		err = json.Unmarshal(bodyResponseBytes, &taskList)

		if err != nil {
			t.Error(err)
			return
		}

		ready = len(taskList) == 0
	}
}
