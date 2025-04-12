package points

import (
	"time"

	"github.com/hellodhlyn/ato/internal/owntrack"
	nanoid "github.com/matoous/go-nanoid/v2"
)

const (
	SourceOwnTrack = "owntrack"
)

type Point struct {
	ID  int64  `json:"id"`
	UID string `json:"uid"`

	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude"`

	Source string `json:"source"`
	Raw    []byte `json:"raw"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewOwntrackPoint(payload *owntrack.PayloadLocation, raw []byte) *Point {
	return &Point{
		UID:       nanoid.Must(),
		Latitude:  payload.Lat,
		Longitude: payload.Lon,
		Altitude:  float64(*payload.Alt),
		Source:    SourceOwnTrack,
		Raw:       raw,
		CreatedAt: time.Unix(payload.Tst, 0),
		UpdatedAt: time.Unix(payload.Tst, 0),
	}
}
