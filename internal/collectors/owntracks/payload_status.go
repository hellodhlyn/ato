package owntracks

// Status represents a device status message in OwnTracks
// Specification: https://owntracks.org/booklet/tech/json/#_typestatus
type PayloadStatus struct {
	Type string  `json:"_type"`         // Always "status"
	ID   *string `json:"_id,omitempty"` // Random identifier for message correlation

	// Platform specific elements
	IOS     *IOSStatus     `json:"iOS,omitempty"`     // iOS specific status elements
	Android *AndroidStatus `json:"android,omitempty"` // Android specific status elements
}

// IOSStatus contains iOS specific status information
// The document says the type of `backgroundRefreshStatus` is bool, but it's actually a string
type IOSStatus struct {
	AltimeterAuthorizationStatus         *string `json:"altimeterAuthorizationStatus,omitempty"`         // Used for steps, as defined in CMAuthorizationStatus
	AltimeterIsRelativeAltitudeAvailable *bool   `json:"altimeterIsRelativeAltitudeAvailable,omitempty"` // Used for steps, as defined in isRelativeAltitudeAvailable
	BackgroundRefreshStatus              *string `json:"backgroundRefreshStatus,omitempty"`              // As defined in UIBackgroundRefreshStatusAvailable
	DeviceIdentifierForVendor            *string `json:"deviceIdentifierForVendor,omitempty"`            // Used for default DeviceID, as defined in identifierForVendor
	DeviceModel                          *string `json:"deviceModel,omitempty"`                          // As defined in model
	DeviceSystemName                     *string `json:"deviceSystemName,omitempty"`                     // As defined in systemName
	DeviceSystemVersion                  *string `json:"deviceSystemVersion,omitempty"`                  // As defined in systemVersion
	DeviceUserInterfaceIdiom             *string `json:"deviceUserInterfaceIdiom,omitempty"`             // As defined in userInterfaceIdiom
	Locale                               *string `json:"locale,omitempty"`                               // The current locale on the device, as defined in localeIdentifier
	LocaleUsesMetricSystem               *bool   `json:"localeUsesMetricSystem,omitempty"`               // As defined in usesMetricSystem
	LocationManagerAuthorizationStatus   *string `json:"locationManagerAuthorizationStatus,omitempty"`   // Used for all locations, as defined in CLAuthorizationStatus
	PedometerIsDistanceAvailable         *bool   `json:"pedometerIsDistanceAvailable,omitempty"`         // As defined in isDistanceAvailable
	PedometerIsFloorCountingAvailable    *bool   `json:"pedometerIsFloorCountingAvailable,omitempty"`    // As defined in isFloorCountingAvailable
	PedometerIsStepCountingAvailable     *bool   `json:"pedometerIsStepCountingAvailable,omitempty"`     // As defined in isStepCountingAvailable
	Version                              *string `json:"version,omitempty"`                              // Version of the OwnTracks app
}

// AndroidStatus contains Android specific status information
type AndroidStatus struct {
	Hib  *int `json:"hib,omitempty"`  // App can hibernate if not used
	Bo   *int `json:"bo,omitempty"`   // App is configured with battery optimizations
	Loc  *int `json:"loc,omitempty"`  // App location permissions
	Ps   *int `json:"ps,omitempty"`   // Phone power save mode
	Wifi *int `json:"wifi,omitempty"` // Wifi is on/off
}
