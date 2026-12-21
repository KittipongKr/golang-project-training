package ttime

import "time"

var Ttime time.Time

func TimeStart() {
	Ttime = time.Now()
}
