package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	ZohoSetting struct {
		AuthToken string `json:"authtoken"`
	} `json:"zoho"`
}

func LoadConfiguration() *Config {
	file := "./config/config.json"
	var config Config
	configFile, err := os.Open(file)
	defer configFile.Close()
	if err != nil {
		fmt.Println(err.Error())
	}
	jsonParser := json.NewDecoder(configFile)
	jsonParser.Decode(&config)
	return &config
}
