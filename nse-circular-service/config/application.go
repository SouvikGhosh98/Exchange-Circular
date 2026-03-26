package config

import (
	"context"
	"sync"

	"nse-circular-service/config/models"
)

var applicationConfig = &models.ApplicationConfig{}
var once = sync.Once{}

type applicationConfigLoader struct{}

func (applicationConfigLoader) Name() string {
	return "application"
}

func (applicationConfigLoader) RootKey() string {
	return "application"
}

func (c applicationConfigLoader) Load(ctx context.Context) LoadFunc {
	return func(configMap any) error {
		defer mux.Unlock()
		mux.Lock()
		updatedConfig := &models.ApplicationConfig{}
		if err := load(ctx, c, configMap, updatedConfig); err == nil {
			applicationConfig = updatedConfig
		} else {
			return err
		}

		return nil
	}
}

func Application() models.ApplicationConfig {
	defer mux.RUnlock()
	mux.RLock()
	return *applicationConfig
}