package config

import "os"

var (
	AgentSecret  = os.Getenv("AGENT_SECRET")
	AdminSecret  = os.Getenv("ADMIN_SECRET")
	DatabasePath = os.Getenv("DATABASE_PATH")
)
