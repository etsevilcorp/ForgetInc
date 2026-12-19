package server

import (
	"context"
	"io"
	"sync"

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

			// detector manages context timout itself and closes reader
			detCh, err := pipe.detector.Detected(ctx, rc)
			if err != nil {
				return builder.Wrapf(err, "detection failed")
			}

			err = pipe.processDetected(ctx, detCh)
			if err != nil {
				return err
			}
		}
	}
}
func (pipe pipeliner) processDetected(ctx context.Context, ch <-chan io.Reader) error {
	builder := oops.In("process detected")
	resp := struct {
		errs []error
		m    sync.Mutex
	}{}

	var wg sync.WaitGroup
	for {
		select {
		case <-ctx.Done():
			wg.Wait()
			return oops.Join(resp.errs...)
		case r, ok := <-ch:
			if !ok {
				wg.Wait()
				return oops.Join(resp.errs...)
			}
			wg.Go(
				func() {
					text, err := pipe.converter.SpeechToText(ctx, r)
					if err != nil {
						resp.m.Lock()
						defer resp.m.Unlock()
						resp.errs = append(resp.errs, builder.Wrapf(err, "Speech To Text conversion failed"))
						return
					}

					match, err := pipe.scorer.Score(ctx, text)
					if err != nil {
						resp.m.Lock()
						defer resp.m.Unlock()
						resp.errs = append(resp.errs, builder.Wrapf(err, "couldn't give score to extracted text"))
						return
					}
					if !match.Found {
						return
					}

					err = pipe.flusher.Flush(ctx, match.Part)
					if err != nil {
						resp.m.Lock()
						defer resp.m.Unlock()
						resp.errs = append(resp.errs, builder.Wrapf(err, "couldn't flush found"))
						return
					}
				})
		}
	}
}
