package service

import (
	"context"
)

// HTTPClient は HTTP リクエスト送信のためのポートインターフェース
// インフラストラクチャ層で実装される
type HTTPClient interface {
	// Do は HTTP リクエストを送信しレスポンスを返す
	Do(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error)
}

// HTTPRequest は送信する HTTP リクエストを表す
type HTTPRequest struct {
	Method     string
	URL        string
	Headers    map[string]string
	Body       []byte
	TimeoutMs  int
}

// HTTPResponse は受信した HTTP レスポンスを表す
type HTTPResponse struct {
	StatusCode int               `json:"statusCode"`
	Headers    map[string]string `json:"headers"`
	Body       []byte            `json:"body"`
	BodyString string            `json:"bodyString"`
	DurationMs int64             `json:"durationMs"`
}
