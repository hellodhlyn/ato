package owntracks

import (
	"encoding/json"
	"fmt"
)

// BaseMessage contains the common fields for all message types
type BaseMessage struct {
	Type string `json:"_type"`
}

// ParsePayload parses a JSON payload into the appropriate message type based on _type field
func ParsePayload(message []byte) (any, error) {
	var base BaseMessage
	if err := json.Unmarshal(message, &base); err != nil {
		return nil, fmt.Errorf("failed to parse base message: %w", err)
	}

	switch base.Type {
	case "location":
		var msg PayloadLocation
		if err := json.Unmarshal(message, &msg); err != nil {
			return nil, fmt.Errorf("failed to parse location message: %w", err)
		}
		return &msg, nil
	case "status":
		var msg PayloadStatus
		if err := json.Unmarshal(message, &msg); err != nil {
			return nil, fmt.Errorf("failed to parse status message: %w", err)
		}
		return &msg, nil
	default:
		return nil, fmt.Errorf("unknown message type: %s", base.Type)
	}
}
