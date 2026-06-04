package http

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/service"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Feature: api-client-core, Property 12: URL バリデーション
// 任意の文字列に対して、スキームが http または https であり且つホスト名が空でない場合のみ
// 有効な URL として受理され、それ以外は無効として拒否される。
func TestProperty12_URLValidation(t *testing.T) {
	testCases := []struct {
		name      string
		url       string
		wantValid bool
	}{
		// 有効な URL
		{"valid http", "http://example.com", true},
		{"valid https", "https://example.com", true},
		{"valid with port", "http://example.com:8080", true},
		{"valid with path", "https://example.com/api/v1/users", true},
		{"valid with query", "http://example.com?foo=bar", true},
		{"valid with fragment", "https://example.com#section", true},
		{"valid localhost", "http://localhost", true},
		{"valid IP", "http://192.168.1.1", true},
		{"valid complex", "https://user:pass@example.com:443/path?q=1#frag", true},
		
		// 無効な URL - スキームが http/https 以外
		{"invalid ftp scheme", "ftp://example.com", false},
		{"invalid file scheme", "file:///path/to/file", false},
		{"invalid ws scheme", "ws://example.com", false},
		{"invalid no scheme", "example.com", false},
		{"invalid empty scheme", "://example.com", false},
		
		// 無効な URL - ホスト名が空
		{"invalid http no host", "http://", false},
		{"invalid https no host", "https://", false},
		{"invalid http path only", "http:///path", false},
		{"invalid https path only", "https:///path", false},
		
		// 無効な URL - その他
		{"invalid empty", "", false},
		{"invalid whitespace", "   ", false},
		{"invalid malformed", "http://[invalid", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateURL(tc.url)
			
			if tc.wantValid {
				if err != nil {
					t.Errorf("ValidateURL(%q) returned error: %v, want nil", tc.url, err)
				}
			} else {
				if err == nil {
					t.Errorf("ValidateURL(%q) returned nil, want error", tc.url)
				}
				// エラーコードが ErrInvalidURL であることを確認
				if appErr, ok := err.(*model.AppError); ok {
					if appErr.Code != model.ErrInvalidURL {
						t.Errorf("ValidateURL(%q) returned error code %v, want %v", tc.url, appErr.Code, model.ErrInvalidURL)
					}
				}
			}
		})
	}
}

// Property 12 の PBT: ランダムな URL 構造の生成とバリデーション
func TestProperty12_URLValidation_PBT(t *testing.T) {
	const iterations = 100
	
	for i := 0; i < iterations; i++ {
		// ランダムに有効/無効な URL を生成
		url, shouldBeValid := generateRandomURL(t)
		
		err := ValidateURL(url)
		
		if shouldBeValid {
			if err != nil {
				t.Errorf("iteration %d: ValidateURL(%q) returned error: %v, want nil", i, url, err)
			}
		} else {
			if err == nil {
				t.Errorf("iteration %d: ValidateURL(%q) returned nil, want error", i, url)
			}
		}
	}
}

// Feature: api-client-core, Property 13: タイムアウト値バリデーション
// 任意の整数値に対して、1〜300000 の範囲内は有効なタイムアウト値として受理され、
// 範囲外は拒否される。
func TestProperty13_TimeoutValidation(t *testing.T) {
	testCases := []struct {
		name      string
		timeout   int
		wantValid bool
	}{
		// 有効な範囲
		{"valid min", 1, true},
		{"valid small", 100, true},
		{"valid default", 30000, true},
		{"valid large", 60000, true},
		{"valid max", 300000, true},
		
		// 境界値
		{"boundary min-1", 0, false},
		{"boundary min", 1, true},
		{"boundary max", 300000, true},
		{"boundary max+1", 300001, false},
		
		// 無効な範囲
		{"invalid zero", 0, false},
		{"invalid negative small", -1, false},
		{"invalid negative large", -1000, false},
		{"invalid too large", 500000, false},
		{"invalid very large", 1000000, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateTimeout(tc.timeout)
			
			if tc.wantValid {
				if err != nil {
					t.Errorf("ValidateTimeout(%d) returned error: %v, want nil", tc.timeout, err)
				}
			} else {
				if err == nil {
					t.Errorf("ValidateTimeout(%d) returned nil, want error", tc.timeout)
				}
				// エラーコードが ErrLimitExceeded であることを確認
				if appErr, ok := err.(*model.AppError); ok {
					if appErr.Code != model.ErrLimitExceeded {
						t.Errorf("ValidateTimeout(%d) returned error code %v, want %v", tc.timeout, appErr.Code, model.ErrLimitExceeded)
					}
				}
			}
		})
	}
}

