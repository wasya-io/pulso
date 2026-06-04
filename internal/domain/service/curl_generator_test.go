package service

import (
	"api-client/internal/domain/model"
	"os/exec"
	"strings"
	"testing"
)

// Feature: api-client-core, Property 30: curl コマンドのシェルエスケープ
// 任意の文字列（シングルクォート含む）に対して、シェルエスケープ処理後の文字列を zsh/bash が解釈すると元の文字列に戻る

func TestProperty30_ShellEscapeRoundtrip(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "通常の文字列",
			input: "hello world",
		},
		{
			name:  "シングルクォート1つ",
			input: "it's",
		},
		{
			name:  "シングルクォート複数",
			input: "it's a 'test'",
		},
		{
			name:  "ダブルクォート",
			input: `he said "hello"`,
		},
		{
			name:  "特殊文字混在",
			input: "test $VAR `cmd` $(cmd) &; | < >",
		},
		{
			name:  "改行とタブ",
			input: "line1\nline2\ttab",
		},
		{
			name:  "日本語",
			input: "こんにちは世界",
		},
		{
			name:  "空文字列",
			input: "",
		},
		{
			name:  "連続シングルクォート",
			input: "'''",
		},

		{
			name:  "JSON 文字列",
			input: `{"key":"value","nested":{"foo":"bar"}}`,
		},
		{
			name:  "URL",
			input: "https://example.com/path?foo=bar&baz=qux",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// シェルエスケープを実行
			escaped := shellEscape(tc.input)

			// zsh で echo を使って元の文字列が復元されるか確認
			// echo の引数としてエスケープ済み文字列を渡し、出力を比較する
			cmd := exec.Command("zsh", "-c", "echo "+escaped)
			output, err := cmd.Output()
			if err != nil {
				t.Fatalf("failed to execute zsh: %v", err)
			}

			// echo は末尾に改行を追加するので trim
			result := strings.TrimSuffix(string(output), "\n")

			if result != tc.input {
				t.Errorf("roundtrip failed:\ninput:    %q\nescaped:  %q\nresult:   %q", tc.input, escaped, result)
			}
		})
	}
}

func TestProperty30_ShellEscapeWithBash(t *testing.T) {
	// bash でも同様に動作することを確認
	testCases := []string{
		"hello world",
		"it's a test",
		"special $VAR chars",
		"",
		"'''",
	}

	for _, input := range testCases {
		t.Run(input, func(t *testing.T) {
			escaped := shellEscape(input)
			cmd := exec.Command("bash", "-c", "echo "+escaped)
			output, err := cmd.Output()
			if err != nil {
				t.Fatalf("failed to execute bash: %v", err)
			}

			result := strings.TrimSuffix(string(output), "\n")

			if result != input {
				t.Errorf("bash roundtrip failed:\ninput:    %q\nescaped:  %q\nresult:   %q", input, escaped, result)
			}
		})
	}
}

// Feature: api-client-core, Property 31: curl コマンドの全要素包含
// 任意のリクエスト定義（メソッド、URL、ヘッダー、ボディ、認証設定を含む）から生成される curl コマンドには、
// 定義された全要素に対応するフラグ（-X, -H, -d / --data-binary）が含まれる

func TestProperty31_AllElementsIncluded_GET(t *testing.T) {
	req := &model.Request{
		ID:     "test-1",
		Name:   "GET Request",
		Method: model.MethodGET,
		URL:    "https://api.example.com/users",
		Headers: []model.KeyValue{
			{Key: "Accept", Value: "application/json", Enabled: true},
			{Key: "X-Custom", Value: "test-value", Enabled: true},
		},
		QueryParams: []model.KeyValue{
			{Key: "page", Value: "1", Enabled: true},
			{Key: "limit", Value: "10", Enabled: true},
		},
	}

	ctx := ResolveContext{
		EnvironmentVars: map[string]string{},
	}

	result, err := GenerateCurl(req, ctx)
	if err != nil {
		t.Fatalf("GenerateCurl failed: %v", err)
	}

	// GET メソッドの場合は -X フラグは含まれない
	if strings.Contains(result, "-X GET") {
		t.Error("GET method should not include -X flag")
	}

	// URL とクエリパラメータが含まれる
	if !strings.Contains(result, "https://api.example.com/users?page=1&limit=10") &&
		!strings.Contains(result, "https://api.example.com/users?limit=10&page=1") {
		t.Errorf("URL with query params not found in: %s", result)
	}

	// ヘッダーが含まれる
	if !strings.Contains(result, "-H") {
		t.Error("headers not included")
	}
	if !strings.Contains(result, "Accept: application/json") {
		t.Error("Accept header not found")
	}
	if !strings.Contains(result, "X-Custom: test-value") {
		t.Error("X-Custom header not found")
	}
}

