package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	Service  ServiceConfig
	Logger   LoggerConfig
}

type AppConfig struct {
	AvailableCurrencies Currencies `env:"AVAILABLE_CURRENCIES" env-default:"USD,EUR,RUB"`
	AmountToNotify      float32    `env:"AMOUNT_TO_NOTIFY" env-default:"30000"`
}

type Currencies map[string]bool

func (c *Currencies) SetValue(s string) error {
	if s == "" {
		return fmt.Errorf("field value can't be empty")
	}
	cSlice := strings.Split(s, ",")
	*c = make(map[string]bool, len(cSlice))
	for _, currency := range cSlice {
		currency = strings.TrimSpace(currency)
		if len(currency) != 3 {
			return fmt.Errorf("invalid currency format: %s", currency)
		}
		(*c)[strings.ToUpper(currency)] = true
	}
	return nil
}

type ServerConfig struct {
	RestAPI RestAPIConfig
}

type ServiceConfig struct {
	JWT               JWTConfig
	ExchangeService   ExchangeServiceConfig
	WalletNotificator WalletNotificatorConfig
}

type LoggerConfig struct {
	Level string `env:"LOG_LEVEL" env-default:"info"`
	File  string `env:"LOG_FILE" env-default:"app.log"`
}

type RestAPIConfig struct {
	Host                  string        `env:"REST_API_HOST" env-default:"localhost"`
	Port                  int           `env:"REST_API_PORT" env-default:"8080"`
	DisableStartupMessage bool          `env:"REST_API_DISABLE_STARTUP_MESSAGE" env-default:"false"`
	ReadTimeout           time.Duration `env:"REST_API_READ_TIMEOUT" env-default:"10s"`
	WriteTimeout          time.Duration `env:"REST_API_WRITE_TIMEOUT" env-default:"10s"`
	ShutDownTimeout       time.Duration `env:"REST_API_SHUTDOWN_TIMEOUT" env-default:"10s"`
	EnablePanicStackTrace bool          `env:"REST_API_ENABLE_PANIC_STACK_TRACE" env-default:"true"`
}

type JWTConfig struct {
	SecretKey       string        `env:"JWT_SECRET_KEY" env-required:"true"`
	TokenExpiration time.Duration `env:"JWT_EXPIRATION_TIME" env-default:"30m"`
}

type ExchangeServiceConfig struct {
	Host             string        `env:"EXCHANGE_SERVICE_HOST" env-default:"localhost"`
	Port             int           `env:"EXCHANGE_SERVICE_PORT" env-default:"50051"`
	Timeout          time.Duration `env:"EXCHANGE_SERVICE_TIMEOUT" env-default:"5s"`
	KeepAliveTime    time.Duration `env:"EXCHANGE_SERVICE_KEEP_ALIVE_TIME" env-default:"15s"`
	KeepAliveTimeout time.Duration `env:"EXCHANGE_SERVICE_KEEP_ALIVE_TIMEOUT" env-default:"5s"`
	MaxRetries       int           `env:"EXCHANGE_SERVICE_MAX_RETRIES" env-default:"3"`
	EnableTLS        bool          `env:"EXCHANGE_SERVICE_ENABLE_TLS" env-default:"false"`
	TLSCertFile      string        `env:"EXCHANGE_SERVICE_TLS_CERT_FILE" env-default:""`

	CacheTTL             time.Duration `env:"EXCHANGE_CACHE_TTL" env-default:"10s"`
	CacheCleanUpInterval time.Duration `env:"EXCHANGE_CACHE_CLEANUP_INTERVAL" env-default:"5s"`
}

type WalletNotificatorConfig struct {
	Host  string `env:"WALLET_NOTIFICATOR_HOST" env-default:"localhost"`
	Port  int    `env:"WALLET_NOTIFICATOR_PORT" env-default:"9092"`
	Topic string `env:"WALLET_NOTIFICATOR_TOPIC" env-default:"wallet_notifications"`
}

type DatabaseConfig struct {
	Host     string `env:"DB_HOST" env-default:"localhost"`
	Port     int    `env:"DB_PORT" env-default:"5432"`
	User     string `env:"DB_USER" env-default:"postgres"`
	Password string `env:"DB_PASSWORD" env-default:"postgres"`
	DBName   string `env:"DB_NAME" env-default:"postgres"`
	SSLMode  string `env:"DB_SSL_MODE" env-default:"disable"`
	Timezone string `env:"DB_TIMEZONE" env-default:"UTC"`
}

var instance *Config
var once sync.Once

func MustGet(configPath string) *Config {
	once.Do(func() {
		// Здесь можно инициализировать конфигурацию из файла или переменных окружения
		err := godotenv.Load(configPath)
		if err != nil {
			slog.Warn("No .env file found, relying on environment variables")
		}
		instance = &Config{}
		readErr := cleanenv.ReadEnv(instance)
		if readErr != nil {
			description, descrErr := cleanenv.GetDescription(instance, nil)
			if descrErr != nil {
				panic(descrErr)
			}
			slog.Info(description)
			slog.Error(
				"failed to read config",
				slog.String("err", readErr.Error()),
				slog.String("path", configPath),
			)
			os.Exit(1)
		}
	})
	return instance
}
