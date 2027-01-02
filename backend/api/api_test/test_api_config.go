// API Test

package api_test

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"testing"

	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	"github.com/AgustinSRG/PersonalMediaVault/backend/test_utils"
)

func ConfigApiTest(server *httptest.Server, session string, t *testing.T) {
	// Read config

	statusCode, bodyResponseBytes, err := test_utils.DoTestRequest(server, "GET", "/api/config", nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	res := core.UserConfig{}

	err = json.Unmarshal(bodyResponseBytes, &res)

	if err != nil {
		t.Error(err)
		return
	}

	// Update config

	initialPassword := os.Getenv("VAULT_INITIAL_PASSWORD")

	if initialPassword == "" {
		initialPassword = core.VAULT_DEFAULT_PASSWORD
	}

	res.CustomTitle = "Test title"
	res.MaxTasks = 2

	body, err := json.Marshal(res)

	if err != nil {
		t.Error(err)
		return
	}

	statusCode, _, err = test_utils.DoTestRequestWithConfirmation(server, "POST", "/api/config", body, session, initialPassword, "")

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	// Check config changes

	statusCode, bodyResponseBytes, err = test_utils.DoTestRequest(server, "GET", "/api/config", nil, session)

	if err != nil {
		t.Error(err)
		return
	}

	if statusCode != 200 {
		t.Error(test_utils.ErrorMismatch("StatusCode", fmt.Sprint(statusCode), "200"))
	}

	res2 := core.UserConfig{}

	err = json.Unmarshal(bodyResponseBytes, &res2)

	if err != nil {
		t.Error(err)
		return
	}

	if res2.MaxTasks != 2 {
		t.Error(test_utils.ErrorMismatch("MaxTasks", fmt.Sprint(res2.MaxTasks), fmt.Sprint(2)))
	}

	if res2.CustomTitle != "Test title" {
		t.Error(test_utils.ErrorMismatch("CustomTitle", res2.CustomTitle, "Test title"))
	}
}
