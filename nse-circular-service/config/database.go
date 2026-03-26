package config

import (
	"context"

	"nse-circular-service/config/models"
)

// We'll map the config under `database.nse_circular` 
type internalDatabaseRoot struct {
	NseCircular models.DatabaseConfig `yaml:"nse_circular"`
}

var databaseConfig = &models.DatabaseConfig{}

type databaseConfigLoader struct{}

func (databaseConfigLoader) Name() string {
	return "database"
}

func (databaseConfigLoader) RootKey() string {
	return "database"
}

func (c databaseConfigLoader) Load(ctx context.Context) LoadFunc {
	return func(configMap any) error {
		defer mux.Unlock()
		mux.Lock()
		
		// Unmarshal the mapped object which has `nse_circular` wrapper
		internalRoot := &internalDatabaseRoot{}
		if err := load(ctx, c, configMap, internalRoot); err == nil {
			databaseConfig = &internalRoot.NseCircular
		} else {
			return err
		}
		
		return nil
	}
}

func Database() models.DatabaseConfig {
	defer mux.RUnlock()
	mux.RLock()
	return *databaseConfig
}