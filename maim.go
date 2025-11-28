package main

import (
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	conn *websocket.Conn
	name string
	room string
}

var (
	upgrader = websocket.Upgrader{}
	rooms    = make(map[string]map[*Client]bool)
	roomsMu  sync.Mutex
)

func joinRoom(c *Client, room string) {
	roomsMu.Lock()
	defer roomsMu.Unlock()
	if c.room != "" {
		delete(rooms[c.room], c)
		broadcast(c.room, fmt.Sprintf("* %s покинул комнату", c.name), c)
	}
	if rooms[room] == nil {
		rooms[room] = make(map[*Client]bool)
	}
	c.room = room
	rooms[room][c] = true
	broadcast(room, fmt.Sprintf("* %s вошёл в комнату", c.name), c)
}

func broadcast(room, msg string, except *Client) {
	for c := range rooms[room] {
		if c == except {
			continue
		}
		if err := c.conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
			roomsMu.Lock()
			delete(rooms[room], c)
			roomsMu.Unlock()
		}
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &Client{conn: conn, name: "Гость"}
	conn.WriteMessage(websocket.TextMessage, []byte("Команды: /name ИМЯ, /join КОМНАТА"))

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			roomsMu.Lock()
			if client.room != "" {
				delete(rooms[client.room], client)
				broadcast(client.room, fmt.Sprintf("* %s отключился", client.name), client)
			}
			roomsMu.Unlock()
			conn.Close()
			return
		}
		text := string(msg)
		if len(text) > 0 && text[0] == '/' {
			if len(text) > 6 && text[:6] == "/name " {
				client.name = text[6:]
				conn.WriteMessage(websocket.TextMessage, []byte("Имя установлено: "+client.name))
			} else if len(text) > 6 && text[:6] == "/join " {
				joinRoom(client, text[6:])
				conn.WriteMessage(websocket.TextMessage, []byte("Ты в комнате: "+client.room))
			}
			continue
		}
		if client.room == "" {
			conn.WriteMessage(websocket.TextMessage, []byte("Сначала зайди в комнату: /join КОМНАТА"))
			continue
		}
		broadcast(client.room, fmt.Sprintf("[%s] %s", client.name, text), client)
	}
}

func main() {
	// раздаём index.html и другие файлы из текущей папки
	http.Handle("/", http.FileServer(http.Dir(".")))
	// WebSocket‑обработчик
	http.HandleFunc("/ws", handler)

	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
