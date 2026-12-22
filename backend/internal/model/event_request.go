package model

type EventRequest struct {
	EventType string `json:"eventType"`
	URL       string `json:"url"`
	Referrer  string `json:"referrer"`
	SessionID string `json:"sessionId"`
	ProjectKey string `json:"projectKey"`
	Properties map[string]any `json:"properties"`
}
