package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

var (
	clients = make(map[net.Conn]bool)
	msgs    = make(chan string)
)

func handle(conn net.Conn) {
	clients[conn] = true
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msgs <- scanner.Text()
	}
	delete(clients, conn)
	conn.Close()
}

func broadcaster() {
	for msg := range msgs {
		for conn := range clients {
			fmt.Fprintln(conn, msg)
		}
	}
}

func main() {
	ln, _ := net.Listen("tcp", ":1234")
	room := make([]net.Conn, 0, 10)
	go broadcaster()
	for {
		if len(room < 10) {
			conn, _ := ln.Accept()
			fmt.Fprintln(conn, "\033[38;2;;255;mВы подключились к чату\033[m")
			// попросить имя
			// прочитать введенное имя

			go handle(conn)
		} else {
			time.Sleep(10 * time.Millisecond)
		}
	}
}

// порт по умолчанию 8989
// можно вводить порт как go run . 2525
// приветствие в виде логотипа Линукс
// не транслировать пустые сообщения
// сообщение всем участникам, что присоединился новый участник
// сообщение всем участникам, что участник покинул чат
// новый участник видит все старые сообщения
// запоминать и отображать время отправки сообщения
// до 10 участников чата

// БОНУСЫ
// можно изменять имя
// сообщать остальным что участник чата поменял имя
// несколько частов
// реализовать флаги net-cat
// log действий в файл
