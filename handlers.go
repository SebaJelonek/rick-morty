package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

// Endpoint 1: /search [cite: 5]
func SearchHandler(w http.ResponseWriter, r *http.Request) {
	term := r.URL.Query().Get("term")      // [cite: 10]
	limitStr := r.URL.Query().Get("limit") // [cite: 11]

	if term == "" {
		http.Error(w, "term parameter is required", http.StatusBadRequest)
		return
	}

	var limit int
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	// Concurrent fetch for Characters, Locations, Episodes
	var wg sync.WaitGroup
	var results []SearchResult
	var mu sync.Mutex

	endpoints := map[string]string{
		"character": "/character",
		"location":  "/location",
		"episode":   "/episode",
	}

	for rType, endpoint := range endpoints {
		wg.Add(1)
		go func(t, ep string) {
			defer wg.Done()
			// The API supports filtering by name: /character/?name={term}
			// Note: This API returns 404 if no results found, which needs handling
			resp, err := http.Get(BaseURL + ep + "/?name=" + term)
			if err != nil || resp.StatusCode != 200 {
				return
			}
			defer resp.Body.Close()

			var data struct {
				Results []map[string]interface{} `json:"results"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&data); err == nil {
				mu.Lock()
				for _, item := range data.Results {
					results = append(results, SearchResult{
						Name: item["name"].(string), // [cite: 14]
						Type: t,                     // [cite: 15]
						Url:  item["url"].(string),  // [cite: 15]
					})
				}
				mu.Unlock()
			}
		}(rType, endpoint)
	}

	wg.Wait()

	// Apply limit if specified [cite: 12]
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// Endpoint 2: /top-pairs [cite: 29]
func TopPairsHandler(w http.ResponseWriter, r *http.Request) {
	minStr := r.URL.Query().Get("min")
	maxStr := r.URL.Query().Get("max")
	limitStr := r.URL.Query().Get("limit")

	min, _ := strconv.Atoi(minStr)
	max, _ := strconv.Atoi(maxStr)
	limit, _ := strconv.Atoi(limitStr)
	if limit == 0 {
		limit = 20 // Default [cite: 36]
	}

	// Delegate to logic layer
	pairs, err := calculateTopPairs(min, max, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Apply limit to pairs
	if len(pairs) > limit {
		pairs = pairs[:limit]
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pairs)
}
