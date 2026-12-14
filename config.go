package main

import "github.com/DataDog/viper"

type Config struct {
	Port string `mapstructure:"PORT"`
}

func LoadConfig() (*Config, error) {
	cfg := &Config{}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	return cfg, nil
}
