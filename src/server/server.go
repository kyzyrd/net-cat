package server

import (
	"bufio"
	"fmt"
	"math/rand"
	"net"
	"net-cat/utils"
	"strings"
	"time"
)

// --------------------------------------------------------------------------------STRUCTS

type Msg struct {
	sender       User
	announcement bool
	text         string
}

type User struct {
	id    net.Conn
	color int
	name  string
}

// ------------------------------------------------------------------------------VARIABLES

var (
	clients        = make(map[net.Conn]User)
	chat           = make(chan Msg, 10)
	history string = ""
)

// -------------------------------------------------------------------------MAIN FUNCTIONS

func RunServer(ip, port string, maxClients int, welcome string) error {
	listener, err := net.Listen("tcp", ip+":"+port)
	if err != nil {
		return err
	}
	fmt.Printf("Listening on the port \033[1;38;2;255;;128m%s:%s\033[m\n", ip, port)

	go broadcaster()
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}

		if len(clients) < maxClients {
			go handler(conn, rand.Int(), welcome)
		} else {
			fmt.Fprintln(conn, "Connection limit reached")
		}
	}
}

// --------------------------------------------------------------------------------------|

func broadcaster() {
	var msg string

	for newMsg := range chat {
		for to, recipient := range clients {
			// отправляем сообщение всем кроме отправителя
			if recipient != newMsg.sender {
				msg = "\n" + getRecipientMsg(newMsg)
				fmt.Fprint(to, msg)
			}

			restoreLine(to, recipient)
		}

		history += getRecipientMsg(newMsg)
	}
}

// --------------------------------------------------------------------------------------|

func handler(id net.Conn, color int, welcome string) {
	scanner := bufio.NewScanner(id)

	// registr
	fmt.Fprintln(id, welcome)
	fmt.Fprint(id, "[ENTER YOUR NAME]: ")
	scanner.Scan()
	usr := User{
		id:    id,
		color: color,
		name:  scanner.Text(),
	}

	// join
	clients[id] = usr
	fmt.Fprint(id, history)
	chat <- Msg{
		sender:       clients[id],
		announcement: true,
		text: utils.PaintString(clients[id].name, utils.GetColor(uint(color))) +
			utils.PaintString(" has joined our chat...", 0xffff00),
	}

	// chating
	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		chat <- Msg{
			sender: usr,
			text:   text,
		}
	}

	// leave
	chat <- Msg{
		sender:       usr,
		announcement: true,
		text: utils.PaintString(clients[id].name, utils.GetColor(uint(color))) +
			utils.PaintString(" has left our chat...", 0xffff00),
	}

	delete(clients, id)
	id.Close()
}

// ---------------------------------------------------------------------------SUBFUNCTIONS

func getRecipientMsg(newMsg Msg) string {
	stamp := getTimestamp() + getNamestamp(newMsg.sender)
	showStamp := utils.Bool2int(!newMsg.announcement) * len([]rune(stamp))
	return fmt.Sprintf("%.*s%s\n", showStamp, stamp, newMsg.text)
}

// --------------------------------------------------------------------------------------|

func restoreLine(to net.Conn, recipient User) {
	fmt.Fprint(to, getTimestamp()+getNamestamp(recipient))
}

// --------------------------------------------------------------------------------------|

func getTimestamp() string {
	now := time.Now().Format(time.DateTime)

	timestamp := utils.PaintString("[", 0xffffff)
	timestamp += utils.PaintString(now, 0x505050)
	timestamp += utils.PaintString("]", 0xffffff)

	return timestamp
}

// --------------------------------------------------------------------------------------|

func getNamestamp(usr User) string {
	unicueColor := utils.GetColor(uint(usr.color))

	namestamp := utils.PaintString("[", 0xffffff)
	namestamp += utils.PaintString(usr.name, unicueColor)
	namestamp += utils.PaintString("]", 0xffffff)
	namestamp += utils.PaintString(": ", 0x505050)

	return namestamp
}
