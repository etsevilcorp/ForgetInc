package config

type config struct {
	STTEndpoint    string `toml:"stt"`
	SourceEndpoint string `toml:"source"`
	ScorerEndpoint string `toml:"scorer"`
	VADEndpoint    string `toml:"vad"`
	ModelEndpoint  string `toml:"model"`
}
