package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
)

type Message struct {
	From    string `json:"from"`
	Text    string `json:"text"`
	Service string `json:"service"`
}

var (
	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	clients = map[*websocket.Conn]bool{}
	mu      sync.Mutex
)

func main() {
	service := os.Getenv("SERVICE_NAME")
	if service == "" {
		service = "chat"
	}

	nc, err := nats.Connect("nats://nats:4222")
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	// subscribe
	nc.Subscribe("chat.global", func(m *nats.Msg) {
		var msg Message
		json.Unmarshal(m.Data, &msg)

		mu.Lock()
		for c := range clients {
			c.WriteJSON(msg)
		}
		mu.Unlock()
	})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws, _ := upgrader.Upgrade(w, r, nil)
		defer ws.Close()
		ws.SetReadLimit(1024)
		mu.Lock()
		clients[ws] = true
		mu.Unlock()

		for {
			_, raw, err := ws.ReadMessage()
			if err != nil {
				log.Println("ws closed:", err)
				break
			}

			var msg Message
			if err := json.Unmarshal(raw, &msg); err != nil {
				ws.WriteJSON(map[string]string{
					"type": "error",
					"msg":  "invalid json format",
				})
				continue
			}

			if msg.Text == "" {
				ws.WriteJSON(map[string]string{
					"type": "error",
					"msg":  "text is required",
				})
				continue
			}

			msg.Service = service
			data, _ := json.Marshal(msg)
			nc.Publish("chat.global", data)
		}

		mu.Lock()
		delete(clients, ws)
		mu.Unlock()
	})

	log.Println(service, "listening on :8080")
	http.ListenAndServe(":8080", nil)
}
