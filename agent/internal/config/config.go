package config

import "os"

var (
	ControllerURL = os.Getenv("CONTROLLER_URL")
	WorkerURL     = os.Getenv("WORKER_URL")
	AgentSecret   = os.Getenv("AGENT_SECRET")
)
