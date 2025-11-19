package config

import (
	"encoding/json"
	"fmt"
	"os"
)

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
	Limit struct {
		Gta     int `json:"gta"`
		Agoda   int `json:"agoda"`
		Hoteldo int `json:"hoteldo"`
		Hb      int `json:"hb"`
		Restel  int `json:"restel"`
		Ta      int `json:"ta"`
	} `json:"limit"`
	Auth struct {
		JWTTokenKey string `json:"JWTTokenKey"`
	} `json:"auth"`
	Reports []*Report `json:"reports"`
	Hb *struct {
		ApiKey string `json:"apiKey"`
		ApiSecret string `json:"apiSecret"`
	} `json:"hb"`
	Restel *struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Client string `json:"client"`
		Accesscode string `json:"accesscode"`
		Usercode string `json:"usercode"`
	} `json:"restel"`
}

//"TJYU", "xml490952", "RS", "123477", "E32643"
//username string, password string, client string, accesscode string, usercode string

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
