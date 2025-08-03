package user

import "net"

type User struct {
	_id   int
	_name string
	conn  net.Conn
}

type Room struct {
	_nameRoom string
	_users    []User
}
