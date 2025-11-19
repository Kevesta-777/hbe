package main

import (
	"encoding/json"
	"fmt"
	"os"

	"roomres/pdfserver/config"
	"roomres/pdfserver/controller"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
)

func main() {

	// Load configuration
	conf := LoadConfiguration("./config/config.json")

	app := echo.New()

	app.Debug = true

	// Routing setup
	controller.InitOpenRouter(app)

	app.Use(middleware.Logger())
	app.Use(middleware.Recover())
	app.Use(middleware.CORS())

	// launch
	app.Logger.Fatal(app.Start(":" + conf.Server.Port))
}

func LoadConfiguration(file string) *config.Config {
	var config config.Config
	configFile, err := os.Open(file)
	defer configFile.Close()
	if err != nil {
		fmt.Println(err.Error())
	}
	jsonParser := json.NewDecoder(configFile)
	jsonParser.Decode(&config)
	return &config
}
