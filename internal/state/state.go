package state

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const StatusFile = ".qube/status.json"

type Status struct {
	ProjectName string    `json:"project_name"`
	State       string    `json:"state"` // "running", "stopped", "destroyed"
	Backend     string    `json:"backend"`
	Packages    []string  `json:"packages"`
	StartedAt   time.Time `json:"started_at,omitempty"`
	StoppedAt   time.Time `json:"stopped_at,omitempty"`
}

func Load() (*Status, error) {
	data, err := os.ReadFile(StatusFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read %s: %w", StatusFile, err)
	}
	var s Status
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", StatusFile, err)
	}
	return &s, nil
}

func Save(s *Status) error {
	if err := os.MkdirAll(".qube", 0755); err != nil {
		return fmt.Errorf("failed to create .qube: %w", err)
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal status: %w", err)
	}
	if err := os.WriteFile(StatusFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", StatusFile, err)
	}
	return nil
}
