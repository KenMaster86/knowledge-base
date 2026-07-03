package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type LogEntry struct {
	Method  string              `json:"method"`
	Path    string              `json:"path"`
	Headers map[string][]string `json:"headers"`
	Body    string              `json:"body"`
}

func main() {
	f, err := os.Open("traffic_log.json")
	if err != nil {
		fmt.Println("Error opening log:", err)
		return
	}
	defer f.Close()

	decoder := json.NewDecoder(f)
	client := &http.Client{}

	for {
		var entry LogEntry
		if err := decoder.Decode(&entry); err == io.EOF {
			break
		} else if err != nil {
			fmt.Println("Error decoding:", err)
			break
		}

		url := "http://localhost:8080" + entry.Path
		req, err := http.NewRequest(entry.Method, url, bytes.NewBuffer([]byte(entry.Body)))
		if err != nil {
			fmt.Println("Error creating request:", err)
			continue
		}

		for k, v := range entry.Headers {
			for _, vv := range v {
				req.Header.Add(k, vv)
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("Error sending request:", err)
			continue
		}
		
		fmt.Printf("Replayed %s %s -> Status: %s\n", entry.Method, entry.Path, resp.Status)
		resp.Body.Close()
	}
}
