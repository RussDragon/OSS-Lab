package experiment

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func NewExperiment(pipeline, model string, configDir string) (*Experiment, error) {
	expID := GenerateExperimentID(pipeline, configDir)

	expDir := filepath.Join(configDir, string(expID))
	if err := os.MkdirAll(expDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create experiment directory: %w", err)
	}

	return &Experiment{
		ID:        expID,
		Directory: expDir,
		Timestamp: time.Now(),
		Config: Config{
			Pipeline: pipeline,
		},
	}, nil
}

func GenerateExperimentID(pipeline string, configDir string) ExperimentID {
	date := time.Now().Format("2006-01-02")
	version := "v1"

	if entries, err := os.ReadDir(configDir); err == nil {
		prefix := fmt.Sprintf("%s-%s-", date, pipeline)
		count := 0
		for _, entry := range entries {
			if entry.IsDir() && strings.HasPrefix(entry.Name(), prefix) {
				count++
			}
		}
		if count > 0 {
			version = fmt.Sprintf("v%d", count+1)
		}
	}

	return ExperimentID(fmt.Sprintf("%s-%s-%s", date, pipeline, version))
}
