package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func FuzzArticlesHandler(f *testing.F) {
	f.Add([]byte(`{"id":"2","title":"Test","content":"Test content"}`))
	f.Add([]byte(`invalid json`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, data []byte) {
		req := httptest.NewRequest(http.MethodPost, "/articles", bytes.NewBuffer(data))
		w := httptest.NewRecorder()
		
		articlesHandler(w, req)
		
		// The fuzz test ensures the handler doesn't panic on malformed data.
	})
}
