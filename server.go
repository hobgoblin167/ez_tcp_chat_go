// сервер на Go
package main

import (
	"fmt"
	"net"
)

func main() {
	fmt.Println("Сервер запущен")
	listener, err := net.Listen("tcp", "localhost:8081")
	if err != nil {
		fmt.Println("Ошибка создания сервера:", err)
	}
	defer listener.Close()
	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("Ошибка принятия подключения:", err)
	}
	defer conn.Close()
	for {

		buffer := make([]byte, 1024)
		n, _ := conn.Read(buffer)
		fmt.Println("Получено сообщение:", string(buffer[:n]))
	}

}
