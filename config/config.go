package config

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/spf13/viper"
)

func LoadConfig() Config {
	var cfg Config

	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./files/config")

	err := viper.ReadInConfig()

	if err != nil {
		log.Fatalf("error read config: %v", err)
	}

	err = viper.Unmarshal(&cfg)
	if err != nil {
		log.Fatalf("error un marshal: %v", err)
	}

	// fmt.Printf("")

	tempDebug31, _ := json.Marshal(cfg)
	fmt.Printf("\n=====DEBUG config.go - Line: 31 ==== \n\n%s\n\n=========================\n\n\n", string(tempDebug31))

	return cfg
}
