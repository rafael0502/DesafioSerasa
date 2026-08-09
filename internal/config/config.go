package config

import (
	"os"
)

type Config struct {
	MySQLAdminDSN string
	MySQLDSN      string
	HTTPPort      string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	adminDSN := os.Getenv("MYSQL_ADMIN_DSN")
	if adminDSN == "" {
		adminDSN = DefaultAdminDSN()
	}

	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = DefaultDSN()
	}

	return Config{
		MySQLAdminDSN: adminDSN,
		MySQLDSN:      dsn,
		HTTPPort:      port,
	}
}

func DefaultAdminDSN() string {
	return "root:vieira@tcp(127.0.0.1:3306)/?parseTime=true"
}

func DefaultDSN() string {
	return "root:vieira@tcp(127.0.0.1:3306)/DESAFIOSERASA?parseTime=true"
}
