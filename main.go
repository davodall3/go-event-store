package main

import (
	"fmt"
	"time"
)

type Event struct {
	ID        int
	Type      string
	Data      string
	Timestamp time.Time
}

type EventStore struct {
	Events []Event
	nextID int
}

func NewEventStore() *EventStore {
	return &EventStore{
		Events: make([]Event, 0),
		nextID: 1,
	}
}

func (es *EventStore) Add(eventType string, data string) int {
	event := Event{
		ID:        es.nextID,
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	}
	es.nextID++
	es.Events = append(es.Events, event)
	return event.ID
}

func (es *EventStore) GetAll() []Event {
	result := make([]Event, len(es.Events))
	copy(result, es.Events)
	return result
}

func (es *EventStore) GetByID(id int) (Event, bool) {
	for _, event := range es.Events {
		if event.ID == id {
			return event, true
		}
	}
	return Event{}, false
}

func (es *EventStore) Count() int {
	return len(es.Events)
}

func main() {
	store := NewEventStore()

	id1 := store.Add("user.login", "user: alice")
	id2 := store.Add("user.logout", "user: alice")

	if event, ok := store.GetByID(id1); ok {
		fmt.Printf("Event %d: %s - %s at %v\n",
			event.ID, event.Type, event.Data, event.Timestamp)
	}

	if event, ok := store.GetByID(id2); ok {
		fmt.Printf("Event %d: %s - %s at %v\n",
			event.ID, event.Type, event.Data, event.Timestamp)
	}

	fmt.Printf("Total events: %d\n", store.Count())
}
