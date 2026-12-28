// Command trigger starts a new workflow run and prints its run ID.
//
//	go run ./examples/trigger <workflow-url> [json-payload]
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/upstash/workflow-go"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 || len(os.Args) > 3 {
		log.Fatal("usage: trigger <workflow-url> [json-payload]")
	}
	payload := `{"userId":12345,"action":"purchase","items":["item1","item2"]}`
	if len(os.Args) == 3 {
		payload = os.Args[2]
	}
	if err := run(os.Args[1], []byte(payload)); err != nil {
		log.Fatal(err)
	}
}

func run(url string, payload []byte) error {
	if !json.Valid(payload) {
		return errors.New("the payload is not valid JSON")
	}

	// Reads QSTASH_TOKEN, and optionally QSTASH_URL, from the environment.
	client, err := workflow.NewClientWithEnv()
	if err != nil {
		return fmt.Errorf("failed to create client, is QSTASH_TOKEN set? %w", err)
	}

	runId, err := client.Trigger(workflow.TriggerOptions{
		Url:    url,
		Body:   payload,
		Header: http.Header{"Content-Type": []string{"application/json"}},
		// Retry each failing step at most twice.
		Retries: workflow.Retry(2),
		// Start at most 10 steps per second, and run at most 5 at the same time,
		// across all the runs that share this key.
		FlowControlKey: "my-flow-control-key",
		Rate:           10,
		Parallelism:    5,
	})
	if err != nil {
		return fmt.Errorf("failed to trigger workflow run: %w", err)
	}
	fmt.Println(runId)
	return nil
}
