package main

import (
	"log"
)

func main() {
	server := InitServer()
	log.Println("後端服務啟動於內部 port 8080")
	server.Run() // 啟動伺服器
}
