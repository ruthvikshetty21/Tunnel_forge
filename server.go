package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

var clients = make(map[string]net.Conn)
var mutex sync.Mutex

type Message struct {
	sender string
	text   string
}

var broadcast = make(chan Message, 10)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Could not start server:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Server started on port 8080...")
	go broadcaster()
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go handleClient(conn)
	}
}

func broadcaster() {
	for msg := range broadcast {
		mutex.Lock()
		for name, conn := range clients {
			if name != msg.sender {
				fmt.Fprintln(conn, msg.text)
			}
		}
		mutex.Unlock()
	}
}

func handleClient(conn net.Conn) {
	scanner := bufio.NewScanner(conn)
	var name string
	for {
		fmt.Fprintln(conn, "Enter your username:")
		if !scanner.Scan() {
			conn.Close()
			return
		}
		name = strings.TrimSpace(scanner.Text())
		if name == "" || strings.Contains(name, " ") {
			fmt.Fprintln(conn, "Username cannot be empty or contain spaces.")
			continue
		}
		mutex.Lock()
		_, exists := clients[name]
		if !exists {
			clients[name] = conn
		}
		mutex.Unlock()
		if exists {
			fmt.Fprintln(conn, "That username is already taken, try another one.")
			continue
		}
		break
	}
	fmt.Println(name, "joined")
	fmt.Fprintln(conn, "Welcome "+name+"!")
	fmt.Fprintln(conn, "Commands: /msg username message, /users, /quit")
	broadcast <- Message{name, "*** " + name + " joined the chat ***"}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "/quit" {
			fmt.Fprintln(conn, "Goodbye!")
			break
		} else if line == "/users" {
			showUsers(conn)
		} else if strings.HasPrefix(line, "/msg ") {
			parts := strings.SplitN(line, " ", 3)
			if len(parts) < 3 {
				fmt.Fprintln(conn, "Usage: /msg username message")
				continue
			}
			sendPrivate(name, parts[1], parts[2], conn)
		} else if strings.HasPrefix(line, "/") {
			fmt.Fprintln(conn, "Unknown command.")
		} else {
			broadcast <- Message{name, name + ": " + line}
		}
	}
	mutex.Lock()
	delete(clients, name)
	mutex.Unlock()
	conn.Close()
	fmt.Println(name, "left")
	broadcast <- Message{name, "*** " + name + " left the chat ***"}
}

func sendPrivate(from string, to string, text string, senderConn net.Conn) {
	mutex.Lock()
	target, ok := clients[to]
	mutex.Unlock()
	if !ok {
		fmt.Fprintln(senderConn, "User '"+to+"' is not online.")
		return
	}
	if to == from {
		fmt.Fprintln(senderConn, "You can't message yourself.")
		return
	}
	fmt.Fprintln(target, "[private from "+from+"]: "+text)
	fmt.Fprintln(senderConn, "[private to "+to+"]: "+text)
}

func showUsers(conn net.Conn) {
	mutex.Lock()
	fmt.Fprintln(conn, "Online users:")
	for name := range clients {
		fmt.Fprintln(conn, " - "+name)
	}
	mutex.Unlock()
}
