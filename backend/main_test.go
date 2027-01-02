// Main test (Integration)

package main

import (
	"sync"
	"testing"

	api_test "github.com/AgustinSRG/PersonalMediaVault/backend/api/api_test"
	"github.com/AgustinSRG/PersonalMediaVault/backend/test_utils"
)

func TestAPIIntegration(t *testing.T) {
	server, err := test_utils.GetTestServer()

	if err != nil {
		t.Error(err)
		return
	}

	defer server.Close()

	// Login

	session, _, err := api_test.LoginTest(server)

	if err != nil {
		t.Error(err)
		return
	}

	// Authenticated API tests

	wg := sync.WaitGroup{}

	wg.Add(1)
	t.Run("Account API", func(t *testing.T) {
		Account_API_Test(server, session, t)
		wg.Done()
	})

	wg.Add(1)
	t.Run("Admin API", func(t *testing.T) {
		Admin_API_Test(server, session, t)
		wg.Done()
	})

	wg.Add(1)
	t.Run("Media API", func(t *testing.T) {
		Media_API_Test(server, session, t)
		wg.Done()
	})

	wg.Add(1)
	t.Run("Tags API", func(t *testing.T) {
		Tags_API_Test(server, session, t)
		wg.Done()
	})

	wg.Add(1)
	t.Run("Tags API (bulk)", func(t *testing.T) {
		Tags_API_Bulk_Test(server, session, t)
		wg.Done()
	})

	wg.Add(1)
	t.Run("Search API", func(t *testing.T) {
		Search_API_Test(server, session, t)
		wg.Done()
	})

	wg.Add(1)
	t.Run("Albums API", func(t *testing.T) {
		Albums_API_Test(server, session, t)
		wg.Done()
	})

	wg.Add(1)
	t.Run("Config API", func(t *testing.T) {
		api_test.ConfigApiTest(server, session, t)
		wg.Done()
	})

	// Wait for API tests to finish before logging out

	wg.Wait()

	// Wait for tasks to finish

	wg2 := sync.WaitGroup{}

	wg2.Add(1)
	t.Run("Tasks API", func(t *testing.T) {
		api_test.TasksApiTest(server, session, t)
		wg2.Done()
	})

	wg2.Wait()

	// Logout

	err = api_test.LogoutTest(server, session)

	if err != nil {
		t.Error(err)
		return
	}
}
