package app

import (
	"context"
	"flag"
	"fmt"
	psqlUserRepo "github.com/flastors/gw-currency-wallet/internal/adapters/UserRepository/postgresql"
	jwtUserToken "github.com/flastors/gw-currency-wallet/internal/adapters/UserTokenService/jwt"
	"github.com/flastors/gw-currency-wallet/internal/adapters/WalletExchangeCache/dict"
	gw_exchange "github.com/flastors/gw-currency-wallet/internal/adapters/WalletExchangeService/gw-exchange"
	"github.com/flastors/gw-currency-wallet/internal/adapters/WalletNotificator/kafka"
	psqlWalletRepo "github.com/flastors/gw-currency-wallet/internal/adapters/WalletRepository/postgresql"
	"github.com/flastors/gw-currency-wallet/internal/config"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi"
	"github.com/flastors/gw-currency-wallet/internal/controllers/restapi/ports"
	"github.com/flastors/gw-currency-wallet/internal/domain/user"
	"github.com/flastors/gw-currency-wallet/internal/domain/wallet"
	"github.com/flastors/gw-currency-wallet/pkg/logging"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Context struct {
}

func NewContext() *Context {
	return &Context{}
}

func (c *Context) Run() {
	// Создание корневого контекста с поддержкой отмены прерыванием для управления жизненным циклом приложения
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Считывание флага для указания пути к файлу конфигурации
	var configPath string
	flag.StringVar(&configPath, "c", "config/config.env", "path to config file")
	flag.Parse()

	// Загрузка конфигурации из указанного файла
	cfg := config.MustGet(configPath)

	// Инициализация логгера
	logger, err := logging.New(cfg.Logger.Level, cfg.Logger.File)
	if err != nil {
		panic(fmt.Sprintf("failed to init logger: %v", err))
	}
	defer func() { _ = logger.Close() }()

	// Запуск миграций базы данных
	logger.Info(ctx, "Running database migrations")
	migrationErr := RunPostgresMigrations(DSN(cfg.Database))
	if migrationErr != nil {
		logger.Error(ctx, "failed to run database migrations", migrationErr)
		os.Exit(1)
	}

	// Открытие соединения с базой данных
	logger.Info(ctx, "Opening database connection")
	db, err := gorm.Open(postgres.Open(DSN(cfg.Database)), &gorm.Config{})
	if err != nil {
		logger.Error(ctx, "failed to connect to database", err)
		os.Exit(1)
	}

	// Настройка пула соединений базы данных
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error(ctx, "failed to get sql.DB from gorm.DB", err)
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Инициализация репозиториев, сервисов и usecase-ов
	logger.Info(ctx, "Creating Wallet Repository")
	walletRepo := psqlWalletRepo.NewRepository(db, logger)
	logger.Info(ctx, "Creating Exchange Service Client")
	exchangeSvc, err := gw_exchange.NewClient(cfg.Service.ExchangeService, logger)
	if err != nil {
		logger.Error(ctx, "failed to create exchange service client", err)
		os.Exit(1)
	}
	exchangeCache := dict.NewWalletExchangeCache(cfg.Service.ExchangeService.CacheTTL, cfg.Service.ExchangeService.CacheCleanUpInterval)
	logger.Info(ctx, "Creating Wallet Notificator")
	walletNotificator := kafka.NewWalletNotificator(ctx, cfg.Service.WalletNotificator, logger)
	logger.Info(ctx, "Creating Wallet Usecase")
	walletUsecase := wallet.NewWalletUsecase(walletRepo, exchangeSvc, exchangeCache, walletNotificator, cfg.App, logger)

	logger.Info(ctx, "Creating User Repository")
	userRepo := psqlUserRepo.New(db, logger)
	logger.Info(ctx, "Creating User Token Service")
	userTokenService := jwtUserToken.New(cfg.Service.JWT.SecretKey, cfg.Service.JWT.TokenExpiration, logger)
	logger.Info(ctx, "Creating User Usecase")
	userUsecase := user.NewUsecase(userRepo, userTokenService, logger)

	usecases := ports.Usecases{
		WalletUsecase: walletUsecase,
		UserUsecase:   userUsecase,
	}

	// Запуск REST API сервера
	logger.Info(ctx, "Starting REST API Server", "host", cfg.Server.RestAPI.Host, "port", cfg.Server.RestAPI.Port)
	restapiServer := restapi.NewServer(usecases, cfg.Server.RestAPI, logger)
	go func() {
		logger.Warn(ctx, "REST API Server down", "error", restapiServer.Start(ctx))
	}()

	// Ожидание сигнала завершения работы приложения
	<-ctx.Done()

	// Грейсфул завершение работы всех компонентов приложения
	logger.Info(ctx, "Shutting down REST API Server")
	if err := restapiServer.Stop(context.TODO()); err != nil {
		logger.Error(ctx, "failed to stop REST API server gracefully", err)
	}
	if err := exchangeSvc.Close(); err != nil {
		logger.Error(ctx, "failed to close exchange service client gracefully", err)
	}
	if err := sqlDB.Close(); err != nil {
		logger.Error(ctx, "failed to close database connection gracefully", err)
	}
	if err := walletNotificator.Close(); err != nil {
		logger.Error(ctx, "failed to close wallet notificator gracefully", err)
	}

}

func DSN(cfg config.DatabaseConfig) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.SSLMode,
	)
}

func (c *Context) Stop() {

}
