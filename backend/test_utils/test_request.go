// Test utils to send requests to the test server

package test_utils

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

// Performs a request against the test server
// server - The test server
// method - The HTTP method (POST / GET / DELETE)
// path - The API path
// body - The body to send, or nil
// session - The session token
// Returns the status code and the response body
func DoTestRequest(server *httptest.Server, method string, path string, body []byte, session string) (statusCode int, bodyResponse []byte, e error) {
	return DoTestRequestWithConfirmation(server, method, path, body, session, "", "")
}

// Performs a request against the test server (with auth confirmation)
// server - The test server
// method - The HTTP method (POST / GET / DELETE)
// path - The API path
// body - The body to send, or nil
// session - The session token
// pwConfirmation - User password (for confirmation)
// tfaConfirmation - TFA code (for confirmation)
// Returns the status code and the response body
func DoTestRequestWithConfirmation(server *httptest.Server, method string, path string, body []byte, session string, pwConfirmation string, tfaConfirmation string) (statusCode int, bodyResponse []byte, e error) {
	client := server.Client()

	pathSpl := strings.Split(path, "?")

	actualPath := path
	query := ""

	if len(pathSpl) == 2 {
		actualPath = pathSpl[0]
		query = pathSpl[1]
	}

	apiURL, err := url.JoinPath(server.URL, actualPath)

	if query != "" {
		apiURL = apiURL + "?" + query
	}

	if err != nil {
		return 0, nil, err
	}

	var bodyReader io.Reader = nil

	if body != nil {
		bodyReader = bytes.NewReader(body)
	}

	req, err := http.NewRequest(method, apiURL, bodyReader)

	if err != nil {
		return 0, nil, err
	}

	req.Header.Set("x-session-token", session)

	if len(pwConfirmation) > 0 {
		req.Header.Set("x-auth-confirmation-pw", pwConfirmation)
	}

	if len(tfaConfirmation) > 0 {
		req.Header.Set("x-auth-confirmation-tfa", tfaConfirmation)
	}

	resp, err := client.Do(req)

	if err != nil {
		return 0, nil, err
	}

	defer resp.Body.Close() //nolint:errcheck

	bodyData, err := io.ReadAll(resp.Body)

	if err != nil {
		return 0, nil, err
	}

	return resp.StatusCode, bodyData, nil
}

// Performs a request against the test server (with range header)
// server - The test server
// session - The session token
// method - The HTTP method (POST / GET / DELETE)
// path - The API path
// rangeHeader - The range header
// Returns the status code, the response header and the response body
func DoTestRangeRequest(server *httptest.Server, session string, method string, path string, rangeHeader string) (statusCode int, head http.Header, bodyResponse []byte, e error) {
	client := server.Client()

	pathSpl := strings.Split(path, "?")

	actualPath := path
	query := ""

	if len(pathSpl) == 2 {
		actualPath = pathSpl[0]
		query = pathSpl[1]
	}

	apiURL, err := url.JoinPath(server.URL, actualPath)

	if query != "" {
		apiURL = apiURL + "?" + query
	}

	if err != nil {
		return 0, nil, nil, err
	}

	req, err := http.NewRequest(method, apiURL, nil)

	if err != nil {
		return 0, nil, nil, err
	}

	req.Header.Set("x-session-token", session)
	req.Header.Set("Range", rangeHeader)

	resp, err := client.Do(req)

	if err != nil {
		return 0, nil, nil, err
	}

	defer resp.Body.Close() //nolint:errcheck

	bodyData, err := io.ReadAll(resp.Body)

	if err != nil {
		return 0, nil, nil, err
	}

	return resp.StatusCode, resp.Header, bodyData, nil
}
