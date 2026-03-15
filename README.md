# Проект "Кошелек"

Как запустить:
1. Склонировать репозиторий:
   ```
   git clone
    ```
2. Перейти в директорию проекта
3. Откройте терминал и выполните команду:
   ```
   docker compose -f infrastructure/docker-compose.local.yaml up --build
   ```

Конфигурация проекта находится в директории `config` в файле `config.env`. В этом файле вы можете настроить параметры подключения к базе данных и другие настройки проекта.

Миграция для БД происходит автоматически при старте контейнера с приложением. Для отката миграций используйте команду (с заранее установленным goose):
```
    goose down
```

Но перед этим нужно создать файл .env в корне проекта по примеру .env.example (параметры уже заданы)

В проекте есть тесты, ими покрыта вся бизнес-логика приложения.
- internal/domain/wallet/usecase_test.go
- internal/domain/wallet/service_test.go
- internal/domain/user/usecase_test.go
- internal/adapters/UserTokenService/jwt/user_token_service_test.go
- internal/adapters/WalletExchangeCache/dict/cache_test.go

Проверку работы API выполнял с помощью файла `test.http` (плагин REST Client для VS Code).

Эндпоинты для работы с сервисом:
- POST /api/v1/register - создать кошелек и получить информацию о нем
```json
    {
        "username": "test",
        "email": "test@test.com",
        "password": "test123"
    }
   ```
- POST /api/v1/login - авторизоваться и получить JWT токен для дальнейшей работы с API
```json
    {
        "username": "test",
        "password": "test123"
    }
   ```
- GET /api/v1/balance - получить баланс кошелька
- POST /api/v1/wallet/deposit - пополнить кошелек
```json
    {
        "currency": "USD",
        "amount": "50.55"
    }
   ```
- POST /api/v1/wallet/withdraw - снять деньги с кошелька
```json
    {
        "currency": "USD",
        "amount": "50.55"
    }
   ```
- POST /api/v1/exchange - обменять валюту (пока что поддерживается только USD, EUR, RUB)
```json
    {
        "from_currency": "USD",
        "to_currency": "EUR",
        "amount": "5.55"
    }
   ```
- GET /api/v1/exchange/rates - получить текущие курсы валют

Все роуты (кроме register и login) защищены JWT токеном, который нужно передавать в заголовке Authorization в формате `Bearer <token>`.

В проекте реализовано:
- Защита от конкурентных запросов к одному кошельку с помощью батчинга и шардирования запросов
  - Каждый кошелек имеет свой шард для обработки запросов, в каждом шарде есть очередь запросов, которая накапливает батчи, сортирует запросы по времени и обрабатывает их последовательно.
- Продвинутое логирование запросов и ошибок с помощью **slog**
- Работа с базой данных **PostgreSQL** с помощью **GORM** (смотреть internal/adapters/)
- Разделенная бизнес-логика (смотреть internal/domain/)
- Сервер на **fiber/v3** 
- Работа с **gRPC** для получения курсов валют от стороннего сервиса (смотреть internal/adapters/WalletExchangeService/)
- Кэширование курсов валют с помощью встроенного словаря (смотреть internal/adapters/WalletExchangeCache/dict/)
- Работа с **kafka** для отправки сообщений о транзакциях (смотреть internal/adapters/WalletNotificator/)
- Сборка проекта с помощью **Docker** и **Docker Compose**
- Миграции базы данных с помощью goose
- Чистая архитектура
- **Makefile** для удобного запуска и управления проектом
- Graceful Shutdown