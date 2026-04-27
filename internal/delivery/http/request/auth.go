package request

type LoginRequest struct {
	Platform       string `json:"platform"`
	PlatformUserID string `json:"platformUserId"`
}
