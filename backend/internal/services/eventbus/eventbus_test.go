package eventbus

import (
	"sync"
	"testing"
	"time"
)

func TestEventBus_PubSub(t *testing.T) {
	bus := GetBus()
	ch := bus.Subscribe("test:topic")

	var wg sync.WaitGroup
	wg.Add(1)

	var received string
	go func() {
		defer wg.Done()
		select {
		case msg := <-ch:
			if s, ok := msg.(string); ok {
				received = s
			}
		case <-time.After(1 * time.Second):
			t.Error("Timeout aguardando mensagem")
		}
	}()

	bus.Publish("test:topic", "payload_teste")
	wg.Wait()

	if received != "payload_teste" {
		t.Errorf("Esperava 'payload_teste', obteve '%s'", received)
	}
}
