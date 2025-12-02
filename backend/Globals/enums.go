package globals

// match result enum
func NewMatchResult() *MatchResults {
	return &MatchResults{
		WIN:       "WIN",
		LOSS:      "LOSS",
		UNDECIDED: "UNDECIDED",
	}
}

type MatchResults struct {
	WIN       string
	LOSS      string
	UNDECIDED string
}
