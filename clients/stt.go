package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/samber/oops"
)

type STT struct {
	dialer
	Model string
}

type response struct {
	Text string `json:"text"`
}

func (stt STT) SpeechToText(ctx context.Context, r io.Reader) (string, error) {
	builder := oops.
		FromContext(ctx).
		In("speech-to-text").
		Tags("stt", "http").
		With("endpoint", stt.Endpoint)

	var payload bytes.Buffer
	mw := multipart.NewWriter(&payload)

	if err := mw.WriteField("model", stt.Model); err != nil {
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

	body, err := stt.Dial(ctx, http.MethodPost, &payload)
	if err != nil {
		return "", builder.Code("stt_dial_fail").Wrapf(err, "dial of stt service failed")
	}
	defer body.Close()

	var text response
	if err := json.NewDecoder(body).Decode(&text); err != nil {
		return "", builder.Code("stt_decode_failed").Wrapf(err, "decode response json")
	}

	return text.Text, nil
}