func TestProperty31_AllElementsIncluded_POST_JSON(t *testing.T) {
	req := &model.Request{
		ID:     "test-2",
		Name:   "POST Request",
		Method: model.MethodPOST,
		URL:    "https://api.example.com/users",
		Headers: []model.KeyValue{
			{Key: "Authorization", Value: "Bearer token123", Enabled: true},
		},
		Body: &model.RequestBody{
			ContentType: model.ContentTypeJSON,
			Content:     `{"name":"John","age":30}`,
		},
	}

	ctx := ResolveContext{}

	result, err := GenerateCurl(req, ctx)
	if err != nil {
		t.Fatalf("GenerateCurl failed: %v", err)
	}

	// POST メソッドの -X フラグ
	if !strings.Contains(result, "-X POST") {
		t.Error("-X POST not found")
	}

	// URL
	if !strings.Contains(result, "https://api.example.com/users") {
		t.Error("URL not found")
	}

	// ヘッダー
	if !strings.Contains(result, "-H") {
		t.Error("headers not included")
	}
	if !strings.Contains(result, "Authorization: Bearer token123") {
		t.Error("Authorization header not found")
	}

	// Content-Type ヘッダー（自動追加）
	if !strings.Contains(result, "Content-Type: application/json") {
		t.Error("Content-Type header not found")
	}

	// ボディ（-d フラグ）
	if !strings.Contains(result, "-d") {
		t.Error("-d flag not found")
	}
	if !strings.Contains(result, `{"name":"John","age":30}`) {
		t.Error("request body not found")
	}
}

func TestProperty31_AllElementsIncluded_PUT_Binary(t *testing.T) {
	req := &model.Request{
		ID:     "test-3",
		Name:   "PUT Binary",
		Method: model.MethodPUT,
		URL:    "https://api.example.com/upload",
		Body: &model.RequestBody{
			ContentType: model.ContentTypeBinary,
			Content:     "binary data here",
		},
	}

	ctx := ResolveContext{}

	result, err := GenerateCurl(req, ctx)
	if err != nil {
		t.Fatalf("GenerateCurl failed: %v", err)
	}

	// PUT メソッド
	if !strings.Contains(result, "-X PUT") {
		t.Error("-X PUT not found")
	}

	// バイナリボディ（--data-binary フラグ）
	if !strings.Contains(result, "--data-binary") {
		t.Error("--data-binary flag not found")
	}

	// Content-Type ヘッダー
	if !strings.Contains(result, "Content-Type: application/octet-stream") {
		t.Error("Content-Type header not found")
	}
}

func TestProperty31_AllElementsIncluded_BearerAuth(t *testing.T) {
	req := &model.Request{
		ID:     "test-4",
		Name:   "Bearer Auth",
		Method: model.MethodGET,
		URL:    "https://api.example.com/protected",
		Auth: &model.AuthConfig{
			Type:  model.AuthTypeBearer,
			Token: "my-secret-token",
		},
	}

	ctx := ResolveContext{}

	result, err := GenerateCurl(req, ctx)
	if err != nil {
		t.Fatalf("GenerateCurl failed: %v", err)
	}

	// Authorization ヘッダーが含まれる
	if !strings.Contains(result, "Authorization: Bearer my-secret-token") {
		t.Errorf("Bearer authorization not found in: %s", result)
	}
}

func TestProperty31_AllElementsIncluded_BasicAuth(t *testing.T) {
	req := &model.Request{
		ID:     "test-5",
		Name:   "Basic Auth",
		Method: model.MethodGET,
		URL:    "https://api.example.com/protected",
		Auth: &model.AuthConfig{
			Type:     model.AuthTypeBasic,
			Username: "user",
			Password: "pass",
		},
	}

	ctx := ResolveContext{}

	result, err := GenerateCurl(req, ctx)
	if err != nil {
		t.Fatalf("GenerateCurl failed: %v", err)
	}

	// -u フラグが含まれる
	if !strings.Contains(result, "-u") {
		t.Error("-u flag not found")
	}
	if !strings.Contains(result, "user:pass") {
		t.Errorf("Basic auth credentials not found in: %s", result)
	}
}

