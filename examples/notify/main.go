// Command notify lists the workflow runs that wait for an event, then notifies them.
//
//	go run ./examples/notify <event-id> [event-data]
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/upstash/workflow-go"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 || len(os.Args) > 3 {
		log.Fatal("usage: notify <event-id> [event-data]")
	}
	eventData := `{"userId":"testUser"}`
	if len(os.Args) == 3 {
		eventData = os.Args[2]
	}
	if err := run(os.Args[1], []byte(eventData)); err != nil {
		log.Fatal(err)
	}
}

func run(eventId string, eventData []byte) error {
	// Reads QSTASH_TOKEN, and optionally QSTASH_URL, from the environment.
	client, err := workflow.NewClientWithEnv()
	if err != nil {
		return fmt.Errorf("failed to create client, is QSTASH_TOKEN set? %w", err)
	}

	// A run becomes a waiter when it reaches a context.waitForEvent step.
	waiters, err := client.Waiters(eventId)
	if err != nil {
		return fmt.Errorf("failed to fetch waiters: %w", err)
	}
	fmt.Printf("%d workflow runs wait for event %q\n", len(waiters), eventId)

	// The event data is passed to the waiting runs as is.
	messages, err := client.Notify(eventId, eventData)
	if err != nil {
		return fmt.Errorf("failed to notify event: %w", err)
	}
	for _, message := range messages {
		if message.Error != nil {
			fmt.Printf("failed to notify %s: %v\n", message.Waiter.Url, message.Error)
			continue
		}
		fmt.Printf("notified %s, message ID: %s\n", message.Waiter.Url, message.MessageId)
	}
	return nil
}
