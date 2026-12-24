package config

import "testing"

func TestOpenAIModel(t *testing.T) {
	t.Setenv("OPENAI_MODEL", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OpenAIModel != "gpt-6-luna" {
		t.Errorf("default model = %q, want gpt-6-luna", cfg.OpenAIModel)
	}

	t.Setenv("OPENAI_MODEL", "other-model")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OpenAIModel != "other-model" {
		t.Errorf("model = %q, want the OPENAI_MODEL value", cfg.OpenAIModel)
	}
}
