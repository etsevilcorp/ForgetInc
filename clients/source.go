package clients

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/etsevilcorp/forgetinc/logger"
	"github.com/samber/oops"
)

type Source struct {
	Port string
}

type bodyWrapper struct {
	body      io.ReadCloser
	done      chan struct{}
	closeOnce *sync.Once // you know something real is happening when this lib pulls up
}

func (bw bodyWrapper) Read(p []byte) (n int, err error) {
	return bw.body.Read(p)
}

func (bw bodyWrapper) Close() error {
	var err error
	bw.closeOnce.Do(func() {
		close(bw.done)
		err = bw.body.Close()
	})

	return err
}

func (s Source) Sound(ctx context.Context) (<-chan io.ReadCloser, error) {
	builder := oops.
		FromContext(ctx).
		In("source").
		Tags("source", "http").
		With("port", s.Port)

	log, ok := logger.FromContext(ctx)
	if !ok {
		return nil, builder.Code("missing_logger").New("no logger")
	}

	ch := make(chan io.ReadCloser)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "you are being sourced")
		done := make(chan struct{})

		ch <- &bodyWrapper{
			body:      r.Body,
			done:      done,
			closeOnce: new(sync.Once),
		}

		fmt.Fprintln(w, "you were sourced")

		<-done
	})

	srv := http.Server{
		Addr:    ":" + s.Port,
		Handler: mux,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Error("sourcing server failed", logger.Error(builder.Code("source_listen_failed").Wrap(err)))
		}
	}()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("couldn't shutdown sourcing server", logger.Error(builder.Code("source_shutdown_failed").Wrap(err)))
		}
	}()

	return ch, nil
}
