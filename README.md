# Redis Clone

Простая реализация Redis-подобного сервера на языке Go.  
Поддерживает базовые команды, TTL, сохранение состояния в JSON и покрыт тестами.

## Возможности

- TCP-сервер, работающий на порту 6379
- Поддержка RESP-протокола (совместимость с redis-cli)
- In-memory хранилище с поддержкой TTL
- Команды: PING, ECHO, SET, GET, DEL, EXPIRE, TTL, SAVE
- Персистентность: сохранение и загрузка данных из файла data.json
- Фоновая очистка истекших ключей
- Unit-тесты и интеграционные тесты

## Требования

- Go 1.26 или выше

## Установка и запуск

```bash
git clone https://github.com/SalyC/redis-clone.git
cd redis-clone
go mod tidy
go run main/main.go     
```
Сервер запустится на порту 6379.

## Тестирование

```bash
go test -v ./...
```

Проверка на наличие гонок данных:

```bash
go test -race ./...
```

## Поддерживаемые команды

| Команда | Описание |
|---------|----------|
| PING | Проверка соединения |
| ECHO <msg> | Возвращает переданное сообщение |
| SET <key> <value> | Устанавливает значение ключа |
| GET <key> | Получает значение ключа |
| DEL <key> | Удаляет ключ |
| EXPIRE <key> <seconds> | Устанавливает время жизни ключа в секундах |
| TTL <key> | Возвращает оставшееся время жизни ключа |
| SAVE | Сохраняет текущее состояние в файл data.json |

## Примеры использования

```bash
redis-cli -p 6379 PING
PONG

redis-cli -p 6379 SET name Alexander
OK

redis-cli -p 6379 GET name
"Alexander"

redis-cli -p 6379 EXPIRE name 10
1

redis-cli -p 6379 TTL name
9

redis-cli -p 6379 SAVE
OK
```

## Структура проекта

```
redis-clone/
├── main/
│   └── main.go         # Точка входа, TCP-сервер
├── store/
│   ├── store.go        # Хранилище с поддержкой TTL
│   └── store_test.go   # Тесты хранилища
├── resp/
│   ├── resp.go         # Парсер RESP-протокола
│   └── resp_test.go    # Тесты парсера
├── go.mod
└── README.md
```

## Формат сохранения данных

Данные сохраняются в файл data.json в следующем формате:

```json
{
  "key": {
    "Value": "value",
    "ExpiresAt": "2025-01-01T12:00:00Z"
  }
}
```

Для бессрочных ключей поле ExpiresAt опускается.

## Работа с WSL

При использовании WSL2 для подключения к серверу, запущенному на Windows, необходимо указывать реальный IP-адрес хоста:

```bash
# Получение IP-адреса хоста
cat /etc/resolv.conf | grep nameserver | awk '{print $2}'

# Подключение к серверу
redis-cli -h < IP-адрес > -p 6379
```

Для удобства можно создать алиас:

```bash
alias redis='redis-cli -h < IP-адрес > -p 6379'
```
