package config

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"log"

	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"
)

var configLoaders = []Config{
	&applicationConfigLoader{},
	&databaseConfigLoader{},
	&extractionConfigLoader{},
}

var validate = validator.New()
var modifier = modifiers.New()
var mux = &sync.RWMutex{}

type LoadFunc = func(any) error

type Config interface {
	Load(ctx context.Context) LoadFunc
	Name() string
	RootKey() string
}

func Init(ctx context.Context) {
	log.Printf("Initializing config...")

	loadSecrets("config/secrets.properties")

	for _, loader := range configLoaders {
		loadConf(ctx, loader)
	}
}

func loadSecrets(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("Warning: failed to read secrets file at %s: %v", path, err)
		return
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			os.Setenv(parts[0], parts[1])
		}
	}
}

func loadConf(ctx context.Context, c Config) {
	fileName := fmt.Sprintf("config/local/%s.yml", c.Name())
	data, err := os.ReadFile(fileName)
	if err != nil {
		log.Printf("Failed to read config file %s: %v", fileName, err)
		return
	}

	expanded := os.ExpandEnv(string(data))

	var rootMap map[string]any
	if err := yaml.Unmarshal([]byte(expanded), &rootMap); err != nil {
		log.Printf("Failed to unmarshal yaml for %s: %v", c.Name(), err)
		return
	}

	configMap, ok := rootMap[c.RootKey()]
	if !ok {
		log.Printf("Warning: root key %s not found in %s", c.RootKey(), fileName)
		configMap = rootMap // fallback
	}

	loadFunc := c.Load(ctx)
	if err := loadFunc(configMap); err != nil {
		panic(err)
	}
}

func load[T, K any](ctx context.Context, c Config, src T, dst K) error {
	srcYaml, err := yaml.Marshal(src)
	if err != nil {
		return err
	}
	
	err = yaml.Unmarshal(srcYaml, &dst)
	if err != nil {
		return err
	}

	if modifyError := modifier.Struct(ctx, dst); modifyError != nil {
		return modifyError
	}

	if configErrors := validate.Struct(dst); configErrors != nil {
		return configErrors
	}
	return nil
}
