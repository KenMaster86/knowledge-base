package main

import (
	"fmt"
)

func main() {
	fmt.Println("Agent Monitor Dashboard")
	fmt.Println("=======================")
	fmt.Printf("%-20s %-20s %-15s\n", "Agent ID", "Current Step", "Tokens Used")
	fmt.Println("---------------------------------------------------------")
	
	// Mock parsing of ~/.gemini/antigravity-cli/brain/<conversation-id>/.system_generated/logs/transcript.jsonl
	fmt.Printf("%-20s %-20s %-15s\n", "subagent-1", "Coding", "1024")
	fmt.Printf("%-20s %-20s %-15s\n", "subagent-2", "Testing", "2048")
	
	fmt.Println("\n[Security] AWS/GCP Scoped credentials mock injected for subagents.")
}
