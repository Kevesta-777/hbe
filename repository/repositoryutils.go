package repository

import (
	"fmt"
	"os"
)

func GetDefaultConnectionSettings() *RepositoryConnectionSettings {
	return GetNamedConnectionSettings("")
}

func GetNamedConnectionSettings(name string) *RepositoryConnectionSettings {

	cnnSettings := &RepositoryConnectionSettings{}

	if len(name) > 0 {
		name = fmt.Sprintf("%s_", name)
	}

	cnnSettings.DatabaseType = os.Getenv(fmt.Sprintf("%sDB_TYPE", name))
	cnnSettings.Host = os.Getenv(fmt.Sprintf("%sDB_HOST", name))
	cnnSettings.Port = os.Getenv(fmt.Sprintf("%sDB_PORT", name))
	cnnSettings.DatabaseName = os.Getenv(fmt.Sprintf("%sDB_DATABASE", name))
	cnnSettings.UserName = os.Getenv(fmt.Sprintf("%sDB_USERNAME", name))
	cnnSettings.Password = os.Getenv(fmt.Sprintf("%sDB_PASSWORD", name))
	if os.Getenv(fmt.Sprintf("%sDB_SSLMODE", name)) != "" {
		cnnSettings.Options = "sslmode=" + os.Getenv(fmt.Sprintf("%sDB_SSLMODE", name))
	}

	return cnnSettings

}
