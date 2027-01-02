// Auth API models

package models

// Request body to login with password
type LoginAPIBody struct {
	Username          string `json:"username"`
	Password          string `json:"password"`
	TwoFactorAuthCode string `json:"tfaCode"`
	Duration          string `json:"duration"`
}

// Response body after successful login
type LoginAPIResponse struct {
	SessionId        string `json:"session_id"`
	VaultFingerprint string `json:"vault_fingerprint"`
}
