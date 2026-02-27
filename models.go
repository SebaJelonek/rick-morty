package main

// External API Structures
type RMResponse struct {
	Results []interface{} `json:"results"` // Generic to handle different types
	Info    struct {
		Next  string `json:"next"`
		Pages int    `json:"pages"`
	} `json:"info"`
}

type Character struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Episode []string `json:"episode"` // URLs
	Url     string   `json:"url"`
}

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Episode struct {
	Name       string   `json:"name"`
	Url        string   `json:"url"`
	Characters []string `json:"characters"` // URLs
}

// Output Structures for /search [cite: 13, 14, 15]
type SearchResult struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Url  string `json:"url"`
}

// Output Structures for /top-pairs [cite: 37, 38, 39, 40]
type PairResult struct {
	Character1 SimpleChar `json:"character1"`
	Character2 SimpleChar `json:"character2"`
	Episodes   int        `json:"episodes"`
}

type SimpleChar struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}
