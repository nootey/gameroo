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

// Playthrough is one run of a game. ParentName is set when the game is a DLC.
type Playthrough struct {
	ID         int64    `json:"id"`
	GameID     int64    `json:"game_id"`
	Name       string   `json:"name"`
	ParentName *string  `json:"parent_name"`
	Platform   Platform `json:"platform"`
	Status     Status   `json:"status"`
	EndedOn    string   `json:"ended_on"`
	Score      *int16   `json:"score"`
	Label      *string  `json:"label"`
	CoverURL   *string  `json:"cover_url"`
}

// Stats sums up a set of playthroughs. Played is games, DLCs and replays. The average and Scores cover only those.
type Stats struct {
	Played         int           `json:"played"`
	Games          int           `json:"games"`
	DLCs           int           `json:"dlcs"`
	Replays        int           `json:"replays"`
	Unfinished     int           `json:"unfinished"`
	AverageScore   *float64      `json:"average_score"`
	CompletionRate float64       `json:"completion_rate"`
	BailRate       float64       `json:"bail_rate"`
	Scores         [maxScore]int `json:"scores"` // the count for score 1 is first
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
	Score      *int16    `json:"score"` // of the last run with a score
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
	Score         *int16   `json:"score"`
	Label         *string  `json:"label"`
	ScoreChange   *int16   `json:"score_change"`
	DaysSinceLast *int     `json:"days_since_last"`
}
