package experiment

import "time"

type ExperimentID string

type Experiment struct {
	ID        ExperimentID
	Directory string
	Timestamp time.Time
	Config    Config
}

type Config struct {
	Pipeline    string
	Model       string
	APIURL      string
	APIKey      string
	Concurrency int
}
