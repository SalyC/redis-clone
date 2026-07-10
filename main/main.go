package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"redis-clone/resp"
	"redis-clone/store"
	"strconv"
	"strings"
	"time"
)

func main() {
	store := store.NewStore()
	if err := store.Load("data.json"); err != nil {
		log.Printf("Ошибка загрузки данных: %v", err)
	}
	if err := store.Save("test_write.json"); err != nil {
		log.Fatalf("Нет прав на запись в текущую директорию: %v", err)
	} else {
		log.Println("Тестовая запись выполнена успешно")
		_ = os.Remove("test_write.json")
	}
	go func() {
		ticket := time.NewTicker(5 * time.Second)
		defer ticket.Stop()
		for range ticket.C {
			store.CleanExpired()
		}
	}()
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
		return
	}
	defer listener.Close()
	fmt.Println("Сервер запущен на порту 6379")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Ошибка принятия соединения: %v", err)
			continue
		}
		go handleConnect(conn, store)
	}
}

func handleConnect(conn net.Conn, store *store.Store) {
	defer conn.Close()

	buf := make([]byte, 1024)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			log.Printf("Клиент отключился: %v", err)
			return
		}
		raw := buf[:n]
		log.Printf("Получено сырых байт: %q", string(raw))
		args, err := resp.ParseRESP(buf[:n])
		if err != nil {
			conn.Write([]byte("-ERR " + err.Error() + "\r\n"))
			continue
		}
		if len(args) == 0 {
			continue
		}

		command := strings.ToUpper(args[0])
		log.Printf("Команда: %s, аргументы: %v", command, args[1:])

		switch command {
		case "PING":
			conn.Write([]byte("+PONG\r\n"))
		case "ECHO":
			if len(args) < 2 {
				conn.Write([]byte("-ERR wrong number of arguments\r\n"))
			} else {
				conn.Write([]byte(resp.FormatBulkString(args[1])))
			}
		case "SET":
			if len(args) >= 3 {
				store.Set(args[1], args[2], 0)
				conn.Write([]byte("+OK\r\n"))
			} else {
				conn.Write([]byte("-ERR wrong number of arguments for SET\r\n"))
			}
		case "GET":
			if len(args) >= 2 {
				val, ok := store.Get(args[1])
				if ok {
					conn.Write([]byte(resp.FormatBulkString(val)))
				} else {
					conn.Write([]byte("$-1\r\n"))
				}
			} else {
				conn.Write([]byte("-ERR wrong number of arguments for GET\r\n"))
			}
		case "DEL":
			if len(args) >= 2 {
				store.Delete(args[1])
				conn.Write([]byte(":1\r\n"))
			} else {
				conn.Write([]byte(":0\r\n"))
			}
		case "EXPIRE":
			if len(args) >= 3 {
				seconds, err := strconv.Atoi(args[2])
				if err != nil {
					conn.Write([]byte("-ERR value is not an integer or out of range\r\n"))
					break
				}
				if store.Expire(args[1], time.Duration(seconds)*time.Second) {
					conn.Write([]byte(":1\r\n"))
				} else {
					conn.Write([]byte(":0\r\n"))
				}
			} else {
				conn.Write([]byte("-ERR wrong number of arguments for EXPIRE\r\n"))
			}
		case "TTL":
			if len(args) >= 2 {
				ttl := store.TTL(args[1])
				conn.Write([]byte(fmt.Sprintf(":%d\r\n", ttl)))
			} else {
				conn.Write([]byte("-ERR wrong number of arguments for TTL\r\n"))
			}
		case "SAVE":
			log.Println("Команда SAVE получена, начинаю сохранение...")
			err := store.Save("../data.json")
			if err != nil {
				log.Printf("Ошибка сохранения: %v", err)
				conn.Write([]byte("-ERR " + err.Error() + "\r\n"))
			} else {
				log.Println("Сохранение успешно завершено")
				conn.Write([]byte("+OK\r\n"))
			}

		default:
			conn.Write([]byte("-ERR unknown command\r\n"))
		}
	}
}
