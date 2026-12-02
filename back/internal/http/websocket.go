package httpapi

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type liveHub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
	upgrade websocket.Upgrader
}

func newLiveHub() *liveHub {
	return &liveHub{clients: make(map[*websocket.Conn]struct{}), upgrade: websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}}
}

func (h *liveHub) broadcast(event string, payload any) {
	message, err := json.Marshal(map[string]any{"event": event, "data": payload})
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for conn := range h.clients {
		if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
			_ = conn.Close()
			delete(h.clients, conn)
		}
	}
}

func (h *liveHub) serve(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrade.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	h.mu.Lock()
	h.clients[conn] = struct{}{}
	h.mu.Unlock()
	go func() {
		defer func() { h.mu.Lock(); delete(h.clients, conn); h.mu.Unlock(); _ = conn.Close() }()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
}
