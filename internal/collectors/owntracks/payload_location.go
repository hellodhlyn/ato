package owntracks

// Location represents a device location message in OwnTracks
// Specification: https://owntracks.org/booklet/tech/json/#_typelocation
type PayloadLocation struct {
	Type      string   `json:"_type"`
	ID        *string  `json:"_id,omitempty"`        // Random identifier for message correlation
	Acc       *int     `json:"acc,omitempty"`        // Accuracy of location in meters
	Alt       *int     `json:"alt,omitempty"`        // Altitude above sea level in meters
	Batt      *int     `json:"batt,omitempty"`       // Device battery level in percent
	Bs        *int     `json:"bs,omitempty"`         // Battery Status: 0=unknown, 1=unplugged, 2=charging, 3=full
	Cog       *int     `json:"cog,omitempty"`        // Course over ground in degrees
	Lat       float64  `json:"lat"`                  // Latitude in degrees (required)
	Lon       float64  `json:"lon"`                  // Longitude in degrees (required)
	Rad       *int     `json:"rad,omitempty"`        // Radius around region in meters
	T         *string  `json:"t,omitempty"`          // Trigger for location report
	Tid       *string  `json:"tid,omitempty"`        // Tracker ID
	Tst       int64    `json:"tst"`                  // UNIX timestamp of location fix (required)
	Vac       *int     `json:"vac,omitempty"`        // Vertical accuracy of altitude in meters
	Vel       *int     `json:"vel,omitempty"`        // Velocity in km/h
	P         *float64 `json:"p,omitempty"`          // Barometric pressure in kPa
	Poi       *string  `json:"poi,omitempty"`        // Point of interest name
	Image     *string  `json:"image,omitempty"`      // Base64 encoded image
	Imagename *string  `json:"imagename,omitempty"`  // Name of the image
	Conn      *string  `json:"conn,omitempty"`       // Internet connectivity status
	Tag       *string  `json:"tag,omitempty"`        // Name of the tag
	Topic     *string  `json:"topic,omitempty"`      // Original publish topic
	Inregions []string `json:"inregions,omitempty"`  // List of regions device is currently in
	Inrids    []string `json:"inrids,omitempty"`     // List of region IDs device is currently in
	SSID      *string  `json:"SSID,omitempty"`       // WLAN name
	BSSID     *string  `json:"BSSID,omitempty"`      // Access point identifier
	CreatedAt *int64   `json:"created_at,omitempty"` // Message construction timestamp
	M         *int     `json:"m,omitempty"`          // Monitoring mode (1=significant, 2=move)
}
