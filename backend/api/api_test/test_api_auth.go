// API Test

package api_test

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/models"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	"github.com/AgustinSRG/PersonalMediaVault/backend/test_utils"
)

func LoginTest(server *httptest.Server) (session string, fingerprint string, e error) {
	initialUser := os.Getenv("VAULT_INITIAL_USER")

	if initialUser == "" {
		initialUser = core.VAULT_DEFAULT_USER
	}

	initialPassword := os.Getenv("VAULT_INITIAL_PASSWORD")

	if initialPassword == "" {
		initialPassword = core.VAULT_DEFAULT_PASSWORD
	}

	body, err := json.Marshal(models.LoginAPIBody{
		Username: initialUser,
		Password: initialPassword,
	})

	if err != nil {
		return "", "", err
	}

	statusCode, bodyResponseBytes, err := test_utils.DoTestRequest(server, "POST", "/api/auth/login", body, "")

	if err != nil {
		return "", "", err
	}

	if statusCode != 200 {
		return "", "", errors.New("Authentication failed")
	}

	bodyResponse := models.LoginAPIResponse{}

	err = json.Unmarshal(bodyResponseBytes, &bodyResponse)

	if err != nil {
		return "", "", err
	}

	return bodyResponse.SessionId, bodyResponse.VaultFingerprint, nil
}

func LogoutTest(server *httptest.Server, session string) (e error) {
	_, _, err := test_utils.DoTestRequest(server, "POST", "/api/auth/logout", nil, session)

	return err
}
