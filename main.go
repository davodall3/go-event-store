package main

import (
	"fmt"
	"strings"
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

func (es *EventStore) GetByType(eventType string) []Event {
	return es.Filter(func(e Event) bool {
		return e.Type == eventType
	})
}

func (es *EventStore) FindAfter(timestamp time.Time) []Event {
	return es.Filter(func(e Event) bool {
		return e.Timestamp.After(timestamp)
	})
}

func (es *EventStore) GetRange(startID, endID int) []Event {
	if startID > endID {
		return make([]Event, 0)
	}
	return es.Filter(func(e Event) bool {
		return e.ID >= startID && e.ID <= endID
	})
}

func (es *EventStore) Filter(predicate func(Event) bool) []Event {
	result := make([]Event, 0, len(es.Events))
	for _, event := range es.Events {
		if predicate(event) {
			result = append(result, event)
		}
	}
	return result
}

func main() {
	store := NewEventStore()

	id1 := store.Add("user.login", "user: alice")
	store.Add("user.logout", "user: alice")
	store.Add("user.login", "user: bob")
	checkpoint := time.Now()
	time.Sleep(10 * time.Millisecond)
	store.Add("payment.made", "amount: 100")
	store.Add("user.login", "user: carol")

	if event, ok := store.GetByID(id1); ok {
		fmt.Printf("Event %d: %s - %s at %v\n",
			event.ID, event.Type, event.Data, event.Timestamp)
	}
	fmt.Printf("Total events: %d\n", store.Count())

	logins := store.GetByType("user.login")
	fmt.Printf("Found logins: %d\n", len(logins))
	for _, e := range logins {
		fmt.Printf("  ID=%d %s\n", e.ID, e.Data)
	}

	rangeEvents := store.GetRange(2, 4)
	fmt.Printf("Event with range ID 2..4: %d\n", len(rangeEvents))
	for _, e := range rangeEvents {
		fmt.Printf("  ID=%d %s\n", e.ID, e.Type)
	}

	recent := store.FindAfter(checkpoint)
	fmt.Printf("After checkpoint: %d events\n", len(recent))
	for _, e := range recent {
		fmt.Printf("  %s: %s\n", e.Type, e.Data)
	}

	onlyLogins := store.Filter(func(e Event) bool {
		return e.Type == "user.login"
	})
	fmt.Printf("Found only logins: %d\n", len(onlyLogins))

	evenIDs := store.Filter(func(e Event) bool {
		return e.ID%2 == 0
	})
	fmt.Printf("Found even IDs: %d\n", len(evenIDs))

	aboutAlice := store.Filter(func(e Event) bool {
		return strings.Contains(e.Data, "alice")
	})
	fmt.Printf("About alice: %d\n", len(aboutAlice))
}
