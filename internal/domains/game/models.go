package game

type Type string

const (
	TypeGame Type = "game"
	TypeDLC  Type = "dlc"
)

type Platform string

const (
	PlatformPC Platform = "pc"
	PlatformPS Platform = "ps"
)

func (p Platform) Valid() bool {
	return p == PlatformPC || p == PlatformPS
}

type Status string

const (
	StatusCompleted Status = "completed"
	StatusReplayed  Status = "replayed"
	StatusPaused    Status = "paused"
	StatusDropped   Status = "dropped"
)

func (s Status) Valid() bool {
	switch s {
	case StatusCompleted, StatusReplayed, StatusPaused, StatusDropped:
		return true
	}
	return false
}

const (
	minScore = 1
	maxScore = 10
)

// History is the import file. Keys link a DLC to its game inside the file.
type History struct {
	Version int           `json:"version"`
	Games   []HistoryGame `json:"games"`
}

type HistoryGame struct {
	Key          string               `json:"key"`
	Name         string               `json:"name"`
	Type         Type                 `json:"type"`
	Parent       string               `json:"parent"`
	Playthroughs []HistoryPlaythrough `json:"playthroughs"`
}

type HistoryPlaythrough struct {
	ID       string   `json:"id"`
	Platform Platform `json:"platform"`
	Date     string   `json:"date"`
	Score    *int16   `json:"score"`
	Status   Status   `json:"status"`
	Label    string   `json:"label"`
}

type ImportResult struct {
	Games               int
	DLCs                int
	Playthroughs        int
	SkippedPlaythroughs int
}
