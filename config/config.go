package config

import "time"

type config struct {
	STTEndpoint string
	STTTimeout  time.Duration

	SourceEndpoint string
	SourceTimeout  time.Duration

	ScorerEndpoint string
	ScorerTimeout  time.Duration

	VADEndpoint string
	VADTimeout  time.Duration

	ModelEndpoint string
	ModelTimeout  time.Duration
}
