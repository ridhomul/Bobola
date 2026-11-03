package match

import "time"

// ListFilter is the validated filter for the match history endpoint.
type ListFilter struct {
	Query    string
	Status   *Status
	HomeAway *HomeAway
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
	Sort     string
}

// ListResult is one page of matches plus the total matching count.
type ListResult struct {
	Matches []Match
	Total   int
}
