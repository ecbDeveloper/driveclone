package folder

import "time"

type Direction string

const (
	Bidirectional Direction = "bisync"
	Upload        Direction = "upload"
	Download      Direction = "download"
)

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
