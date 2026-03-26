package models

type DatabaseConfig struct {
	Name            string `json:"name" yaml:"name"`
	URL             string `json:"url" yaml:"url"`
	MaxOpenConns    int    `json:"max_open_conns" yaml:"max_open_conns"`
	MaxIdleConns    int    `json:"max_idle_conns" yaml:"max_idle_conns"`
	ConnMaxLifetime int    `json:"conn_max_lifetime" yaml:"conn_max_lifetime"`
}