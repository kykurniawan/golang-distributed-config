package poller

import (
	"log"
	"time"
)

type BackoffPoller struct {
	normalInterval time.Duration
	minBackoff     time.Duration
	maxBackoff     time.Duration
	currentBackoff time.Duration
}

func New(
	normalInterval time.Duration,
	minBackoff time.Duration,
	maxBackoff time.Duration,
) *BackoffPoller {
	return &BackoffPoller{
		normalInterval: normalInterval,
		minBackoff:     minBackoff,
		maxBackoff:     maxBackoff,
		currentBackoff: minBackoff,
	}
}

func (p *BackoffPoller) Run(task func() error) {
	go func() {
		for {
			err := task()
			if err != nil {
				log.Println("poll failed, retrying in", p.currentBackoff)

				time.Sleep(p.currentBackoff)
				p.increaseBackoff()
				continue
			}

			// success → reset backoff
			p.resetBackoff()
			time.Sleep(p.normalInterval)
		}
	}()
}

func (p *BackoffPoller) increaseBackoff() {
	p.currentBackoff *= 2
	if p.currentBackoff > p.maxBackoff {
		p.currentBackoff = p.maxBackoff
	}
}

func (p *BackoffPoller) resetBackoff() {
	p.currentBackoff = p.minBackoff
}
