package player

// ListFilter is the validated filter for the player list endpoint.
type ListFilter struct {
	Query      string
	Position   *Position
	ClubStatus *ClubStatus
	Archived   string
	Limit      int
	Offset     int
	Sort       string
}

// ListResult is one page of players plus the total matching count.
type ListResult struct {
	Players []Player
	Total   int
}
