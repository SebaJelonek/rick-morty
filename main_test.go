package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchEndpoint(t *testing.T) {

	mux := http.NewServeMux()
	mux.HandleFunc("/search", SearchHandler)

	req, _ := http.NewRequest("GET", "/search?term=rick&limit=1", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Search handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func TestTopPairsLogic(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/top-pairs", TopPairsHandler)

	req, _ := http.NewRequest("GET", "/top-pairs?min=9999", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("TopPairs handler crashed or failed: got %v want %v",
			status, http.StatusOK)
	}
}
