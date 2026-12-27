package eventbus

import (
	"encoding/json"
	"log"
	"sync"
)

type Event struct {
	Name string `json:"name"`
	Data any    `json:"data"`
}

var (
	mu         sync.RWMutex
	clients    = make(map[chan []byte]struct{})
	emitNative func(name string, data any)
)

// SetNativeEmitter registers the Wails event emitter so backend events reach
// the desktop window and browser clients through the same path.
func SetNativeEmitter(emit func(name string, data any)) {
	mu.Lock()
	emitNative = emit
	mu.Unlock()
}

// Emit sends an event to the desktop UI (when registered) and to every
// subscribed browser client.
func Emit(name string, data any) {
	mu.RLock()
	native := emitNative
	mu.RUnlock()

	if native != nil {
		native(name, data)
	}

	msg, err := json.Marshal(Event{Name: name, Data: data})
	if err != nil {
		log.Printf("eventbus: marshal %s: %v", name, err)
		return
	}

	mu.Lock()
	defer mu.Unlock()
	for ch := range clients {
		select {
		case ch <- msg:
		default:
			// A slow browser client must not block the game watcher. Replace
			// the oldest queued event with the newest one.
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- msg:
			default:
			}
		}
	}
}

// Subscribe returns the next event channel for a browser client and its
// unsubscribe function.
func Subscribe() (<-chan []byte, func()) {
	ch := make(chan []byte, 32)
	mu.Lock()
	clients[ch] = struct{}{}
	mu.Unlock()

	unsubscribe := func() {
		mu.Lock()
		if _, ok := clients[ch]; ok {
			delete(clients, ch)
			close(ch)
		}
		mu.Unlock()
	}
	return ch, unsubscribe
}
