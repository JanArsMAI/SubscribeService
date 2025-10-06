package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type PostgresConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	DbName   string `yaml:"dbname"`
	Ssl      string `yaml:"ssl"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
}

type AppConfig struct {
	DBConfig  PostgresConfig `yaml:"db"`
	ServerCfg ServerConfig   `yaml:"server"`
}

func InitConfig(path string) (*AppConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg AppConfig
	decoder := yaml.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
