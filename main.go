package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

type Article struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

var (
	kb    = make(map[string]Article)
	mutex = &sync.RWMutex{}
)

func articlesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		mutex.RLock()
		defer mutex.RUnlock()
		var articles []Article
		for _, a := range kb {
			articles = append(articles, a)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(articles)
		return
	}

	if r.Method == http.MethodPost {
		var a Article
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mutex.Lock()
		kb[a.ID] = a
		mutex.Unlock()
		w.WriteHeader(http.StatusCreated)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func main() {
	http.HandleFunc("/articles", articlesHandler)
	
	// Add some mock data
	kb["1"] = Article{ID: "1", Title: "Welcome", Content: "This is the team knowledge base."}

	fmt.Println("Knowledge Base API running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
