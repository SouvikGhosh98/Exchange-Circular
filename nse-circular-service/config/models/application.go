package models

type ApplicationConfig struct {
	Name         string `json:"name" yaml:"name"`
	Port         int    `json:"port" yaml:"port"`
	BufferLength int    `json:"buffer_length" yaml:"buffer_length"`
}