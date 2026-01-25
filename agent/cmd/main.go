package main

import (
	"log"
	"os"
	"time"

	"distributed/agent/internal/controller"
	"distributed/agent/internal/poller"
	"distributed/agent/internal/state"
	"distributed/agent/internal/worker"
)

func main() {
	controllerURL := os.Getenv("CONTROLLER_URL")
	workerURL := os.Getenv("WORKER_URL")

	if controllerURL == "" || workerURL == "" {
		log.Fatal("CONTROLLER_URL and WORKER_URL are required")
	}

	controllerClient := controller.New(controllerURL, "agent-secret")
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
