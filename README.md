# Сервис заказов и подписок

[![CI](https://github.com/MagicFoxMenFour/devops-lab7/actions/workflows/ci.yml/badge.svg)](https://github.com/MagicFoxMenFour/devops-lab7/actions/workflows/ci.yml)

Запуск: `go run .`. HTTP слушает порт 8080, gRPC слушает порт 9090.

Проверка: `go test -coverpkg=./... -coverprofile=coverage.out ./...`.

Сборка контейнера: `docker build -t lab7 .`

Запуск: `docker run --rm -p 127.0.0.1:8080:8080 -p 127.0.0.1:9090:9090 lab7`
