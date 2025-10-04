package config

type Config struct {
	Server    Server    `mapstructure:"server"`
	Database  Database  `mapstructure:"database"`
	Telegram  Telegram  `mapstructure:"telegram"`
	ZarrinPal ZarrinPal `mapstructure:"zarrin_pal"`
	Minio     Minio     `mapstructure:"minio"`
}

type Server struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

type Database struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
}

type Telegram struct {
	Token string `mapstructure:"token"`
}

type ZarrinPal struct {
	Token string `mapstructure:"token"`
}

type Minio struct {
}
