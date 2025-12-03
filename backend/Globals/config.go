package globals

// API versioning
const (
	APIVersion = "v1"
	APIPrefix  = "/" + APIVersion
)

// Game limits
const (
	MaxRankedGamesPerDay = 10
	MaxTotalGamesPerDay  = 20
	LimitResetHours      = 24
)

// Leaderboard pagination
const (
	LeaderboardDefaultLimit = 20
	LeaderboardMaxLimit     = 100
)

// Profile
const (
	ProfileMatchHistoryLimit = 10
)
