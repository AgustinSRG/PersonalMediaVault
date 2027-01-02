// Error response model

package models

// API standard error response
type APIErrorResponse struct {
	Code    string `json:"code"`    // Error code
	Message string `json:"message"` // Error message
}
