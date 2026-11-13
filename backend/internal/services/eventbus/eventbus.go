package eventbus

import (
	"sync"
)

// Event representa um evento trafegado pelo barramento assíncrono.
type Event struct {
	Topic   string
	Payload interface{}
}

// EventBus é um barramento de eventos in-memory baseado em Go channels e goroutines.
type EventBus struct {
	mu          sync.RWMutex
	subscribers map[string][]chan interface{}
}

var (
	globalBus  *EventBus
	busOnce    sync.Once
)

// GetBus retorna a instância única do barramento de eventos.
func GetBus() *EventBus {
	busOnce.Do(func() {
		globalBus = &EventBus{
			subscribers: make(map[string][]chan interface{}),
		}
	})
	return globalBus
}

// Subscribe assina um tópico específico retornando um canal para leitura de eventos.
func (b *EventBus) Subscribe(topic string) <-chan interface{} {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan interface{}, 20)
	b.subscribers[topic] = append(b.subscribers[topic], ch)
	return ch
}

// Publish publica um payload em um tópico, despachando para todos os assinantes em goroutines.
func (b *EventBus) Publish(topic string, payload interface{}) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	subs, exists := b.subscribers[topic]
	if !exists {
		return
	}

	for _, ch := range subs {
		go func(c chan interface{}) {
			// Disparo não-bloqueante
			select {
			case c <- payload:
			default:
			}
		}(ch)
	}
}
