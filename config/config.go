package config

import "time"

type config struct {
	STTEndpoint string
	STTTimeout  time.Duration
	STTToken    string
	STTModel    string

	SourceEndpoint string
	SourceTimeout  time.Duration

	ScorerEndpoint string
	ScorerTimeout  time.Duration

	VADEndpoint string
	VADTimeout  time.Duration

	ModelEndpoint string
	ModelTimeout  time.Duration
}
