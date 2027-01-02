// Account security API

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"net/http"
	"time"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api/tools"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	"github.com/pquerna/otp"
)

func api_getSecurityOptions(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsUser() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	securityOptions := session.GetAccountSecurityOptions()

	jsonResult, err := json.Marshal(securityOptions)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

type SetAccountSecurityOptionsBody struct {
	AuthConfirmationEnabled       bool   `json:"authConfirmation"`
	AuthConfirmationMethod        string `json:"authConfirmationMethod"`
	AuthConfirmationPeriodSeconds uint32 `json:"authConfirmationPeriodSeconds"`
}

func api_setSecurityOptions(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsUser() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	if !tools.HandleAuthConfirmation(response, request, session, false) {
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p SetAccountSecurityOptionsBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	if p.AuthConfirmationMethod != "pw" {
		p.AuthConfirmationMethod = "tfa"
	}

	user := session.GetUser()

	core.GetVault().Credentials.ChangeSecuritySettings(user, p.AuthConfirmationEnabled, p.AuthConfirmationMethod, p.AuthConfirmationPeriodSeconds)
	core.GetVault().Sessions.UpdateUserSessionsAuthConfirmation(user, p.AuthConfirmationEnabled, p.AuthConfirmationMethod, p.AuthConfirmationPeriodSeconds)

	err = core.GetVault().Credentials.SaveCredentials()

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	response.WriteHeader(200)
}

type TimeOtpParametersResult struct {
	Secret string `json:"secret"`
	Method string `json:"method"`
	Url    string `json:"url"`
	Image  string `json:"qr"`
}

const TFA_QR_SIZE_PIXELS = 256

func api_getParametersTwoFactorAuthTimeOtp(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsUser() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	issuer := request.URL.Query().Get("issuer")

	if issuer == "" {
		issuer = "PersonalMediaVault"
	}

	account := request.URL.Query().Get("account")

	if account == "" {
		account = session.GetUser()
	}

	algoStr := request.URL.Query().Get("algorithm")

	var algorithm otp.Algorithm

	switch algoStr {
	case "sha1", "":
		algorithm = otp.AlgorithmSHA1
	case "sha256":
		algorithm = otp.AlgorithmSHA256
	case "sha512":
		algorithm = otp.AlgorithmSHA512
	default:
		tools.ReturnAPIError(response, 400, "INVALID_ALGORITHM", "Invalid algorithm. Supported ones are: sha1, sha256, sha512")
		return
	}

	allowSkew := request.URL.Query().Get("skew") == "allow"

	periodStr := request.URL.Query().Get("period")

	var period uint

	switch periodStr {
	case "30":
		period = 30
	case "60", "":
		period = 60
	case "120":
		period = 30
	default:
		tools.ReturnAPIError(response, 400, "INVALID_PERIOD", "Invalid period. Supported ones are: 30, 60, 120")
		return
	}

	totpOptions := core.TimeOtpOptions{
		Algorithm:      algorithm,
		Period:         period,
		AllowClockSkew: allowSkew,
	}

	key, err := core.GenerateTimeOtpKey(issuer, account, &totpOptions)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	img, err := key.Image(TFA_QR_SIZE_PIXELS, TFA_QR_SIZE_PIXELS)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	imageBuf := new(bytes.Buffer)

	err = png.Encode(imageBuf, img)
	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	base64Img := base64.StdEncoding.EncodeToString(imageBuf.Bytes())

	result := TimeOtpParametersResult{
		Secret: key.Secret(),
		Method: totpOptions.ToMethodString(),
		Url:    key.URL(),
		Image:  "data:image/png;base64," + base64Img,
	}

	jsonResult, err := json.Marshal(result)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	tools.ReturnAPI_JSON(response, request, jsonResult)
}

type EnableTimeOtpBody struct {
	Secret            string `json:"secret"`
	Method            string `json:"method"`
	Password          string `json:"password"`
	TwoFactorAuthCode string `json:"code"`
}

func api_enableTwoFactorAuthTimeOtp(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsUser() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p EnableTimeOtpBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	tfaEnabled, _, _ := session.GetTwoFactorAuth()

	if tfaEnabled {
		tools.ReturnAPIError(response, 400, "TFA_ENABLED", "Two factor authentication is already enabled for your account")
		return
	}

	// Validate account password

	valid, _ := core.GetVault().Credentials.CheckPassword(session.GetUser(), p.Password)

	if !valid {
		tools.ReturnAPIError(response, 403, "INVALID_PASSWORD", "Invalid password.")
		return
	}

	// Validate TFA options

	tfaMethod := p.Method
	tfaKey := []byte(p.Secret)

	if len(tfaKey) == 0 {
		tools.ReturnAPIError(response, 400, "INVALID_TOTP_SECRET", "Invalid TOTP secret provided")
		return
	}

	_, err = core.ParseTimeOtpOptions(p.Method)

	if err != nil {
		tools.ReturnAPIError(response, 400, "INVALID_TOTP_OPTIONS", "Invalid TOTP options provided in the method field")
		return
	}

	valid = core.ValidateTwoFactorAuthCode(tfaMethod, tfaKey, p.TwoFactorAuthCode)

	if !valid {
		tools.ReturnAPIError(response, 400, "INVALID_TOTP_CODE", "Invalid TOTP code provided")
		return
	}

	user := session.GetUser()

	err = core.GetVault().Credentials.EnableTfa(user, tfaMethod, tfaKey, p.Password)

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	core.GetVault().Sessions.UpdateUserSessionsEnableTfa(user, tfaKey, tfaMethod)

	err = core.GetVault().Credentials.SaveCredentials()

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	response.WriteHeader(200)
}

type DisableTwoFactorAuthBody struct {
	TwoFactorAuthCode string `json:"code"`
}

func api_disableTwoFactorAuth(response http.ResponseWriter, request *http.Request) {
	session := tools.GetSessionFromRequest(request)

	if session == nil {
		tools.ReturnAPIError(response, 401, "UNAUTHORIZED", "You must provide a valid active session to use this API.")
		return
	}

	if !session.IsUser() {
		tools.ReturnAPIError(response, 403, "ACCESS_DENIED", "Your current session does not have permission to make use of this API.")
		return
	}

	request.Body = http.MaxBytesReader(response, request.Body, AUTH_API_BODY_MAX_LENGTH)

	var p DisableTwoFactorAuthBody

	err := json.NewDecoder(request.Body).Decode(&p)
	if err != nil {
		response.WriteHeader(400)
		return
	}

	tfaEnabled, tfaMethod, tfaKey := session.GetTwoFactorAuth()

	if !tfaEnabled {
		tools.ReturnAPIError(response, 400, "TFA_NOT_ENABLED", "Two factor authentication is not currently enabled for your account")
		return
	}

	clientIP := utils.GetClientIP(request)

	LAST_INVALID_PASSWORD_MU.Lock()
	now := time.Now().UnixMilli()
	lastFailure := LAST_INVALID_PASSWORD_MAP[clientIP]

	if now-lastFailure < core.AUTH_FAIL_COOLDOWN {
		LAST_INVALID_PASSWORD_MU.Unlock()
		tools.ReturnAPIError(response, 403, "COOLDOWN", "You must wait 5 seconds after your last failed login request.")
		return
	}

	valid := core.ValidateTwoFactorAuthCode(tfaMethod, tfaKey, p.TwoFactorAuthCode)

	if !valid {
		LAST_INVALID_PASSWORD_MAP[clientIP] = now
		LAST_INVALID_PASSWORD_MU.Unlock()
		utils.LogSecurity("[TFA Disable failed attempt] [From IP: " + utils.GetClientIP(request) + "] Failed to authorize two factor authentication disable request.")
		tools.ReturnAPIError(response, 403, "INVALID_CODE", "Invalid two factor authentication code.")
		return
	}

	LAST_INVALID_PASSWORD_MU.Unlock()

	user := session.GetUser()

	core.GetVault().Credentials.DisableTfa(user)
	core.GetVault().Sessions.UpdateUserSessionsDisableTfa(user)

	err = core.GetVault().Credentials.SaveCredentials()

	if err != nil {
		utils.LogError(err)

		tools.ReturnAPIError(response, 500, "INTERNAL_ERROR", "Internal server error, Check the logs for details.")
		return
	}

	response.WriteHeader(200)
}