func TestProperty31_AllElementsIncluded_ComplexRequest(t *testing.T) {
	// すべての要素を含む複雑なリクエスト
	req := &model.Request{
		ID:     "test-6",
		Name:   "Complex Request",
		Method: model.MethodPOST,
		URL:    "https://api.example.com/complex",
		Headers: []model.KeyValue{
			{Key: "Accept", Value: "application/json", Enabled: true},
			{Key: "X-Request-ID", Value: "req-123", Enabled: true},
			{Key: "Disabled-Header", Value: "should-not-appear", Enabled: false},
		},
		QueryParams: []model.KeyValue{
			{Key: "foo", Value: "bar", Enabled: true},
			{Key: "disabled", Value: "nope", Enabled: false},
		},
		Body: &model.RequestBody{
			ContentType: model.ContentTypeJSON,
			Content:     `{"key":"value"}`,
		},
		Auth: &model.AuthConfig{
			Type:  model.AuthTypeBearer,
			Token: "token-xyz",
		},
	}

	ctx := ResolveContext{}

	result, err := GenerateCurl(req, ctx)
	if err != nil {
		t.Fatalf("GenerateCurl failed: %v", err)
	}

	// メソッド
	if !strings.Contains(result, "-X POST") {
		t.Error("-X POST not found")
	}

	// URL とクエリパラメータ（無効化されたものは含まれない）
	if !strings.Contains(result, "https://api.example.com/complex?foo=bar") {
		t.Error("URL with query params not found")
	}
	if strings.Contains(result, "disabled=nope") {
		t.Error("disabled query param should not be included")
	}

	// 有効なヘッダー
	if !strings.Contains(result, "Accept: application/json") {
		t.Error("Accept header not found")
	}
	if !strings.Contains(result, "X-Request-ID: req-123") {
		t.Error("X-Request-ID header not found")
	}

	// 無効化されたヘッダーは含まれない
	if strings.Contains(result, "Disabled-Header") {
		t.Error("disabled header should not be included")
	}

	// 認証ヘッダー
	if !strings.Contains(result, "Authorization: Bearer token-xyz") {
		t.Error("Authorization header not found")
	}

	// ボディ
	if !strings.Contains(result, "-d") {
		t.Error("-d flag not found")
	}
	if !strings.Contains(result, `{"key":"value"}`) {
		t.Error("request body not found")
	}
}

func TestProperty31_AllElementsIncluded_WithVariables(t *testing.T) {
	// 変数を含むリクエスト
	req := &model.Request{
		ID:     "test-7",
		Name:   "Request with Variables",
		Method: model.MethodPOST,
		URL:    "{{base_url}}/users",
		Headers: []model.KeyValue{
			{Key: "Authorization", Value: "Bearer {{token}}", Enabled: true},
		},
		QueryParams: []model.KeyValue{
			{Key: "env", Value: "{{environment}}", Enabled: true},
		},
		Body: &model.RequestBody{
			ContentType: model.ContentTypeJSON,
			Content:     `{"user":"{{username}}"}`,
		},
	}

	ctx := ResolveContext{
		EnvironmentVars: map[string]string{
			"base_url":    "https://api.example.com",
			"token":       "secret-token",
			"environment": "production",
			"username":    "john_doe",
		},
	}

	result, err := GenerateCurl(req, ctx)
	if err != nil {
		t.Fatalf("GenerateCurl failed: %v", err)
	}

	// 変数が解決されて含まれている
	if !strings.Contains(result, "https://api.example.com/users") {
		t.Error("resolved URL not found")
	}
	if !strings.Contains(result, "Authorization: Bearer secret-token") {
		t.Error("resolved authorization header not found")
	}
	if !strings.Contains(result, "env=production") {
		t.Error("resolved query param not found")
	}
	if !strings.Contains(result, `{"user":"john_doe"}`) {
		t.Error("resolved body not found")
	}
}

