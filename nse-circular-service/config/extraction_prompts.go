package config

import (
	"context"
	"os"

	"gopkg.in/yaml.v3"
)

type ExtractionMapping struct {
	Pattern  string `yaml:"pattern"`
	DataType string `yaml:"data_type"`
	Prompt   string `yaml:"prompt"`
}

type ExtractionConfig struct {
	Mappings []ExtractionMapping `yaml:"mappings"`
}

var extractionConfig = &ExtractionConfig{}

type extractionConfigLoader struct{}

func (extractionConfigLoader) Name() string {
	return "extraction_prompts"
}

func (extractionConfigLoader) RootKey() string {
	return "" // Root level is the mappings
}

func (c extractionConfigLoader) Load(ctx context.Context) LoadFunc {
	return func(configMap any) error {
		// Read directly since it's a separate file and not in the nested structure like application/database
		data, err := os.ReadFile("config/extraction_prompts.yml")
		if err != nil {
			return err
		}

		updatedConfig := &ExtractionConfig{}
		if err := yaml.Unmarshal(data, updatedConfig); err != nil {
			return err
		}

		mux.Lock()
		extractionConfig = updatedConfig
		mux.Unlock()

		return nil
	}
}

func Extraction() ExtractionConfig {
	mux.RLock()
	defer mux.RUnlock()
	return *extractionConfig
}

// SetExtractionConfig is used for testing purposes
func SetExtractionConfig(cfg ExtractionConfig) {
	mux.Lock()
	defer mux.Unlock()
	extractionConfig = &cfg
}
