package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type ActiveCompaignSetting struct {
	ApiToken           string `json:"API_TOKEN"`
	OrgEndpoint        string `json:"ORG_ENDPOINT"`
	ContactEndpoint    string `json:"CONTACT_ENDPOINT"`
	FieldEndpoint      string `json:"FIELD_ENDPOINT"`
	FieldValueEndpoint string `json:"FIELD_VALUE_ENDPOINT"`
}

type Config struct {
	Database struct {
		Host     string `json:"Host"`
		Port     string `json:"Port"`
		DBName   string `json:"DBName"`
		User     string `json:"User"`
		Password string `json:"Password"`
	} `json:"database"`
	Server struct {
		Port string `json:"Port"`
	} `json:"server"`
	Auth struct {
		JWTTokenKey string `json:"JWTTokenKey"`
	} `json:"auth"`
	Reports               []*Report              `json:"reports"`
	ActiveCompaignSetting *ActiveCompaignSetting `json:"activecampaign"`
}

type Report struct {
	Name           string `json:"name"`
	PathToTemplate string `json:"pathToTemplate"`
	HeaderRows     int    `json:"headerRows"`
	Query          string `json:"query"`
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
