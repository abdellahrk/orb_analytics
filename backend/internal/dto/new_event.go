package dto

type NewEvent struct {
	EventType string `json:"eventType"`
	URL       string `json:"url"`
	Referrer  string `json:"referrer"`
	SessionID string `json:"sessionId"`
	PublicKey string `json:"publicKey"`
}
