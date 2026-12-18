package server

import (
	"context"
	"io"
)

type Match struct {
	Found bool
	Part  string
}

type Scorer interface {
	// false == not found anything useful
	// true == start + duration
	Score(ctx context.Context, text string) (match Match, err error)
}

type Sourcer interface {
	Sound(context.Context) (<-chan io.ReadCloser, error)
}

type Detector interface {
	Detected(context.Context, io.ReadCloser) (<-chan io.Reader, error)
}

type Converter interface {
	SpeechToText(context.Context, io.Reader) (string, error)
}

type Flusher interface {
	Flush(context.Context, string) error
}
