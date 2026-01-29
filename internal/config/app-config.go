package config

import (
	"fmt"
	"sync"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type DBConfig struct {
	Driver            string        `env:"DB_DRIVER"`
	Username          string        `env:"DB_USER"`
	Password          string        `env:"DB_PASSWORD"`
	Host              string        `env:"DB_HOST"`
	Port              string        `env:"DB_PORT"`
	Database          string        `env:"DB_NAME"`
	ConnMaxLifetime   time.Duration `env:"DB_CONN_MAX_LIFETIME"`
	MaxOpenConns      int           `env:"DB_MAX_OPEN_CONNS"`
	MaxIdleConns      int           `env:"DB_MAX_IDLE_CONNS"`
	RetryInterval     int           `env:"DB_RETRY_INTERVAL"`
	MaxRetries        int           `env:"DB_MAX_RETRIES"`
	BackoffMultiplier float64       `env:"DB_BACKOFF_MULTIPLIER"`
}

type ServerConfig struct {
	Host         string        `env:"SERVER_HOST"`
	Port         string        `env:"SERVER_PORT"`
	ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT"`
	WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT"`
	IdleTimeout  time.Duration `env:"SERVER_IDLE_TIMEOUT"`
}

type TemplatesConfig struct {
	Dir string `env:"TEMPLATES_DIR" env-default:"./templates"`
}

type ImageStorageConfig struct {
	Type         string `env:"STORAGE_TYPE"`
	LocalDirPath string `env:"STORAGE_LOCAL_DIR" env-default:"./storage/images"`
}

type AuthConfig struct {
	Tokens []string `env:"STATIC_X_TOKEN" env-required:"true" env-separator:","`
}

type appConfig struct {
	AppName           string `env:"APPLICATION_NAME"`
	DB                DBConfig
	Server            ServerConfig
	Templates         TemplatesConfig
	ImageStorage      ImageStorageConfig
	Auth              AuthConfig
	BrowserConfig     BrowserConfig
	LoggingLevel      string `env:"LOGGING_LEVEL"`
	LoggingFileName   string `env:"LOGGING_FILE_NAME"`
	LoggingMaxSize    int    `env:"LOGGING_MAX_SIZE"`
	LoggingMaxBackups int    `env:"LOGGING_MAX_BACKUPS"`
	LoggingMaxAge     int    `env:"LOGGING_MAX_AGE"`
}

type BrowserConfig struct {
	Headless           bool   `env:"BROWSER_HEADLESS"`
	UserAgent          string `env:"BROWSER_USER_AGENT"`
	MaxConcurrent      int    `env:"BROWSER_MAX_CONCURRENT"`
	NoSandBox          bool   `env:"BROWSER_NO_SAND_BOX"`
	DisableDevShmUsage bool   `env:"BROWSER_DISABLE_DEV_SHM_USAGE"`
	DisableGpu         bool   `env:"BROWSER_DISABLE_GPU"`
}

var (
	instance *appConfig
	once     sync.Once
)

func Load() error {
	var err error
	once.Do(func() {
		instance = &appConfig{}
		err = cleanenv.ReadEnv(instance)
	})
	return err
}

func GetDB() DBConfig {
	return instance.DB
}

func GetServer() ServerConfig {
	return instance.Server
}

func GetTemplates() TemplatesConfig {
	return instance.Templates
}

func GetImageStorage() ImageStorageConfig {
	return instance.ImageStorage
}

func GetAuth() AuthConfig {
	return instance.Auth
}

func GetDSN() string {
	db := instance.DB
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		db.Username,
		db.Password,
		db.Host,
		db.Port,
		db.Database)
}

func GetBrowser() BrowserConfig {
	return instance.BrowserConfig
}

func GetLoggingLevel() string { return instance.LoggingLevel }

func GetLoggingFileName() string { return instance.LoggingFileName }

func GetAppName() string { return instance.AppName }

func GetLoggingMaxSize() int { return instance.LoggingMaxSize }

func GetLoggingMaxBackups() int { return instance.LoggingMaxBackups }

func GetLoggingMaxAge() int { return instance.LoggingMaxAge }
