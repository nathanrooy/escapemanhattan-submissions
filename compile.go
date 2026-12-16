package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const pageSize = 25

type Entry struct {
	Rank             int       `json:"rank"`
	ID               string    `json:"id"`
	AthleteName      string    `json:"athlete_name"`
	Title            string    `json:"title"`
	Date             string    `json:"date"`
	VerificationURL  string    `json:"verification_url"`
	EscapeMeters     float64   `json:"escape_meters"`
	EscapePathMeters float64   `json:"escape_path_meters"`
	DurationSeconds  int64     `json:"duration_seconds"`
	PointManhattan   []float64 `json:"point_manhattan,omitempty"`
	PathBefore       string    `json:"path_before,omitempty"`
	PathEscape       string    `json:"path_escape,omitempty"`
	PathAfter        string    `json:"path_after,omitempty"`
}

type Page struct {
	Category     string         `json:"category"`
	Page         int            `json:"page"`
	PageSize     int            `json:"page_size"`
	TotalPages   int            `json:"total_pages"`
	RecordMeters float64        `json:"record_meters"`
	Counts       map[string]int `json:"counts"`
	Entries      []Entry        `json:"entries"`
}

func main() {

	// get the available leaderboard directories
	dirs, err := os.ReadDir("submissions")
	if err != nil {
		if os.IsNotExist(err) {
			log.Fatalf("submissions directory not found")
		}
		log.Fatalf("discover categories: %v", err)
	}

	// parse the submission directories into categories
	var categories []string
	for _, e := range dirs {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			categories = append(categories, e.Name())
		}
	}

	byCategory := make(map[string][]Entry, len(categories))
	counts := make(map[string]int, len(categories))

	// loop through each category and load all submissions
	for _, cat := range categories {
		entries, err := loadCategory(filepath.Join("submissions", cat))
		if err != nil {
			log.Fatalf("load %s: %v", cat, err)
		}
		byCategory[cat] = entries
		counts[cat] = len(entries)
	}

	// clean out the old leaderboard
	if err := os.RemoveAll("leaderboard"); err != nil {
		log.Fatalf("clean leaderboard: %v", err)
	}

	// create the new leaderboard directory structure
	for _, cat := range categories {
		entries := byCategory[cat]
		if len(entries) == 0 {
			continue
		}

		// create the output directory for this category
		outDir := filepath.Join("leaderboard", cat)
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			log.Fatalf("mkdir %s: %v", outDir, err)
		}

		// set global metadata for the category
		totalPages := (len(entries) + pageSize - 1) / pageSize
		recordMeters := entries[0].EscapeMeters

		// paginate across all sorted submissions
		for p := 0; p < totalPages; p++ {

			// get the start and end index for the current leaderboard page
			start := p * pageSize
			end := min(start+pageSize, len(entries))

			// construct the leaderboard for the current page
			page := Page{
				Category:     cat,
				Page:         p + 1,
				PageSize:     pageSize,
				TotalPages:   totalPages,
				RecordMeters: recordMeters,
				Counts:       counts,
				Entries:      entries[start:end],
			}

			// marshall the current leaderboard page into json
			out, err := json.MarshalIndent(page, "", "  ")
			if err != nil {
				log.Fatalf("marshal %s page %d: %v", cat, p+1, err)
			}
			out = append(out, '\n')

			// write the current page
			outPath := filepath.Join(outDir, fmt.Sprintf("page-%d.json", p+1))
			if err := os.WriteFile(outPath, out, 0o644); err != nil {
				log.Fatalf("write %s: %v", outPath, err)
			}
		}

		log.Printf("%s: %d entries -> %d page(s)", cat, len(entries), totalPages)
	}
}

func loadCategory(dir string) ([]Entry, error) {

	// get all files within the current category directory
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	// load all submissions in this category
	var entries []Entry
	for _, f := range files {

		// ignore directories and non-json files
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}

		// read the json file
		raw, err := os.ReadFile(filepath.Join(dir, f.Name()))
		if err != nil {
			return nil, err
		}

		// unmarshal the submission json
		var e Entry
		if err := json.Unmarshal(raw, &e); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name(), err)
		}
		e.ID = strings.TrimSuffix(f.Name(), ".json")
		entries = append(entries, e)
	}

	// sort entries by escape meters, then duration, then date, then id
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].EscapeMeters != entries[j].EscapeMeters {
			return entries[i].EscapeMeters > entries[j].EscapeMeters
		}
		if entries[i].DurationSeconds != entries[j].DurationSeconds {
			return entries[i].DurationSeconds < entries[j].DurationSeconds
		}
		if entries[i].Date != entries[j].Date {
			return entries[i].Date < entries[j].Date
		}
		return entries[i].ID < entries[j].ID
	})

	// set the rank for each entry
	for i := range entries {
		entries[i].Rank = i + 1
	}
	return entries, nil
}
