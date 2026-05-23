package vancache

import "time"

type clock interface {
	// Epoch returns the current time in Unix seconds.
	Epoch() int64
}

type systemClock struct {
}

func (c systemClock) Epoch() int64 {
	return time.Now().Unix()
}
