package controller

type RegisterResponse struct {
	AgentID             string `json:"agent_id"`
	PollURL             string `json:"poll_url"`
	PollIntervalSeconds int    `json:"poll_interval_seconds"`
}

type ConfigResponse struct {
	Version int64  `json:"version"`
	URL     string `json:"url"`
}
