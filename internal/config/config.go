package config

import (
	"poi-manager/pkg/logger"
)

var AppConfig Configuration

type Configuration struct {
	Service            ServiceConfig        `toml:"service" yaml:"service"`
	Log                logger.LoggerConfig  `toml:"log" yaml:"log"`
	Database           DatabaseConfig       `toml:"database" yaml:"database"`
	GrpcStorageService ServiceConfig        `toml:"service" yaml:"grpcStorageService"`
	Authentication     AuthenticationConfig `toml:"authentication" yaml:"authentication"`
}

func (c *Configuration) Validate() error {
	if err := c.Service.Validate(); err != nil {
		return err
	}

	if err := c.Log.Validate(); err != nil {
		return err
	}

	// if err := c.Database.Validate(); err != nil {
	// 	return err
	// }

	if err := c.Authentication.Validate(); err != nil {
		return err
	}

	return nil
}
