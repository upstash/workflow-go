// Command logs lists workflow runs, newest first. The filters can be combined.
//
//	go run ./examples/logs [-run <run-id>] [-url <workflow-url>] [-state RUN_FAILED] [-since 1h] [-pages 3]
package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/upstash/workflow-go"
)

func main() {
	log.SetFlags(0)
	var filter workflow.LogFilter
	flag.StringVar(&filter.RunId, "run", "", "only this run, with its steps")
	flag.StringVar(&filter.Url, "url", "", "only runs of this workflow URL")
	flag.StringVar(&filter.State, "state", "", "only runs in this state: RUN_SUCCESS, RUN_FAILED or RUN_CANCELED")
	since := flag.Duration("since", 0, "only runs of the last period, such as 1h")
	pages := flag.Int("pages", 1, "maximum number of pages to fetch, with 10 runs each")
	flag.Parse()

	if *since > 0 {
		filter.FromDate = time.Now().Add(-*since)
	}
	if err := run(filter, *pages); err != nil {
		log.Fatal(err)
	}
}

func run(filter workflow.LogFilter, pages int) error {
	// Reads QSTASH_TOKEN, and optionally QSTASH_URL, from the environment.
	client, err := workflow.NewClientWithEnv()
	if err != nil {
		return fmt.Errorf("failed to create client, is QSTASH_TOKEN set? %w", err)
	}

	cursor := ""
	for page := 1; page <= pages; page++ {
		var runs []workflow.Run
		runs, cursor, err = client.Logs(workflow.LogsOptions{
			Cursor: cursor,
			Count:  10,
			Filter: filter,
		})
		if err != nil {
			return fmt.Errorf("failed to fetch logs: %w", err)
		}
		fmt.Printf("page %d: %d workflow runs\n", page, len(runs))
		for _, r := range runs {
			printRun(r, filter.RunId != "")
		}

		// The cursor is empty on the last page.
		if cursor == "" {
			break
		}
	}
	return nil
}

func printRun(r workflow.Run, withSteps bool) {
	createdAt := time.UnixMilli(r.WorkflowRunCreatedAt).Format(time.RFC3339)
	fmt.Printf("%s  %-12s  %s  %s\n", createdAt, r.WorkflowState, r.WorkflowRunId, r.WorkflowUrl)
	if !withSteps {
		return
	}
	for _, group := range r.GroupedSteps {
		for _, step := range group.Steps {
			fmt.Printf("  %-12s  %s  %s\n", step.StepType, step.StepName, step.Out)
		}
	}
}
