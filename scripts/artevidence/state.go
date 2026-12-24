package main

import (
	"encoding/json"
	"os"
	"time"
)

type SectionInfo struct {
	Status          string   `json:"status"` // ok|failed|skipped|not_run
	DurationSeconds float64  `json:"duration_seconds"`
	CacheHits       int      `json:"cache_hits"`
	CacheMisses     int      `json:"cache_misses"`
	FailedJobs      []string `json:"failed_jobs,omitempty"`
	Error           string   `json:"error,omitempty"`
	UpdatedAt       string   `json:"updated_at"`
}

type RunSummary struct {
	Recipe      string                 `json:"recipe"`
	Out         string                 `json:"out"`
	StartedAt   string                 `json:"started_at"`
	UpdatedAt   string                 `json:"updated_at"`
	TotalSec    float64                `json:"total_seconds"`
	Sections    map[string]SectionInfo `json:"sections"`
	CacheHits   int                    `json:"cache_hits"`
	CacheMisses int                    `json:"cache_misses"`
}

func loadRunSummary(path, recipe, out string) *RunSummary {
	s := &RunSummary{Recipe: recipe, Out: out, Sections: map[string]SectionInfo{}}
	b, err := os.ReadFile(path)
	if err == nil {
		var loaded RunSummary
		if json.Unmarshal(b, &loaded) == nil {
			if loaded.Sections == nil {
				loaded.Sections = map[string]SectionInfo{}
			}
			if loaded.Recipe == recipe && loaded.Out == out {
				s = &loaded
			}
		}
	}
	if s.StartedAt == "" {
		s.StartedAt = time.Now().Format(time.RFC3339)
	}
	return s
}

func (s *RunSummary) save(path string) error {
	s.UpdatedAt = time.Now().Format(time.RFC3339)
	s.CacheHits, s.CacheMisses = 0, 0
	for _, sec := range s.Sections {
		s.CacheHits += sec.CacheHits
		s.CacheMisses += sec.CacheMisses
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
