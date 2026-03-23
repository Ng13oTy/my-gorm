package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	DB  DBConfig  `yaml:"db"`
	JWT JWTConfig `yaml:"jwt"`
}

type DBConfig struct {
	DSN string `yaml:"dsn"`
}

type JWTConfig struct {
	Secret string `yaml:"secret"`
	Expire int    `yaml:"expire"` // 单位：小时
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
