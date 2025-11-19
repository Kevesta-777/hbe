package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	S3Region  string `json:"S3_REGION"`
	S3Bucket  string `json:"S3_BUCKET"`
	AwsKey    string `json:"AWS_KEY"`
	AwsSecret string `json:"AWS_SECRET"`
}

func LoadConfiguration(file string) *Config {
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
