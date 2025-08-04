package main

import (
	"fmt"
	"net-cat/room"
	"time"
)

// var (
// 	clients = make(map[net.Conn]bool)
// 	msgs    = make(chan string)
// )

// func handle(conn net.Conn) {
// 	clients[conn] = true
// 	scanner := bufio.NewScanner(conn)
// 	for scanner.Scan() {
// 		msgs <- scanner.Text()
// 	}
// 	delete(clients, conn)
// 	conn.Close()
// }

// func broadcaster() {
// 	for msg := range msgs {
// 		for conn := range clients {
// 			fmt.Fprintln(conn, msg)
// 		}
// 	}
// }

func main() {
	// listener, _ := net.Listen("tcp", ":8989")
	// go broadcaster()
	// for {
	// 	conn, _ := listener.Accept()
	// 	fmt.Fprintln(conn, utils.WELCOME_STRING)
	// 	// попросить имя
	// 	// прочитать введенное имя
	// 	go handle(conn)
	// }

	for i := 0; i < 100000; i++ {

		rgbHex := room.GetColor(uint(i))
		r, g, b := (rgbHex>>16)&0xFF, (rgbHex>>8)&0xFF, rgbHex&0xFF
		line := fmt.Sprintf("\033[1;38;2;%d;%d;%dm%s\033[m", r, g, b, "████████████")
		fmt.Println(line)
		time.Sleep(5 * time.Millisecond)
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
