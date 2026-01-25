package main

import (
	"log"
	"time"

	"distributed/agent/internal/config"
	"distributed/agent/internal/controller"
	"distributed/agent/internal/poller"
	"distributed/agent/internal/state"
	"distributed/agent/internal/worker"

	"github.com/joho/godotenv"
)

func init() {
	// Load env from file if exists
	if err := godotenv.Load(); err == nil {
		log.Println("Loaded .env file")
	}
}

func main() {
	controllerURL := config.ControllerURL
	workerURL := config.WorkerURL
	agentSecret := config.AgentSecret

	if controllerURL == "" || workerURL == "" || agentSecret == "" {
		log.Fatal("CONTROLLER_URL, WORKER_URL, and AGENT_SECRET are required")
	}

	controllerClient := controller.New(controllerURL, config.AgentSecret)
	workerClient := worker.New(workerURL)

	cache := &state.ConfigCache{}

	reg, err := controllerClient.Register()
	if err != nil {
		log.Fatal("register failed:", err)
	}

	log.Println("Agent registered:", reg.AgentID)

	normalInterval := time.Duration(reg.PollIntervalSeconds) * time.Second

	p := poller.New(
		normalInterval,
		1*time.Second,
		30*time.Second,
	)

	p.Run(func() error {
		cfg, etag, err := controllerClient.GetConfig(cache.ETag)
		if err != nil {
			return err
		}

		// 304 Not Modified
		if cfg == nil {
			return nil
		}

		log.Println("Config changed, updating worker")

		if err := workerClient.UpdateConfig(cfg.URL); err != nil {
			return err
		}

		cache.Update(cfg.Version, cfg.URL, etag)
		return nil
	})

	select {}
}
