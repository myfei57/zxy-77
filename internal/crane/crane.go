package crane

import "sync"

const (
	SourceCab    = "cab"
	SourceRemote = "remote"

	ActionStop    = "stop"
	ActionSwing   = "swing"
	ActionTrolley = "trolley"
	ActionRaise   = "raise"
	ActionLower   = "lower"
)

type Command struct {
	Source string  `json:"source"`
	Action string  `json:"action"`
	Axis   string  `json:"axis"`
	Angle  float64 `json:"angle"`
}

type Crane struct {
	ID           string
	mu           sync.Mutex
	CabStop      bool
	RemoteStop   bool
	Last         Command
	Sequence     uint64
	StopSequence uint64
	BlockedMoves []string
}

func New(id string) *Crane {
	return &Crane{ID: id}
}
