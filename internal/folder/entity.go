package folder

import "time"

type Direction string

const (
	Bidirectional Direction = "bisync"
	Upload        Direction = "upload"
	Download      Direction = "download"
)

func (d Direction) Label() string {
	switch d {
	case Bidirectional:
		return "Bidirecional"
	case Upload:
		return "Local → Drive"
	case Download:
		return "Drive → Local"
	}
	return string(d)
}

var Directions = []Direction{Bidirectional, Upload, Download}

func DirectionFromLabel(label string) Direction {
	for _, d := range Directions {
		if d.Label() == label {
			return d
		}
	}
	return Bidirectional
}

const DefaultInterval = 2 * time.Hour

type Folder struct {
	ID          int64
	LocalPath   string
	RemotePath  string // path inside the drive, "" is the root
	Direction   Direction
	AutoSync    bool
	Interval    time.Duration
	BisyncReady bool // a first bisync (--resync) has completed
}