func TestGenerateCurl_ErrorCases(t *testing.T) {
	t.Run("empty URL", func(t *testing.T) {
		req := &model.Request{
			ID:     "test-err-1",
			Method: model.MethodGET,
			URL:    "",
		}
		ctx := ResolveContext{}

		_, err := GenerateCurl(req, ctx)
		if err == nil {
			t.Error("expected error for empty URL")
		}
		if appErr, ok := err.(*model.AppError); ok {
			if appErr.Code != model.ErrInvalidURL {
				t.Errorf("expected ErrInvalidURL, got %s", appErr.Code)
			}
		}
	})

	t.Run("unresolved variable in URL", func(t *testing.T) {
		req := &model.Request{
			ID:     "test-err-2",
			Method: model.MethodGET,
			URL:    "{{base_url}}/users",
		}
		ctx := ResolveContext{
			EnvironmentVars: map[string]string{},
		}

		_, err := GenerateCurl(req, ctx)
		if err == nil {
			t.Error("expected error for unresolved variable")
		}
		if appErr, ok := err.(*model.AppError); ok {
			if appErr.Code != model.ErrVariableUndefined {
				t.Errorf("expected ErrVariableUndefined, got %s", appErr.Code)
			}
		}
	})

	t.Run("empty Bearer token", func(t *testing.T) {
		req := &model.Request{
			ID:     "test-err-3",
			Method: model.MethodGET,
			URL:    "https://api.example.com/test",
			Auth: &model.AuthConfig{
				Type:  model.AuthTypeBearer,
				Token: "",
			},
		}
		ctx := ResolveContext{}

		_, err := GenerateCurl(req, ctx)
		if err == nil {
			t.Error("expected error for empty Bearer token")
		}
		if appErr, ok := err.(*model.AppError); ok {
			if appErr.Code != model.ErrEmptyToken {
				t.Errorf("expected ErrEmptyToken, got %s", appErr.Code)
			}
		}
	})

	t.Run("empty Basic Auth credentials", func(t *testing.T) {
		req := &model.Request{
			ID:     "test-err-4",
			Method: model.MethodGET,
			URL:    "https://api.example.com/test",
			Auth: &model.AuthConfig{
				Type:     model.AuthTypeBasic,
				Username: "user",
				Password: "",
			},
		}
		ctx := ResolveContext{}

		_, err := GenerateCurl(req, ctx)
		if err == nil {
			t.Error("expected error for empty password")
		}
		if appErr, ok := err.(*model.AppError); ok {
			if appErr.Code != model.ErrEmptyCredentials {
				t.Errorf("expected ErrEmptyCredentials, got %s", appErr.Code)
			}
		}
	})
}

func TestGenerateCurl_MethodVariations(t *testing.T) {
	methods := []model.HTTPMethod{
		model.MethodGET,
		model.MethodPOST,
		model.MethodPUT,
		model.MethodPATCH,
		model.MethodDELETE,
		model.MethodHEAD,
		model.MethodOPTIONS,
	}

	for _, method := range methods {
		t.Run(string(method), func(t *testing.T) {
			req := &model.Request{
				ID:     "test-method",
				Method: method,
				URL:    "https://api.example.com/test",
			}
			ctx := ResolveContext{}

			result, err := GenerateCurl(req, ctx)
			if err != nil {
				t.Fatalf("GenerateCurl failed: %v", err)
			}

			// GET 以外は -X フラグが含まれる
			if method == model.MethodGET {
				if strings.Contains(result, "-X GET") {
					t.Error("GET should not include -X flag")
				}
			} else {
				if !strings.Contains(result, "-X "+string(method)) {
					t.Errorf("-X %s not found in: %s", method, result)
				}
			}
		})
	}
}

func TestGenerateCurl_ContentTypeVariations(t *testing.T) {
	testCases := []struct {
		name        string
		contentType model.ContentType
		expectFlag  string
	}{
		{
			name:        "JSON",
			contentType: model.ContentTypeJSON,
			expectFlag:  "-d",
		},
		{
			name:        "Form",
			contentType: model.ContentTypeForm,
			expectFlag:  "-d",
		},
		{
			name:        "Plain",
			contentType: model.ContentTypePlain,
			expectFlag:  "-d",
		},
		{
			name:        "Binary",
			contentType: model.ContentTypeBinary,
			expectFlag:  "--data-binary",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := &model.Request{
				ID:     "test-ct",
				Method: model.MethodPOST,
				URL:    "https://api.example.com/test",
				Body: &model.RequestBody{
					ContentType: tc.contentType,
					Content:     "test content",
				},
			}
			ctx := ResolveContext{}

			result, err := GenerateCurl(req, ctx)
			if err != nil {
				t.Fatalf("GenerateCurl failed: %v", err)
			}

			if !strings.Contains(result, tc.expectFlag) {
				t.Errorf("expected %s flag not found in: %s", tc.expectFlag, result)
			}
		})
	}
}
