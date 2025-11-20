package config

import "github.com/spf13/viper"

type Config struct {
	Spec

	Discord DiscordConfig
}

type Spec struct {
	Migrations bool
}

type DiscordConfig struct {
	Token string
}

func LoadConfig() (Config, error) {
	viper.SetConfigName("config")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return Config{}, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return Config{}, err
	}

	return config, nil
}
