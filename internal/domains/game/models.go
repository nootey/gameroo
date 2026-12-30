package game

import "gameroo/internal/apperr"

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

// ValidForDemo reports whether a run of a demo can have this status.
func (s Status) ValidForDemo() bool {
	return s == StatusCompleted || s == StatusDropped
}

const (
	minScore = 1
	maxScore = 10

	maxNameLength  = 255
	maxLabelLength = 100
)

// GameRequest adds or changes a game. A DLC has the ID of its base game.
type GameRequest struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type CreateGameResponse struct {
	apperr.SuccessResponse
	ID int64 `json:"id"`
}

// PlaythroughRequest adds or changes a run. The score and the label are optional. A score has at most one decimal.
// A run of a demo is completed or dropped, and its game is not a DLC.
type PlaythroughRequest struct {
	Platform Platform `json:"platform"`
	Status   Status   `json:"status"`
	EndedOn  string   `json:"ended_on"`
	Score    *float64 `json:"score"`
	Label    string   `json:"label"`
	IsDemo   bool     `json:"is_demo"`
}

// Game is a game or a DLC in the list of all games. It can have no runs.
type Game struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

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
	Score    *float64 `json:"score"`
	Status   Status   `json:"status"`
	Label    string   `json:"label"`
}

type ImportResult struct {
	Games               int
	DLCs                int
	Playthroughs        int
	SkippedPlaythroughs int
}

// Playthrough is one run of a game. ParentName is set when the game is a DLC.
type Playthrough struct {
	ID         int64    `json:"id"`
	GameID     int64    `json:"game_id"`
	Name       string   `json:"name"`
	ParentName *string  `json:"parent_name"`
	Platform   Platform `json:"platform"`
	Status     Status   `json:"status"`
	EndedOn    string   `json:"ended_on"`
	Score      *float64 `json:"score"`
	Label      *string  `json:"label"`
	IsDemo     bool     `json:"is_demo"`
	CoverURL   *string  `json:"cover_url"`
}

// Stats sums up a set of playthroughs. Played is games, DLCs, demos and replays. The average and
// Scores cover only those.
type Stats struct {
	Played         int           `json:"played"`
	Games          int           `json:"games"`
	DLCs           int           `json:"dlcs"`
	Demos          int           `json:"demos"`
	Replays        int           `json:"replays"`
	Unfinished     int           `json:"unfinished"`
	AverageScore   *float64      `json:"average_score"`
	CompletionRate float64       `json:"completion_rate"`
	BailRate       float64       `json:"bail_rate"`
	Scores         [maxScore]int `json:"scores"` // the count for scores 1.0 to 1.9 is first
}

type YearStats struct {
	Year int `json:"year"`
	Stats
}

type StatsResponse struct {
	Total Stats       `json:"total"`
	Years []YearStats `json:"years"`
}

// Details is one game with all its runs, and what critics and players think of it.
type Details struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Parent     *GameRef  `json:"parent"`
	DLCs       []GameRef `json:"dlcs"`
	URL        *string   `json:"url"`
	CoverURL   *string   `json:"cover_url"`
	Summary    *string   `json:"summary"`
	ReleasedOn *string   `json:"released_on"`
	Score      *float64  `json:"score"` // of the last run with a score
	Critics    *Rating   `json:"critics"`
	Players    *Rating   `json:"players"`
	Runs       []Run     `json:"runs"` // oldest first
}

type GameRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Rating struct {
	Score float64 `json:"score"`
	Count int32   `json:"count"`
}

// Run is a playthrough next to the one before it. ScoreChange compares it with the last run that has a score.
type Run struct {
	ID            int64    `json:"id"`
	Platform      Platform `json:"platform"`
	Status        Status   `json:"status"`
	EndedOn       string   `json:"ended_on"`
	Score         *float64 `json:"score"`
	Label         *string  `json:"label"`
	IsDemo        bool     `json:"is_demo"`
	ScoreChange   *float64 `json:"score_change"`
	DaysSinceLast *int     `json:"days_since_last"`
}
