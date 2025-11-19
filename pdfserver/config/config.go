package config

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
}
