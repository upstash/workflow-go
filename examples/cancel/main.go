// Command cancel cancels ongoing workflow runs.
//
//	go run ./examples/cancel <run-id>...
//	go run ./examples/cancel -url <workflow-url>
//	go run ./examples/cancel -all
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"

	"github.com/upstash/workflow-go"
)

func main() {
	log.SetFlags(0)
	url := flag.String("url", "", "cancel the ongoing runs among the latest 100 runs of this workflow URL")
	all := flag.Bool("all", false, "cancel all the ongoing runs")
	flag.Parse()

	if err := run(flag.Args(), *url, *all); err != nil {
		log.Fatal(err)
	}
}

func run(runIds []string, url string, all bool) error {
	modes := 0
	for _, set := range []bool{len(runIds) > 0, url != "", all} {
		if set {
			modes++
		}
	}
	if modes != 1 {
		return errors.New("pass one of: run IDs, -url or -all")
	}

	// Reads QSTASH_TOKEN, and optionally QSTASH_URL, from the environment.
	client, err := workflow.NewClientWithEnv()
	if err != nil {
		return fmt.Errorf("failed to create client, is QSTASH_TOKEN set? %w", err)
	}

	var canceled int
	switch {
	case all:
		canceled, err = client.CancelAll()
	case url != "":
		canceled, err = cancelByUrl(client, url)
	case len(runIds) == 1:
		// Fails if the run is not ongoing.
		canceled, err = 1, client.Cancel(runIds[0])
	default:
		canceled, err = client.CancelMany(runIds)
	}
	if err != nil {
		return fmt.Errorf("failed to cancel: %w", err)
	}
	fmt.Printf("canceled %d workflow runs\n", canceled)
	return nil
}

// cancelByUrl finds the ongoing runs of a workflow in its latest logs, and cancels them.
func cancelByUrl(client *workflow.Client, url string) (int, error) {
	runs, _, err := client.Logs(workflow.LogsOptions{
		Count:  100,
		Filter: workflow.LogFilter{Url: url},
	})
	if err != nil {
		return 0, err
	}
	var runIds []string
	for _, r := range runs {
		if r.WorkflowState == "RUN_STARTED" {
			runIds = append(runIds, r.WorkflowRunId)
		}
	}
	// Without this check, an empty list would cancel all the ongoing runs.
	if len(runIds) == 0 {
		return 0, nil
	}
	return client.CancelMany(runIds)
}
