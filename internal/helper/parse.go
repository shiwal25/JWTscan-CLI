package helper

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

func ParseJWT(token string) (map[string]any, map[string]any, []string, error) {
	parts := strings.Split(token, ".")

	if len(parts) != 3 {
		return nil, nil, nil, errors.New("invalid JWT format")
	}

	headerPart := parts[0]
	payloadPart := parts[1]
	// signature := parts[2]

	decodedHeader, err := base64.RawURLEncoding.DecodeString(headerPart)
	if err != nil {
		return nil, nil, nil, err
	}

	decodedPayload, err := base64.RawURLEncoding.DecodeString(payloadPart)
	if err != nil {
		return nil, nil, nil, err
	}

	var header map[string]any
	var payload map[string]any

	if err := json.Unmarshal(decodedHeader, &header); err != nil {
		return nil, nil, nil, err
	}

	if err := json.Unmarshal(decodedPayload, &payload); err != nil {
		return nil, nil, nil, err
	}

	return header, payload, parts, nil
}

// func GetHeader(token string) (map[string]any, error) {
// 	parts := strings.Split(token, ".")

// 	if len(parts) != 3 {
// 		return nil, errors.New("invalid JWT format")
// 	}

// 	headerPart := parts[0]
// 	decodedHeader, err := base64.RawURLEncoding.DecodeString(headerPart)
// 	if err != nil {
// 		return nil, err
// 	}
// 	var header map[string]any

// 	if err := json.Unmarshal(decodedHeader, &header); err != nil {
// 		return nil, err
// 	}

// 	return header, nil

// }
