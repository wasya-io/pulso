package http

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/service"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client は net/http ベースの HTTPClient 実装
type Client struct {
	// 各タイムアウト値でキャッシュされた http.Client を保持するマップ
	clients map[int]*http.Client
}

// NewClient は新しい HTTP クライアントを生成する
func NewClient() *Client {
	return &Client{
		clients: make(map[int]*http.Client),
	}
}

// Do は HTTP リクエストを送信しレスポンスを返す
func (c *Client) Do(ctx context.Context, req *service.HTTPRequest) (*service.HTTPResponse, error) {
	// URL バリデーション
	if err := validateURL(req.URL); err != nil {
		return nil, err
	}

	// タイムアウト値のバリデーション
	timeoutMs := req.TimeoutMs
	if timeoutMs == 0 {
		timeoutMs = 30000 // デフォルト 30000ms
	}
	if err := validateTimeout(timeoutMs); err != nil {
		return nil, err
	}

	// HTTP クライアントの取得（タイムアウト値ごとにキャッシュ）
	httpClient := c.getOrCreateClient(timeoutMs)

	// HTTP リクエストの構築
	httpReq, err := http.NewRequestWithContext(ctx, req.Method, req.URL, nil)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrInvalidURL,
			"failed to create HTTP request",
			map[string]any{"url": req.URL, "error": err.Error()},
		)
	}

	// ボディの設定
	if len(req.Body) > 0 {
		httpReq.Body = io.NopCloser(strings.NewReader(string(req.Body)))
		httpReq.ContentLength = int64(len(req.Body))
	}

	// ヘッダーの設定
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	// リクエスト送信と応答時間計測
	startTime := time.Now()
	httpResp, err := httpClient.Do(httpReq)
	durationMs := time.Since(startTime).Milliseconds()

	// ネットワークエラーの分類
	if err != nil {
		return nil, classifyNetworkError(err)
	}
	defer httpResp.Body.Close()

	// レスポンスボディの読み取り
	bodyBytes, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrTimeout,
			"failed to read response body",
			map[string]any{"error": err.Error()},
		)
	}

	// レスポンスヘッダーの構築
	headers := make(map[string]string)
	for key, values := range httpResp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	return &service.HTTPResponse{
		StatusCode: httpResp.StatusCode,
		Headers:    headers,
		Body:       bodyBytes,
		BodyString: string(bodyBytes), // Wails バインディング用に文字列も提供
		DurationMs: durationMs,
	}, nil
}

// getOrCreateClient は指定されたタイムアウト値の http.Client を取得または生成する
func (c *Client) getOrCreateClient(timeoutMs int) *http.Client {
	if client, ok := c.clients[timeoutMs]; ok {
		return client
	}

	timeout := time.Duration(timeoutMs) * time.Millisecond
	client := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   timeout,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   timeout,
			ResponseHeaderTimeout: timeout,
			ExpectContinueTimeout: 1 * time.Second,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			IdleConnTimeout:       90 * time.Second,
		},
	}

	c.clients[timeoutMs] = client
	return client
}

// validateURL は URL が有効かどうかを検証する
// スキームが http または https であり、ホスト名が空でないことを確認する
func validateURL(rawURL string) error {
	if rawURL == "" {
		return model.NewAppError(
			model.ErrInvalidURL,
			"URL is empty",
			nil,
		)
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return model.NewAppError(
			model.ErrInvalidURL,
			"invalid URL format",
			map[string]any{"url": rawURL, "error": err.Error()},
		)
	}

	// スキームのチェック（http または https のみ）
	scheme := strings.ToLower(parsedURL.Scheme)
	if scheme != "http" && scheme != "https" {
		return model.NewAppError(
			model.ErrInvalidURL,
			"URL scheme must be http or https",
			map[string]any{"url": rawURL, "scheme": parsedURL.Scheme},
		)
	}

	// ホスト名のチェック（空でないこと）
	if parsedURL.Host == "" {
		return model.NewAppError(
			model.ErrInvalidURL,
			"URL host is empty",
			map[string]any{"url": rawURL},
		)
	}

	return nil
}

// validateTimeout はタイムアウト値が有効範囲内かどうかを検証する
// 有効範囲: 1〜300000 ミリ秒
func validateTimeout(timeoutMs int) error {
	if timeoutMs < 1 || timeoutMs > 300000 {
		return model.NewAppError(
			model.ErrLimitExceeded,
			"timeout value must be between 1 and 300000 milliseconds",
			map[string]any{"timeout": timeoutMs},
		)
	}
	return nil
}

// classifyNetworkError はネットワークエラーを分類する
func classifyNetworkError(err error) *model.AppError {
	// タイムアウトエラーのチェック
	if errors.Is(err, context.DeadlineExceeded) || isTimeoutError(err) {
		return model.NewAppError(
			model.ErrTimeout,
			"request timeout",
			map[string]any{"error": err.Error()},
		)
	}

	// URL エラーのチェック
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		// DNS 解決エラー
		var dnsErr *net.DNSError
		if errors.As(urlErr.Err, &dnsErr) {
			return model.NewAppError(
				model.ErrDNSResolution,
				"DNS resolution failed",
				map[string]any{"error": err.Error(), "host": dnsErr.Name},
			)
		}

		// 接続拒否エラー
		var opErr *net.OpError
		if errors.As(urlErr.Err, &opErr) {
			if opErr.Op == "dial" {
				// ECONNREFUSED チェック
				if strings.Contains(opErr.Err.Error(), "connection refused") {
					return model.NewAppError(
						model.ErrConnectionRefused,
						"connection refused",
						map[string]any{"error": err.Error()},
					)
				}
			}
		}

		// タイムアウトエラー（net.Error 経由）
		if isTimeoutError(urlErr.Err) {
			return model.NewAppError(
				model.ErrTimeout,
				"request timeout",
				map[string]any{"error": err.Error()},
			)
		}
	}

	// TLS ハンドシェイクエラー
	if strings.Contains(err.Error(), "tls") || strings.Contains(err.Error(), "TLS") {
		// より具体的な TLS エラーチェック
		if strings.Contains(err.Error(), "handshake") || 
		   strings.Contains(err.Error(), "certificate") ||
		   strings.Contains(err.Error(), "x509") {
			return model.NewAppError(
				model.ErrTLSHandshake,
				"TLS handshake failed",
				map[string]any{"error": err.Error()},
			)
		}
	}

	// その他のネットワークエラー（タイムアウトとして分類）
	return model.NewAppError(
		model.ErrTimeout,
		"network error",
		map[string]any{"error": err.Error()},
	)
}

// isTimeoutError はエラーがタイムアウトかどうかを判定する
func isTimeoutError(err error) bool {
	// net.Error インターフェースを実装している場合
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}

	// 文字列マッチングによるフォールバック
	errStr := err.Error()
	return strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "deadline exceeded") ||
		strings.Contains(errStr, "context deadline exceeded")
}

// ValidateURL は URL が有効かどうかを検証する（公開関数）
func ValidateURL(rawURL string) error {
	return validateURL(rawURL)
}

// ValidateTimeout はタイムアウト値が有効範囲内かどうかを検証する（公開関数）
func ValidateTimeout(timeoutMs int) error {
	return validateTimeout(timeoutMs)
}
