# NET-CAT

A simple TCP-based chat server written in Go. Supports multiple clients communicating in real-time with colored usernames, a chat history, and a vibrant ASCII welcome banner.

---

## Features

* Up to 10 concurrent clients
* Colorful ASCII art welcome message
* Unique name colors for each user
* Real-time broadcast with timestamps
* Chat history for newly joined users
* Join/leave notifications

---

## Installation

### Prerequisites

- Go 1.16 or higher

### Setup

```bash
# Clone the repository
git clone https://01.tomorrow-school.ai/git/dkyzyr/net-cat.git
cd net-cat/src
```

---

## Usage

### Run the Server

```bash
# Default port (8989)
cd src/cmd
go run main.go

# Or specify a custom port
cd src/cmd
go run main.go <port>
```

### Connect as a Client

Use a TCP client (e.g., nc):

```bash
nc localhost 8989
```

Enter your username when prompted and start chatting.

---

## Project Structure

```
src/
├── cmd/main.go       # Entry point, starts the server
├── serve/server.go   # Handles clients, broadcasting, core logic
├── utils/funcs.go    # Utilities for coloring and user ID mapping
```

---

## How It Works

1. Server listens for TCP connections on the specified port
2. Each user provides a username on connect
3. Messages are timestamped and broadcast to all users
4. Usernames are colored uniquely using dynamic color generation
5. New users receive chat history upon joining
6. Server limits connections to 10 users

---

## Example

```bash
$ go run main.go 
Listening on the port :8989
```

Client connects via:

```bash
nc localhost 8989
```

They see a welcome banner, enter a name, and join the chat.

---

## Notes

* Messages are saved in assets/logs.txt and restored after restart
* Empty messages are ignored
* Colors are generated dynamically by user ID