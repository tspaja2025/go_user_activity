package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Event struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	Actor struct {
		Login string `json:"login"`
	} `json:"actor"`
	CreatedAt string `json:"created_at"`
}

func main() {
	if err := run(); err != nil {
		fmt.Errorf("Error: %s", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("Please provide a Github username")
	}

	username := os.Args[1]

	events, err := githubActivity(username)
	if err != nil {
		return err
	}

	if len(events) == 0 {
		fmt.Printf("No recent activity for: '%s'", username)
		return nil
	}

	printActivity(events)
	return nil
}

func printActivity(events []Event) {
	for _, event := range events {
		fmt.Printf("[%s] %s -> %s (%s)\n",
			event.CreatedAt,
			event.Actor.Login,
			event.Repo.Name,
			event.Type,
		)
	}
}

func githubActivity(username string) ([]Event, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/events/public", username)

	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		return nil, fmt.Errorf("GitHub API error: %s\n%s", response.Status, string(body))
	}

	var events []Event

	err = json.Unmarshal(body, &events)
	if err != nil {
		return nil, err
	}

	return events, nil
}