// Property 13 の PBT: ランダムな整数値の生成とバリデーション
func TestProperty13_TimeoutValidation_PBT(t *testing.T) {
	const iterations = 100
	
	for i := 0; i < iterations; i++ {
		// ランダムな整数値を生成（-10000 から 500000 の範囲）
		timeout := randomInt(t, -10000, 500000)
		
		err := ValidateTimeout(timeout)
		
		// 1〜300000 の範囲内なら有効、それ以外は無効
		shouldBeValid := timeout >= 1 && timeout <= 300000
		
		if shouldBeValid {
			if err != nil {
				t.Errorf("iteration %d: ValidateTimeout(%d) returned error: %v, want nil", i, timeout, err)
			}
		} else {
			if err == nil {
				t.Errorf("iteration %d: ValidateTimeout(%d) returned nil, want error", i, timeout)
			}
		}
	}
}

// HTTP クライアントの基本的な動作テスト
func TestClient_Do_Success(t *testing.T) {
	// テスト用 HTTP サーバーを起動
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// リクエストヘッダーを確認
		if r.Header.Get("X-Test-Header") != "test-value" {
			t.Errorf("Expected header X-Test-Header=test-value, got %s", r.Header.Get("X-Test-Header"))
		}
		
		// レスポンスを返す
		w.Header().Set("X-Response-Header", "response-value")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message":"success"}`))
	}))
	defer server.Close()

	client := NewClient()
	ctx := context.Background()

	req := &service.HTTPRequest{
		Method:    "GET",
		URL:       server.URL,
		Headers:   map[string]string{"X-Test-Header": "test-value"},
		Body:      nil,
		TimeoutMs: 5000,
	}

	resp, err := client.Do(ctx, req)
	if err != nil {
		t.Fatalf("Do() returned error: %v", err)
	}

	// ステータスコードの確認
	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	// レスポンスヘッダーの確認
	if resp.Headers["X-Response-Header"] != "response-value" {
		t.Errorf("Response header X-Response-Header = %s, want response-value", resp.Headers["X-Response-Header"])
	}

	// レスポンスボディの確認
	expectedBody := `{"message":"success"}`
	if string(resp.Body) != expectedBody {
		t.Errorf("Body = %s, want %s", string(resp.Body), expectedBody)
	}

	// 応答時間が計測されていることを確認
	if resp.DurationMs < 0 {
		t.Errorf("DurationMs = %d, want >= 0", resp.DurationMs)
	}
}

// タイムアウトのテスト
func TestClient_Do_Timeout(t *testing.T) {
	// 遅延するテスト用サーバー
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond) // 200ms 遅延
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient()
	ctx := context.Background()

	req := &service.HTTPRequest{
		Method:    "GET",
		URL:       server.URL,
		TimeoutMs: 50, // 50ms でタイムアウト
	}

	_, err := client.Do(ctx, req)
	if err == nil {
		t.Fatal("Do() returned nil error, want timeout error")
	}

	// タイムアウトエラーであることを確認
	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("error is not *model.AppError: %T", err)
	}
	if appErr.Code != model.ErrTimeout {
		t.Errorf("error code = %v, want %v", appErr.Code, model.ErrTimeout)
	}
}

// 無効な URL のテスト
func TestClient_Do_InvalidURL(t *testing.T) {
	client := NewClient()
	ctx := context.Background()

	testCases := []struct {
		name string
		url  string
	}{
		{"empty", ""},
		{"invalid scheme", "ftp://example.com"},
		{"no host", "http://"},
		{"no scheme", "example.com"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := &service.HTTPRequest{
				Method:    "GET",
				URL:       tc.url,
				TimeoutMs: 5000,
			}

			_, err := client.Do(ctx, req)
			if err == nil {
				t.Fatalf("Do() returned nil error, want invalid URL error")
			}

			// 無効な URL エラーであることを確認
			appErr, ok := err.(*model.AppError)
			if !ok {
				t.Fatalf("error is not *model.AppError: %T", err)
			}
			if appErr.Code != model.ErrInvalidURL {
				t.Errorf("error code = %v, want %v", appErr.Code, model.ErrInvalidURL)
			}
		})
	}
}

