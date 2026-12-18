package server

import (
	"context"
	"time"
)

type Gateway interface {
	// false == not found anything useful
	// true == start + duration
	Score(context.Context, string) (bool, time.Time, time.Duration)
}

type Source interface {
	Sound(context.Context) ([]byte, error)
}

type VAD interface {
	Detected() <-chan []byte
}

type STT interface {
	Text(context.Context, []byte) (string, error)
}

type Sink interface {
	Flush(context.Context, string) error
}
