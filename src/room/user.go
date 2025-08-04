package room

import (
	"fmt"
	"net"
	"time"
)

type Msg struct {
}

type User struct {
	Name  string
	Color int
	Conn  net.Conn
}

type Room struct {
	_nameRoom string
	_users    map[net.Conn]*User
	_msgs     chan string
}

func (r *Room) sendMsg(msg string, from *User) {
	timestamp := time.Now().Format(time.DateTime)
	line := fmt.Sprintf("[%s][%s]:[%s]", timestamp, from.Name, msg)

	fmt.Println(line)
}

func (r *Room) send(msg string, from *User) {
	timestamp := time.Now().Format(time.DateTime)
	line := fmt.Sprintf("[%s][%s]:[%s]", timestamp, from.Name, msg)

	fmt.Println(line)
}

func (r *Room) join(user *User) {
	r._users[user.Conn] = user

	user.Color = GetColor(0)

	name := PaintString(user.Name, 0xFFFF00)
	infoText := PaintString(user.Name, 0xFFFF00)
	r.sendMsg(name+infoText, user)
}

func PaintString(str string, rgbHex int) string {
	r, g, b := (rgbHex>>16)&0xFF, (rgbHex>>8)&0xFF, rgbHex&0xFF
	return fmt.Sprintf("\033[1;38;2;%d;%d;%dm%s\033[m", r, g, b, str)
}

func GetColor(colorID uint) int {
	color := []int{255, 0, 0}
	steps := colorID % 0xffffff / 255
	// dirUp := steps%2 == 0
	// index := (1 + int(steps)*2) % 3

	weekDay := int(steps % 6)
	color[0] = bool2int(weekDay == 0 || weekDay == 5)*255 +
		bool2int(weekDay == 1)*int(255-colorID%256) +
		bool2int(weekDay == 4)*int(colorID%256)

	color[1] = bool2int(weekDay == 1 || weekDay == 2)*255 +
		bool2int(weekDay == 3)*int(255-colorID%256) +
		bool2int(weekDay == 0)*int(colorID%256)

	color[2] = bool2int(weekDay == 3 || weekDay == 4)*255 +
		bool2int(weekDay == 5)*int(255-colorID%256) +
		bool2int(weekDay == 2)*int(colorID%256)

	// | r g b
	// 0 1 u 0
	// 1 d 1 0
	// 2 0 1 u
	// 3 0 d 1
	// 4 u 0 1
	// 5 1 0 d

	return (color[0]&0xFF)<<16 | (color[1]&0xFF)<<8 | color[2]&0xFF
}

func bool2int(expression bool) int {
	if expression {
		return 1
	}
	return 0
}
