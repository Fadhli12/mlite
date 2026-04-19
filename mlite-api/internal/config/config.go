package config

import (
	"strings"

	"github.com/spf13/viper"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	DBDriver   string
	MySQLHost  string
	MySQLUser  string
	MySQLPass  string
	MySQLDB    string
	MySQLPort  string
	SQLitePath string

	ServerHost string
	ServerPort string
	ServerMode string

	JWTSecret string
	JWTExpiry string

	LogLevel  string
	LogFormat string

	CORSOrigins []string
	UploadDir   string
}

// Load reads configuration from environment variables (prefix: MLITE_).
func Load() *Config {
	viper.SetEnvPrefix("MLITE")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.SetDefault("DBDRIVER", "mysql")
	viper.SetDefault("MYSQLHOST", "localhost")
	viper.SetDefault("MYSQLUSER", "root")
	viper.SetDefault("MYSQLPASSWORD", "")
	viper.SetDefault("MYSQLDATABASE", "mlite_dev")
	viper.SetDefault("MYSQLPORT", "3306")
	viper.SetDefault("SQLITE_PATH", "./data/mlite.sdb")
	viper.SetDefault("SERVER_HOST", "0.0.0.0")
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("SERVER_MODE", "debug")
	viper.SetDefault("JWT_SECRET", "change_me_in_production")
	viper.SetDefault("JWT_EXPIRY_HOURS", "24")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("LOG_FORMAT", "json")
	viper.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	viper.SetDefault("UPLOAD_DIR", "./uploads")

	rawOrigins := viper.GetString("CORS_ALLOWED_ORIGINS")
	parts := strings.Split(rawOrigins, ",")
	origins := make([]string, 0, len(parts))
	for _, o := range parts {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &Config{
		DBDriver:    viper.GetString("DBDRIVER"),
		MySQLHost:   viper.GetString("MYSQLHOST"),
		MySQLUser:   viper.GetString("MYSQLUSER"),
		MySQLPass:   viper.GetString("MYSQLPASSWORD"),
		MySQLDB:     viper.GetString("MYSQLDATABASE"),
		MySQLPort:   viper.GetString("MYSQLPORT"),
		SQLitePath:  viper.GetString("SQLITE_PATH"),
		ServerHost:  viper.GetString("SERVER_HOST"),
		ServerPort:  viper.GetString("SERVER_PORT"),
		ServerMode:  viper.GetString("SERVER_MODE"),
		JWTSecret:   viper.GetString("JWT_SECRET"),
		JWTExpiry:   viper.GetString("JWT_EXPIRY_HOURS"),
		LogLevel:    viper.GetString("LOG_LEVEL"),
		LogFormat:   viper.GetString("LOG_FORMAT"),
		CORSOrigins: origins,
		UploadDir:   viper.GetString("UPLOAD_DIR"),
	}
}
