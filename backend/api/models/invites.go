// Models for the invites API

package models

// Request body to login with invite code
type LoginWithInviteCodeBody struct {
	// The invite code
	Code string `json:"code"`
}

// Response containing the status of the current invite code
type InviteStatusAPIResponse struct {
	HasCode             bool   `json:"has_code"`
	Code                string `json:"code"`
	Duration            int64  `json:"duration"`
	ExpirationRemaining int64  `json:"expiration_remaining"`
}

// Request body to generate a new invite code
type GenerateInviteCodeBody struct {
	Duration string `json:"duration"`
}
