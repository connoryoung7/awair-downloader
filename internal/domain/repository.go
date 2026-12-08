package domain

import "time"

type ReadingRepository interface {
	InsertReading(reading Reading) error
	// LatestTimestamp returns the timestamp of the newest stored reading,
	// or the zero time if there are none.
	LatestTimestamp() (time.Time, error)
}
