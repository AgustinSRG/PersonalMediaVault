// Test HTTP server

package test_utils

import (
	"net/http/httptest"
)

func GetTestServer() (*httptest.Server, error) {
	err := InitializeTestVault()
	if err != nil {
		return nil, err
	}
	return httptest.NewServer(apiRouter), nil
}
