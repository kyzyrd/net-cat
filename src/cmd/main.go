package main

import (
	"fmt"
	"net-cat/server"
	"os"
	"strconv"
)

const (
	WELCOME_STRING = "\033[1;38;2;255;255;0m" + `Welcome to TCP-Chat!` + "\033[m" + `
         _nnnn_
        dGGGGMMb
       @p~qp~~qMb
       M|` + "\033[1;38;2;;150;255m" + `@` + "\033[m" + `||` + "\033[1;38;2;;150;255m" + `@` + "\033[m" + `) M|
       @` + "\033[1;38;2;255;127;0m" + `,----.` + "\033[m" + `JM|
      JS^` + "\033[1;38;2;255;127;0m" + `\__/` + "\033[m" + `  qKL
     dZP        qKRb
    dZP          qKKb
   fZP            SMMb
   HZM            MMMM
   FqM            MMMM
` + "\033[1;38;2;255;127;0m" + ` __| ".        |\` + "\033[m" + `d` + "\033[1;38;2;255;127;0m" + `/"\` + "\033[m" + `ML
` + "\033[38;2;255;127;0m" + ` |    ` + "`" + `.       | ` + "`" + `'  ><` + "\033[m" + `
` + "\033[1;38;2;255;127;0m" + `_)      \` + "\033[m" + `.___.,` + "\033[1;38;2;255;127;0m" + `|     .'` + "\033[m" + `
` + "\033[1;38;2;255;127;0m" + `\____   )` + "\033[m" + `MMMMMP` + "\033[1;38;2;255;127;0m" + `|   .'` + "\033[m" + `
     ` + "\033[1;38;2;255;127;0m" + `` + "`" + `-'       ` + "`" + `--'` + "\033[m" + ``
	MAX_CLIENTS  = 10
	HISTORY_PATH = "../assets/logs.txt"
)

// -------------------------------------------------------------------------MAIN FUNCTIONS

func main() {
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "[USAGE]: ./TCPChat <port>")
		os.Exit(1)
	}

	ip := "10.25.0.103"
	port := getPort()

	if err := server.RunServer(ip, port, MAX_CLIENTS, HISTORY_PATH, WELCOME_STRING); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

// --------------------------------------------------------------------------------------|

func getPort() string {
	if len(os.Args) < 2 {
		return "8989"
	}

	num, err := strconv.Atoi(os.Args[1])
	if err != nil || num < 1 {
		fmt.Fprintf(os.Stderr, "error")
		os.Exit(1)
	}

	return os.Args[1]
}
