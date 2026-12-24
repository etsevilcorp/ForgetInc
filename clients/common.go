package clients

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/samber/oops"
)

type dialer struct {
	Client   http.Client
	Endpoint string
	ApiKey   string
}

func (d dialer) Dial(ctx context.Context, method string, payload io.Reader) (io.ReadCloser, error) {
	start := time.Now()

	builder := oops.
		FromContext(ctx).
		In("dial").
		Tags("http").
		Since(start).
		With("endpoint", d.Endpoint).
		With("method", method)

	req, err := http.NewRequestWithContext(ctx, method, d.Endpoint, payload)
	if err != nil {
		return nil, builder.
			Code("dial_request_build").
			Wrapf(err, "build http request")
	}

	if d.ApiKey != "" {
		req.Header.Set("Authorization", "Bearer "+d.ApiKey)
	}
	builder = builder.Request(req, false)

	resp, err := d.Client.Do(req)
	if err != nil {
		return nil, builder.
			Code("dial_request_failed").
			Wrapf(err, "execute speech-to-text request")
	}

	if resp.StatusCode >= http.StatusBadRequest {
		err := builder.
			Response(resp, true).
			Code("dial_bad_status").
			Public("Called service is currently unavailable.").
			Hint("Is it up?").
			Errorf("unexpected status code: %d", resp.StatusCode)
		_ = resp.Body.Close()
		return nil, err
	}

	return resp.Body, nil
}
