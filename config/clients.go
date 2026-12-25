package config

import (
	"net/http"

	"github.com/etsevilcorp/forgetinc/clients"
)

func (c config) NewSTT() clients.STT {
	return clients.STT{
		Client:   http.Client{Timeout: c.STTTimeout},
		Endpoint: c.STTEndpoint,
		ApiKey:   c.STTToken,
		Model:    c.STTModel,
	}
}

func (c config) NewSource() clients.Source {
	return clients.Source{
		Port: c.SourcePort,
	}
}
