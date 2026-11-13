package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gofiber/websocket/v2"
	"rh-digital/internal/services/eventbus"
)

// Hub gerencia as conexões ativas de WebSocket e despacha eventos em tempo real.
type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]bool
	bus     *eventbus.EventBus
}

var (
	globalHub *Hub
	hubOnce   sync.Once
)

// GetHub retorna a instância única do WebSocket Hub.
func GetHub(bus *eventbus.EventBus) *Hub {
	hubOnce.Do(func() {
		globalHub = &Hub{
			clients: make(map[*websocket.Conn]bool),
			bus:     bus,
		}
		globalHub.listenEventBus()
	})
	return globalHub
}

// RegisterClient registra uma nova conexão WebSocket aberta.
func (h *Hub) RegisterClient(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[conn] = true
	log.Printf("🔌 Cliente WebSocket conectado. Total de conexões ativas: %d", len(h.clients))
}

// UnregisterClient remove uma conexão finalizada.
func (h *Hub) UnregisterClient(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, conn)
	log.Printf("🔌 Cliente WebSocket desconectado. Restantes: %d", len(h.clients))
}

// Broadcast envia uma mensagem JSON para todos os clientes conectados.
func (h *Hub) Broadcast(msgType string, payload interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(map[string]interface{}{
		"event":   msgType,
		"payload": payload,
	})
	if err != nil {
		log.Printf("Erro ao serializar payload de broadcast: %v", err)
		return
	}

	for conn := range h.clients {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("Aviso: falha ao enviar WebSocket para cliente: %v", err)
			conn.Close()
		}
	}
}

// listenEventBus conecta o Hub aos tópicos do barramento assíncrono.
func (h *Hub) listenEventBus() {
	chExtracted := h.bus.Subscribe("receipt:extracted")
	chFailed := h.bus.Subscribe("receipt:failed")

	go func() {
		for raw := range chExtracted {
			h.Broadcast("receipt:extracted", raw)
		}
	}()

	go func() {
		for raw := range chFailed {
			h.Broadcast("receipt:failed", raw)
		}
	}()
}