// 無効なタイムアウト値のテスト
func TestClient_Do_InvalidTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient()
	ctx := context.Background()

	testCases := []struct {
		name    string
		timeout int
	}{
		{"zero", 0},      // 0 はデフォルト値として扱われるが、バリデーション後は 30000 になる
		{"negative", -1},
		{"too large", 500000},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := &service.HTTPRequest{
				Method:    "GET",
				URL:       server.URL,
				TimeoutMs: tc.timeout,
			}

			_, err := client.Do(ctx, req)
			
			// 0 の場合はデフォルト値 30000 が使用されるため、エラーにならない
			if tc.timeout == 0 {
				if err != nil {
					t.Errorf("Do() with timeout 0 should use default and succeed, got error: %v", err)
				}
				return
			}
			
			if err == nil {
				t.Fatalf("Do() returned nil error, want timeout validation error")
			}

			appErr, ok := err.(*model.AppError)
			if !ok {
				t.Fatalf("error is not *model.AppError: %T", err)
			}
			if appErr.Code != model.ErrLimitExceeded {
				t.Errorf("error code = %v, want %v", appErr.Code, model.ErrLimitExceeded)
			}
		})
	}
}

// POST リクエストのテスト
func TestClient_Do_POST(t *testing.T) {
	receivedBody := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Method = %s, want POST", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		receivedBody = string(body)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client := NewClient()
	ctx := context.Background()

	requestBody := `{"name":"test"}`
	req := &service.HTTPRequest{
		Method:    "POST",
		URL:       server.URL,
		Headers:   map[string]string{"Content-Type": "application/json"},
		Body:      []byte(requestBody),
		TimeoutMs: 5000,
	}

	resp, err := client.Do(ctx, req)
	if err != nil {
		t.Fatalf("Do() returned error: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	if receivedBody != requestBody {
		t.Errorf("Received body = %s, want %s", receivedBody, requestBody)
	}
}

// ヘルパー関数: ランダムな URL を生成する
func generateRandomURL(t *testing.T) (string, bool) {
	t.Helper()
	
	// ランダムに有効/無効を決定
	shouldBeValid := randomBool(t)
	
	if shouldBeValid {
		// 有効な URL を生成
		schemes := []string{"http", "https"}
		scheme := schemes[randomInt(t, 0, len(schemes)-1)]
		
		hosts := []string{"example.com", "localhost", "192.168.1.1", "api.example.com"}
		host := hosts[randomInt(t, 0, len(hosts)-1)]
		
		// 時々ポート、パス、クエリを追加
		url := fmt.Sprintf("%s://%s", scheme, host)
		
		if randomBool(t) {
			port := randomInt(t, 80, 9000)
			url = fmt.Sprintf("%s:%d", url, port)
		}
		
		if randomBool(t) {
			url = fmt.Sprintf("%s/api/v1/test", url)
		}
		
		if randomBool(t) {
			url = fmt.Sprintf("%s?key=value", url)
		}
		
		return url, true
	} else {
		// 無効な URL を生成
		invalidTypes := []int{0, 1, 2, 3}
		invalidType := invalidTypes[randomInt(t, 0, len(invalidTypes)-1)]
		
		switch invalidType {
		case 0: // 無効なスキーム
			schemes := []string{"ftp", "file", "ws", ""}
			scheme := schemes[randomInt(t, 0, len(schemes)-1)]
			if scheme == "" {
				return "example.com", false
			}
			return fmt.Sprintf("%s://example.com", scheme), false
		case 1: // ホストが空
			schemes := []string{"http", "https"}
			scheme := schemes[randomInt(t, 0, len(schemes)-1)]
			return fmt.Sprintf("%s://", scheme), false
		case 2: // 空文字列
			return "", false
		default: // 不正な形式
			return "http://[invalid", false
		}
	}
}

// ヘルパー関数: ランダムな整数を生成する
func randomInt(t *testing.T, min, max int) int {
	t.Helper()
	if min > max {
		min, max = max, min
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	if err != nil {
		t.Fatalf("failed to generate random int: %v", err)
	}
	return int(n.Int64()) + min
}

// ヘルパー関数: ランダムな真偽値を生成する
func randomBool(t *testing.T) bool {
	t.Helper()
	return randomInt(t, 0, 1) == 1
}
