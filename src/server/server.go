package server

import (
	"bufio"
	"fmt"
	"math/rand"
	"net"
	"net-cat/utils"
	"os"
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
	clients               = make(map[net.Conn]User)
	numConnections int    = 0
	chat                  = make(chan Msg, 10)
	history        string = ""
)

// -------------------------------------------------------------------------MAIN FUNCTIONS

func RunServer(ip, port string, maxClients int, historyPath, welcome string) error {
	listener, err := net.Listen("tcp", ip+":"+port)
	if err != nil {
		return err
	}
	fmt.Printf("Listening on the port \033[1;38;2;255;;128m%s:%s\033[m\n", ip, port)

	history, err = LoadHistory(historyPath)
	if err != nil {
		return err
	}

	go broadcaster(historyPath)
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		numConnections++

		if numConnections <= maxClients {
			go handler(conn, rand.Int(), welcome)
		} else {
			fmt.Fprintln(conn, "\033[38;2;255;0;0mConnection limit reached\033[m")
			numConnections--
			conn.Close()
		}
	}
}

// --------------------------------------------------------------------------------------|

func broadcaster(historyPath string) {
	var newMsgStr string

	for newMsg := range chat {
		newMsgStr = getRecipientMsg(newMsg)
		for to, recipient := range clients {
			// отправляем сообщение всем кроме отправителя
			if recipient != newMsg.sender {
				fmt.Fprint(to, "\n"+newMsgStr)
			}

			restoreLine(to, recipient)
		}

		history += newMsgStr
		saveMsg(historyPath, newMsgStr)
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
	numConnections--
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

// --------------------------------------------------------------------------------------|

func LoadHistory(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// --------------------------------------------------------------------------------------|

func saveMsg(historyPath, newMsgStr string) error {

	file, err := os.OpenFile(historyPath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(newMsgStr)
	if err != nil {
		return err
	}

	return err
}
