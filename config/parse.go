package config

import (
	"fmt"
	"os"
	"time"

	"github.com/samber/oops"
)

func mustEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("got no %v when was expected", key)
	}

	return value, nil
}

func Parse(path string) (*config, error) {
	builder := oops.In("config parsing")

	STTEndpoint, err := mustEnv("STT_ENDPOINT")
	if err != nil {
		return nil, builder.Wrap(err)
	}

	sourceEndpoint, err := mustEnv("SOURCE_ENDPOINT")
	if err != nil {
		return nil, builder.Wrap(err)
	}

	scorerEndpoint, err := mustEnv("SCORER_ENDPOINT")
	if err != nil {
		return nil, builder.Wrap(err)
	}

	VADEndpoint, err := mustEnv("VAD_ENDPOINT")
	if err != nil {
		return nil, builder.Wrap(err)
	}

	modelEndpoint, err := mustEnv("MODEL_ENDPOINT")
	if err != nil {
		return nil, builder.Wrap(err)
	}

	STTModel, err := mustEnv("STT_MODEL")
	if err != nil {
		return nil, builder.Wrap(err)
	}

	var STTTimeout time.Duration
	STTTimeoutRaw := os.Getenv("STT_TIMEOUT")
	if STTTimeoutRaw == "" {
		STTTimeout = time.Minute
	} else {
		STTTimeout, err = time.ParseDuration(STTTimeoutRaw)
		if err != nil {
			return nil, err
		}
	}

	var sourceTimeout time.Duration
	sourceTimeoutRaw := os.Getenv("SOURCE_TIMEOUT")
	if sourceTimeoutRaw == "" {
		sourceTimeout = time.Minute
	} else {
		sourceTimeout, err = time.ParseDuration(sourceTimeoutRaw)
		if err != nil {
			return nil, err
		}
	}

	var scorerTimeout time.Duration
	scorerTimeoutRaw := os.Getenv("SCORER_TIMEOUT")
	if scorerTimeoutRaw == "" {
		scorerTimeout = time.Minute
	} else {
		scorerTimeout, err = time.ParseDuration(scorerTimeoutRaw)
		if err != nil {
			return nil, err
		}
	}

	var VADTimeout time.Duration
	VADTimeoutRaw := os.Getenv("VAD_TIMEOUT")
	if VADTimeoutRaw == "" {
		VADTimeout = time.Minute
	} else {
		VADTimeout, err = time.ParseDuration(VADTimeoutRaw)
		if err != nil {
			return nil, err
		}
	}

	var ModelTimeout time.Duration
	ModelTimeoutRaw := os.Getenv("MODEL_TIMEOUT")
	if ModelTimeoutRaw == "" {
		ModelTimeout = time.Minute
	} else {
		ModelTimeout, err = time.ParseDuration(ModelTimeoutRaw)
		if err != nil {
			return nil, err
		}
	}

	return &config{
		STTEndpoint: STTEndpoint,
		STTTimeout:  STTTimeout,
		STTToken:    os.Getenv("STTToken"),
		STTModel:    STTModel,

		SourceEndpoint: sourceEndpoint,
		SourceTimeout:  sourceTimeout,

		ScorerEndpoint: scorerEndpoint,
		ScorerTimeout:  scorerTimeout,

		VADEndpoint: VADEndpoint,
		VADTimeout:  VADTimeout,

		ModelEndpoint: modelEndpoint,
		ModelTimeout:  ModelTimeout,
	}, nil
}
