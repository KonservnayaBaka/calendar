package config

import (
	"flag"
	"fmt"
	"github.com/spf13/viper"
	"time"
)

type Config struct {
	App    AppConfig
	Server ServerConfig
}

type AppConfig struct {
	Level string `yml:"level"`
}

type ServerConfig struct {
	Port    int           `yml:"port"`
	Timeout time.Duration `yml:"timeout"`
}

func MustLoad() *Config {
	configFileFlag := flag.String("config", "", "config file with path")
	flag.Parse()

	viper.AutomaticEnv()

	if *configFileFlag != "" {
		viper.SetConfigFile(*configFileFlag)
	} else {
		viper.SetConfigFile("./internal/config/config.yml")
	}

	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("failed to read config file: %w", err))
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		panic(fmt.Errorf("failed to unmarshal config file: %w", err))
	}

	return &cfg
}
