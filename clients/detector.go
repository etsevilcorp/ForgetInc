package clients

import (
	"context"
	"io"
)

type Detector struct {
	dialer
}

type segment struct {
	Start      int     `json:"start_ms"`
	End        int     `json:"end_ms"`
	Confidence float64 `json:"confidence"`
}

type detection struct {
	ID       string    `json:"request_id"`
	Duration int       `json:"audio_duration_ms"`
	Segments []segment `json:"segments,omitempty"`
}

func Detected(ctx context.Context, rc io.ReadCloser) (<-chan io.Reader, error) {
	panic("unimplemented")
}
