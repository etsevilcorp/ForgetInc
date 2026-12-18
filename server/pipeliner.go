package server

import (
	"context"

	"github.com/samber/oops"
)

type pipeliner struct {
	sourcer   Sourcer
	detector  Detector
	converter Converter
	scorer    Scorer
	flusher   Flusher
}

func (pipe pipeliner) Start(ctx context.Context) error {
	builder := oops.In("start")

	c, err := pipe.sourcer.Sound(ctx)
	if err != nil {
		return builder.With("at", "pre-start").Wrapf(err, "pipeline start failed")
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case rc, ok := <-c:
			if !ok {
				return nil
			}

			detCh, err := pipe.detector.Detected(ctx, rc)
			if err != nil {
				return builder.Wrapf(err, "detection failed")
			}

			for {
				r, ok := <-detCh
				if !ok {
					if ctx.Err() != nil {
						return nil
					}
					return builder.Errorf("couldn't get value from channel")
				}

				text, err := pipe.converter.SpeechToText(ctx, r)
				if err != nil {
					return builder.Wrapf(err, "Speech To Text conversion failed")
				}

				match, err := pipe.scorer.Score(ctx, text)
				if err != nil {
					return builder.Wrapf(err, "couldn't give score to extracted text")
				}
				if !match.Found {
					continue
				}

				err = pipe.flusher.Flush(ctx, match.Part)
				if err != nil {
					return builder.Wrapf(err, "couldn't flush found")
				}
			}

		}

	}
}
