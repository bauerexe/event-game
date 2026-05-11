package domain

import "time"

type Event struct {
	At       time.Time
	PlayerID int
	EventID  int
	Extra    string
}

type State string

const (
	StateSuccess State = "SUCCESS"
	StateFail    State = "FAIL"
	StateDisqual State = "DISQUAL"
)

type LogEntry struct {
	At      time.Time
	Message string
}

type ReportRow struct {
	State            State
	PlayerID         int
	TimeSpent        time.Duration
	AvgFloorClear    time.Duration
	BossKillTime     time.Duration
	FinalHP          int
	disqualified     bool
	bossEnteredAt    *time.Time
	dungeonEnteredAt *time.Time
}
