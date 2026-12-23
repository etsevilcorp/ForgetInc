package config

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/samber/oops"
)

type STTClient struct {
	client   http.Client
	endpoint string
	apiKey   string
	model    string
}

type response struct {
	Text string `json:"text"`
}

func (c config) NewSTTClient() STTClient {
	return STTClient{
		client:   http.Client{Timeout: c.STTTimeout},
		endpoint: c.STTEndpoint,
		apiKey:   c.STTToken,
		model:    c.STTModel,
	}
}

func (stt STTClient) SpeechToText(ctx context.Context, r io.Reader) (string, error) {
	builder := oops.
		FromContext(ctx).
		In("speech-to-text").
		Tags("stt", "http").
		With("endpoint", stt.endpoint)

	var payload bytes.Buffer
	mw := multipart.NewWriter(&payload)

	if err := mw.WriteField("model", stt.model); err != nil {
		return "", builder.Code("stt_multipart_field").Wrapf(err, "write model field")
	}

	if err := mw.WriteField("title", "report"); err != nil {
		return "", builder.Code("stt_multipart_field").Wrapf(err, "write title field")
	}

	part, err := mw.CreateFormFile("file", "voice")
	if err != nil {
		return "", builder.Code("stt_multipart_file").Wrapf(err, "create form file")
	}
	if _, err := io.Copy(part, r); err != nil {
		return "", builder.Code("stt_audio_copy").Wrapf(err, "copy audio stream")
	}
	if err := mw.Close(); err != nil {
		return "", builder.Code("stt_multipart_close").Wrapf(err, "close multipart writer")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, stt.endpoint, &payload)
	if err != nil {
		return "", builder.Code("stt_request_build").Wrapf(err, "build http request")
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if stt.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+stt.apiKey)
	}

	builder = builder.Request(req, false)

	resp, err := stt.client.Do(req)
	if err != nil {
		return "", builder.Code("stt_request_failed").Wrapf(err, "execute speech-to-text request")
	}
	defer resp.Body.Close()

	builder = builder.Response(resp, true)

	if resp.StatusCode >= http.StatusBadRequest {
		return "", builder.
			Code("stt_bad_status").
			Public("Audio transcription service is currently unavailable.").
			Hint("Is audio transcription service up?").
			Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var text response
	if err := json.NewDecoder(resp.Body).Decode(&text); err != nil {
		return "", builder.Code("stt_decode_failed").Wrapf(err, "decode response json")
	}

	return text.Text, nil
}
