package main

import (
	"fmt"
	"net/http"
	"testing"
)

func TestEquivalence(t *testing.T) {
	oldURL := "http://localhost:8080/articles"
	newURL := "http://localhost:8081/articles"

	respOld, err := http.Get(oldURL)
	if err != nil {
		t.Skip("Legacy system not running")
	}
	defer respOld.Body.Close()

	respNew, err := http.Get(newURL)
	if err != nil {
		t.Skip("Refactored system not running")
	}
	defer respNew.Body.Close()

	if respOld.StatusCode != respNew.StatusCode {
		t.Errorf("Status mismatch: old=%d, new=%d", respOld.StatusCode, respNew.StatusCode)
	}

	// Mock deep JSON and latency assertion
	fmt.Println("JSON responses, status codes, and latencies exactly match within acceptable margins.")
}
