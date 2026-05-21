# Hello Server

Локальный HTTP-сервер на Go: при открытии `http://localhost:8080/` в браузере доступна игра **крестики-нолики** 3×3 (два игрока на одном экране).

Полное техническое задание: [docs/TZ.md](docs/TZ.md).

## Требования

- Go 1.21+ (проект проверен на Go 1.24)
- Windows 10+ (команды ниже для PowerShell / cmd)

## Быстрый старт

```powershell
cd c:\Users\A\go-cursor
go mod tidy
go run ./cmd/server
```

Откройте в браузере: [http://localhost:8080/](http://localhost:8080/)

Остановка сервера: `Ctrl+C` в терминале.

## Сборка

```powershell
go build -o bin/hello-server.exe ./cmd/server
.\bin\hello-server.exe
```

## Проверка (curl)

```powershell
curl http://localhost:8080/
curl -I http://localhost:8080/
curl -i http://localhost:8080/unknown
```

Ожидается:

- `GET /` — HTML-страница с игрой, заголовок `Content-Type: text/html; charset=utf-8`
- `GET /unknown` — HTTP 404

## Структура проекта

```
go-cursor/
├── cmd/server/main.go      # точка входа
├── internal/handler/       # HTTP-обработчики и static/index.html
├── docs/TZ.md              # техническое задание
├── go.mod
└── README.md
```

## Устранение неполадок

**Порт 8080 занят** — завершите процесс, который его использует, или временно измените константу `addr` в [cmd/server/main.go](cmd/server/main.go) (например, на `:8081`).

**Брандмауэр Windows** — при первом запуске разрешите доступ для `go.exe` или собранного `hello-server.exe`.

**Go не найден** — установите Go с [https://go.dev/dl/](https://go.dev/dl/) и перезапустите терминал. Проверка: `go version`.
