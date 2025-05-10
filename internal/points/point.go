package points

import (
	"time"

	"github.com/hellodhlyn/ato/internal/collectors/owntracks"
	nanoid "github.com/matoous/go-nanoid/v2"
)

const (
	SourceOwnTracks = "owntracks"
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

func NewOwnTracksPoint(payload *owntracks.PayloadLocation, raw []byte) *Point {
	return &Point{
		UID:       nanoid.Must(),
		Latitude:  payload.Lat,
		Longitude: payload.Lon,
		Altitude:  float64(*payload.Alt),
		Source:    SourceOwnTracks,
		Raw:       raw,
		CreatedAt: time.Unix(payload.Tst, 0),
		UpdatedAt: time.Unix(payload.Tst, 0),
	}
}
