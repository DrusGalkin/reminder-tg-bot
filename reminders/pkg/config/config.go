package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"time"
)

type Config struct {
	Port    string        `json:"port"`
	Timeout time.Duration `json:"timeout"`
}

func MustLoad() Config {
	var config Config
	if err := cleanenv.ReadConfig("./configs/config.yaml", &config); err != nil {
		panic(err)
	}
	return config
}
