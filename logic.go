package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
)

const BaseURL = "https://rickandmortyapi.com/api"

// Helper to fetch all pages from a specific endpoint
func fetchAllPages(endpoint string) ([]interface{}, error) {
	var allResults []interface{}
	nextURL := endpoint

	for nextURL != "" {
		resp, err := http.Get(nextURL)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		var pageData struct {
			Info struct {
				Next string `json:"next"`
			} `json:"info"`
			Results []interface{} `json:"results"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&pageData); err != nil {
			return nil, err
		}

		allResults = append(allResults, pageData.Results...)
		nextURL = pageData.Info.Next
	}
	return allResults, nil
}

// Optimized logic for Top Pairs
func calculateTopPairs(min, max, limit int) ([]PairResult, error) {
	// 1. Fetch all episodes
	episodeData, err := fetchAllPages(fmt.Sprintf("%s/episode", BaseURL))
	if err != nil {
		return nil, err
	}

	// 2. Count overlaps
	pairCounts := make(map[string]int)

	for _, e := range episodeData {
		epMap, _ := e.(map[string]interface{})
		chars := epMap["characters"].([]interface{})

		// Extract IDs from URLs
		var ids []string
		for _, c := range chars {
			url := c.(string)
			parts := strings.Split(url, "/")
			ids = append(ids, parts[len(parts)-1])
		}

		// Generate pairs for this episode
		for i := 0; i < len(ids); i++ {
			for j := i + 1; j < len(ids); j++ {
				p1, p2 := ids[i], ids[j]
				if p1 > p2 {
					p1, p2 = p2, p1
				}
				pairCounts[fmt.Sprintf("%s-%s", p1, p2)]++
			}
		}
	}

	// 3. Filter by min/max
	type tempPair struct {
		id1, id2 string
		count    int
	}
	var pairs []tempPair

	for k, v := range pairCounts {
		if v >= min && (max == 0 || v <= max) {
			ids := strings.Split(k, "-")
			pairs = append(pairs, tempPair{ids[0], ids[1], v})
		}
	}

	// 4. Sort descending by episodes
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count > pairs[j].count
	})

	// OPTIMIZATION: Slice BEFORE fetching details to avoid API spam
	if limit > 0 && len(pairs) > limit {
		pairs = pairs[:limit]
	}

	// 5. Enrich data (Concurrent Fetch)
	results := make([]PairResult, len(pairs))
	var wg sync.WaitGroup

	// Simple semaphore to prevent hitting API rate limits (RickAndMorty API is strict)
	sem := make(chan struct{}, 5)

	for i, p := range pairs {
		wg.Add(1)
		go func(idx int, pair tempPair) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire token
			defer func() { <-sem }() // Release token

			// Fetch Char 1
			c1 := getCharDetails(pair.id1)
			// Fetch Char 2
			c2 := getCharDetails(pair.id2)

			// Store in the correct index (safe because idx is unique per goroutine)
			results[idx] = PairResult{
				Character1: c1,
				Character2: c2,
				Episodes:   pair.count,
			}
		}(i, p)
	}

	wg.Wait()
	return results, nil
}

// Helper to get character details
func getCharDetails(id string) SimpleChar {
	resp, err := http.Get(fmt.Sprintf("%s/character/%s", BaseURL, id))
	if err != nil {
		return SimpleChar{Name: "Unknown", Url: ""}
	}
	defer resp.Body.Close()

	var c Character
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		return SimpleChar{Name: "Unknown", Url: ""}
	}
	return SimpleChar{Name: c.Name, Url: c.Url}
}
