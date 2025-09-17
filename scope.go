package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

// 生成state
func GenerateState(loginSource, redirectURL string) string {
	payload := &StatePayload{
		LoginSource: loginSource,
		RedirectURL: redirectURL,
		Ts:          time.Now().UnixMilli(),
	}
	data, _ := json.Marshal(payload)
	return base64.RawURLEncoding.EncodeToString(data)
}

// 验证state
func validateState(state, expectedSource string) (*StatePayload, error) {
	data, err := base64.RawURLEncoding.DecodeString(state)
	// 解码
	if err != nil {
		return nil, errors.New("state decode failed")
	}

	var payload StatePayload
	// 解码
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, errors.New("state JSON Unmarshal failed")
	}

	// 源校验
	if expectedSource != "" && payload.LoginSource != expectedSource {
		return nil, errors.New("state is not from expected source")
	}

	// 过期校验 (5分钟)
	if time.Since(time.UnixMilli(payload.Ts)) > 5*time.Minute {
		return nil, errors.New("state is expired")
	}

	return &payload, nil
}
