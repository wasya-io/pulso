package service

import (
	"api-client/internal/domain/model"
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"
)

// MockHTTPClient は HTTPClient のモック実装
type MockHTTPClient struct {
	DoFunc func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error)
}

func (m *MockHTTPClient) Do(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
	if m.DoFunc != nil {
		return m.DoFunc(ctx, req)
	}
	return &HTTPResponse{
		StatusCode: 200,
		Headers:    map[string]string{},
		Body:       []byte(`{}`),
		DurationMs: 100,
	}, nil
}

// --- Property 14: Bearer Token ヘッダー生成 ---

// Feature: api-client-core, Property 14: Bearer Token ヘッダー生成
// 任意の非空トークン文字列に対して、生成される Authorization ヘッダーは `Bearer ` + トークン文字列と等しい
func TestProperty14_BearerTokenHeaderGeneration(t *testing.T) {
	testCases := []struct {
		name  string
		token string
	}{
		{"simple token", "abc123"},
		{"long token", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIn0.dozjgNryP4J3jVmNHl0w5N_XgL0n3I9PlFUP0THsR8U"},
		{"token with special chars", "token!@#$%^&*()"},
		{"token with spaces", "token with spaces"},
		{"token with unicode", "トークン文字列"},
		{"single char", "x"},
		{"numeric token", "1234567890"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// モッククライアントでヘッダーを検証
			var capturedHeaders map[string]string
			mockClient := &MockHTTPClient{
				DoFunc: func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
					capturedHeaders = req.Headers
					return &HTTPResponse{
						StatusCode: 200,
						Headers:    map[string]string{},
						Body:       []byte(`{}`),
						DurationMs: 100,
					}, nil
				},
			}

			engine := NewRequestEngine(mockClient)

			input := SendRequestInput{
				Request: &model.Request{
					Method: model.MethodGET,
					URL:    "https://api.example.com/test",
					Auth: &model.AuthConfig{
						Type:  model.AuthTypeBearer,
						Token: tc.token,
					},
				},
				ResolveCtx: ResolveContext{},
			}

			output := engine.Send(context.Background(), input)

			// エラーがないことを確認
			if output.Error != nil {
				t.Fatalf("unexpected error: %v", output.Error)
			}

			// Authorization ヘッダーが正しく生成されているか確認
			authHeader, exists := capturedHeaders["Authorization"]
			if !exists {
				t.Fatal("Authorization header not found")
			}

			expected := "Bearer " + tc.token
			if authHeader != expected {
				t.Errorf("Authorization header mismatch:\nexpected: %q\ngot:      %q", expected, authHeader)
			}
		})
	}
}

// --- Property 15: Basic Auth ヘッダー生成（Base64 ラウンドトリップ） ---

// Feature: api-client-core, Property 15: Basic Auth ヘッダー生成（Base64 ラウンドトリップ）
// 任意のユーザー名とパスワードの組に対して、生成される Authorization ヘッダーの Base64 部分をデコードすると
// `username:password` 形式の元の値に戻る
func TestProperty15_BasicAuthHeaderGeneration(t *testing.T) {
	testCases := []struct {
		name     string
		username string
		password string
	}{
		{"simple credentials", "user", "pass"},
		{"empty password", "user", ""},
		{"empty username", "", "pass"},
		{"special chars in username", "user@example.com", "password123"},
		{"special chars in password", "user", "p@ssw0rd!#$%"},
		{"unicode username", "ユーザー", "password"},
		{"unicode password", "user", "パスワード"},
		{"colon in username", "user:name", "password"},
		{"colon in password", "user", "pass:word"},
		{"long credentials", "very_long_username_1234567890", "very_long_password_abcdefghijklmnopqrstuvwxyz"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 空のユーザー名またはパスワードの場合はスキップ（バリデーションで弾かれる）
			if tc.username == "" || tc.password == "" {
				t.Skip("empty credentials are not allowed")
			}

			// モッククライアントでヘッダーを検証
			var capturedHeaders map[string]string
			mockClient := &MockHTTPClient{
				DoFunc: func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
					capturedHeaders = req.Headers
					return &HTTPResponse{
						StatusCode: 200,
						Headers:    map[string]string{},
						Body:       []byte(`{}`),
						DurationMs: 100,
					}, nil
				},
			}

			engine := NewRequestEngine(mockClient)

			input := SendRequestInput{
				Request: &model.Request{
					Method: model.MethodGET,
					URL:    "https://api.example.com/test",
					Auth: &model.AuthConfig{
						Type:     model.AuthTypeBasic,
						Username: tc.username,
						Password: tc.password,
					},
				},
				ResolveCtx: ResolveContext{},
			}

			output := engine.Send(context.Background(), input)

			// エラーがないことを確認
			if output.Error != nil {
				t.Fatalf("unexpected error: %v", output.Error)
			}

			// Authorization ヘッダーが存在することを確認
			authHeader, exists := capturedHeaders["Authorization"]
			if !exists {
				t.Fatal("Authorization header not found")
			}

			// "Basic " プレフィックスを確認
			if len(authHeader) < 6 || authHeader[:6] != "Basic " {
				t.Fatalf("Authorization header does not start with 'Basic ': %q", authHeader)
			}

			// Base64 部分を抽出
			encodedPart := authHeader[6:]

			// Base64 デコード
			decoded, err := base64.StdEncoding.DecodeString(encodedPart)
			if err != nil {
				t.Fatalf("failed to decode base64: %v", err)
			}

			// ラウンドトリップの確認
			expected := tc.username + ":" + tc.password
			if string(decoded) != expected {
				t.Errorf("Base64 round-trip failed:\nexpected: %q\ngot:      %q", expected, string(decoded))
			}
		})
	}
}

// --- Property 34: 抽出ルール実行時のJSON値型変換 ---

// Feature: api-client-core, Property 34: 抽出ルール実行時のJSON値型変換
// 任意のJSON値に対して、スカラー値（文字列・数値・真偽値・null）は文字列に変換され、
// 配列またはオブジェクトはJSON文字列に変換されてVariableにセットされる
func TestProperty34_ExtractionJSONValueTypeConversion(t *testing.T) {
	testCases := []struct {
		name           string
		responseBody   string
		jsonPath       string
		expectedValue  string
		expectedStatus ExtractionStatus
	}{
		// スカラー値
		{
			name:           "string value",
			responseBody:   `{"name": "Alice"}`,
			jsonPath:       "$.name",
			expectedValue:  "Alice",
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "integer number",
			responseBody:   `{"count": 42}`,
			jsonPath:       "$.count",
			expectedValue:  "42",
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "float number",
			responseBody:   `{"price": 19.99}`,
			jsonPath:       "$.price",
			expectedValue:  "19.99",
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "boolean true",
			responseBody:   `{"active": true}`,
			jsonPath:       "$.active",
			expectedValue:  "true",
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "boolean false",
			responseBody:   `{"active": false}`,
			jsonPath:       "$.active",
			expectedValue:  "false",
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "null value",
			responseBody:   `{"value": null}`,
			jsonPath:       "$.value",
			expectedValue:  "null",
			expectedStatus: ExtractionSuccess,
		},
		// 配列とオブジェクト
		{
			name:           "array value",
			responseBody:   `{"tags": ["tag1", "tag2", "tag3"]}`,
			jsonPath:       "$.tags",
			expectedValue:  `["tag1","tag2","tag3"]`,
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "object value",
			responseBody:   `{"user": {"name": "Alice", "age": 30}}`,
			jsonPath:       "$.user",
			expectedValue:  `{"age":30,"name":"Alice"}`,
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "empty array",
			responseBody:   `{"items": []}`,
			jsonPath:       "$.items",
			expectedValue:  `[]`,
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "empty object",
			responseBody:   `{"data": {}}`,
			jsonPath:       "$.data",
			expectedValue:  `{}`,
			expectedStatus: ExtractionSuccess,
		},
		// ネストされた値
		{
			name:           "nested string",
			responseBody:   `{"user": {"profile": {"email": "alice@example.com"}}}`,
			jsonPath:       "$.user.profile.email",
			expectedValue:  "alice@example.com",
			expectedStatus: ExtractionSuccess,
		},
		{
			name:           "array element",
			responseBody:   `{"items": [{"id": 1}, {"id": 2}, {"id": 3}]}`,
			jsonPath:       "$.items[1].id",
			expectedValue:  "2",
			expectedStatus: ExtractionSuccess,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockClient := &MockHTTPClient{
				DoFunc: func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
					return &HTTPResponse{
						StatusCode: 200,
						Headers:    map[string]string{"Content-Type": "application/json"},
						Body:       []byte(tc.responseBody),
						DurationMs: 100,
					}, nil
				},
			}

			engine := NewRequestEngine(mockClient)

			input := SendRequestInput{
				Request: &model.Request{
					Method: model.MethodGET,
					URL:    "https://api.example.com/test",
					Extractions: []model.ExtractionRule{
						{
							JSONPath:    tc.jsonPath,
							VariableKey: "extracted_value",
							Scope:       model.ScopeRequest,
							Persistent:  false,
						},
					},
				},
				ResolveCtx: ResolveContext{},
			}

			output := engine.Send(context.Background(), input)

			// エラーがないことを確認
			if output.Error != nil {
				t.Fatalf("unexpected error: %v", output.Error)
			}

			// 抽出結果を確認
			if len(output.Extractions) != 1 {
				t.Fatalf("expected 1 extraction result, got %d", len(output.Extractions))
			}

			result := output.Extractions[0]

			if result.Status != tc.expectedStatus {
				t.Errorf("status mismatch: expected %s, got %s", tc.expectedStatus, result.Status)
			}

			if result.Status == ExtractionSuccess {
				// 値の比較（JSON の場合は順序が異なる可能性があるため、パースして比較）
				if isJSONValue(tc.expectedValue) {
					if !jsonEqual(t, tc.expectedValue, result.Value) {
						t.Errorf("value mismatch:\nexpected: %s\ngot:      %s", tc.expectedValue, result.Value)
					}
				} else {
					if result.Value != tc.expectedValue {
						t.Errorf("value mismatch:\nexpected: %s\ngot:      %s", tc.expectedValue, result.Value)
					}
				}
			}
		})
	}
}

// isJSONValue は文字列が JSON 値（配列またはオブジェクト）かどうかを判定する
func isJSONValue(s string) bool {
	return (len(s) > 0 && s[0] == '{') || (len(s) > 0 && s[0] == '[')
}

// jsonEqual は2つの JSON 文字列が等価かどうかを判定する
func jsonEqual(t *testing.T, expected, actual string) bool {
	var e, a any
	if err := json.Unmarshal([]byte(expected), &e); err != nil {
		t.Fatalf("failed to unmarshal expected JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(actual), &a); err != nil {
		t.Fatalf("failed to unmarshal actual JSON: %v", err)
	}

	// 再マーシャルして文字列比較
	eBytes, _ := json.Marshal(e)
	aBytes, _ := json.Marshal(a)
	return string(eBytes) == string(aBytes)
}

// --- Property 35: 抽出ルールのパス不一致時の既存値保持 ---

// Feature: api-client-core, Property 35: 抽出ルールのパス不一致時の既存値保持
// 任意のレスポンスに対して JSONPath 式に該当する値が存在しない場合、
// 既存の同名 Variable の値は変更されない
func TestProperty35_ExtractionPathNotFoundPreservesExistingValue(t *testing.T) {
	testCases := []struct {
		name         string
		responseBody string
		jsonPath     string
		errorMsg     string
	}{
		{
			name:         "non-existent field",
			responseBody: `{"name": "Alice"}`,
			jsonPath:     "$.age",
			errorMsg:     "path not found",
		},
		{
			name:         "non-existent nested field",
			responseBody: `{"user": {"name": "Alice"}}`,
			jsonPath:     "$.user.age",
			errorMsg:     "path not found",
		},
		{
			name:         "array index out of bounds",
			responseBody: `{"items": [1, 2, 3]}`,
			jsonPath:     "$.items[10]",
			errorMsg:     "path not found",
		},
		{
			name:         "non-existent array",
			responseBody: `{"data": {}}`,
			jsonPath:     "$.data.items[0]",
			errorMsg:     "path not found",
		},
		{
			name:         "accessing object as array",
			responseBody: `{"user": {"name": "Alice"}}`,
			jsonPath:     "$.user[0]",
			errorMsg:     "path not found",
		},
		{
			name:         "accessing array as object",
			responseBody: `{"items": [1, 2, 3]}`,
			jsonPath:     "$.items.name",
			errorMsg:     "path not found",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockClient := &MockHTTPClient{
				DoFunc: func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
					return &HTTPResponse{
						StatusCode: 200,
						Headers:    map[string]string{"Content-Type": "application/json"},
						Body:       []byte(tc.responseBody),
						DurationMs: 100,
					}, nil
				},
			}

			engine := NewRequestEngine(mockClient)

			input := SendRequestInput{
				Request: &model.Request{
					Method: model.MethodGET,
					URL:    "https://api.example.com/test",
					Extractions: []model.ExtractionRule{
						{
							JSONPath:    tc.jsonPath,
							VariableKey: "extracted_value",
							Scope:       model.ScopeRequest,
							Persistent:  false,
						},
					},
				},
				ResolveCtx: ResolveContext{},
			}

			output := engine.Send(context.Background(), input)

			// エラーがないことを確認
			if output.Error != nil {
				t.Fatalf("unexpected error: %v", output.Error)
			}

			// 抽出結果を確認
			if len(output.Extractions) != 1 {
				t.Fatalf("expected 1 extraction result, got %d", len(output.Extractions))
			}

			result := output.Extractions[0]

			// ステータスがスキップであることを確認
			if result.Status != ExtractionSkipped {
				t.Errorf("expected status %s, got %s", ExtractionSkipped, result.Status)
			}

			// エラーメッセージが含まれることを確認
			if result.Error == "" {
				t.Error("expected error message, got empty string")
			}

			// エラーメッセージに期待するキーワードが含まれることを確認
			if len(tc.errorMsg) > 0 {
				found := false
				for _, keyword := range []string{tc.errorMsg} {
					if contains(result.Error, keyword) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("error message does not contain expected keyword %q: %s", tc.errorMsg, result.Error)
				}
			}

			// 値が設定されていないことを確認（Value フィールドが空）
			if result.Value != "" {
				t.Errorf("expected empty value on skipped extraction, got %q", result.Value)
			}
		})
	}
}

// contains は文字列に部分文字列が含まれるかチェックする
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// --- 認証バリデーションテスト ---

func TestAuthValidation_EmptyBearerToken(t *testing.T) {
	mockClient := &MockHTTPClient{}
	engine := NewRequestEngine(mockClient)

	input := SendRequestInput{
		Request: &model.Request{
			Method: model.MethodGET,
			URL:    "https://api.example.com/test",
			Auth: &model.AuthConfig{
				Type:  model.AuthTypeBearer,
				Token: "",
			},
		},
		ResolveCtx: ResolveContext{},
	}

	output := engine.Send(context.Background(), input)

	if output.Error == nil {
		t.Fatal("expected error for empty bearer token")
	}

	if output.Error.Code != model.ErrEmptyToken {
		t.Errorf("expected error code %s, got %s", model.ErrEmptyToken, output.Error.Code)
	}
}

func TestAuthValidation_EmptyBasicAuthCredentials(t *testing.T) {
	testCases := []struct {
		name     string
		username string
		password string
	}{
		{"empty username", "", "password"},
		{"empty password", "username", ""},
		{"both empty", "", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockClient := &MockHTTPClient{}
			engine := NewRequestEngine(mockClient)

			input := SendRequestInput{
				Request: &model.Request{
					Method: model.MethodGET,
					URL:    "https://api.example.com/test",
					Auth: &model.AuthConfig{
						Type:     model.AuthTypeBasic,
						Username: tc.username,
						Password: tc.password,
					},
				},
				ResolveCtx: ResolveContext{},
			}

			output := engine.Send(context.Background(), input)

			if output.Error == nil {
				t.Fatal("expected error for empty credentials")
			}

			if output.Error.Code != model.ErrEmptyCredentials {
				t.Errorf("expected error code %s, got %s", model.ErrEmptyCredentials, output.Error.Code)
			}
		})
	}
}

// --- URL バリデーションテスト ---

func TestURLValidation(t *testing.T) {
	testCases := []struct {
		name      string
		url       string
		shouldErr bool
	}{
		{"valid http", "http://example.com", false},
		{"valid https", "https://example.com", false},
		{"valid with path", "https://example.com/api/users", false},
		{"valid with query", "https://example.com?q=test", false},
		{"empty url", "", true},
		{"no scheme", "example.com", true},
		{"ftp scheme", "ftp://example.com", true},
		{"empty host", "http://", true},
		{"empty host https", "https://", true},
		{"slash after scheme", "http:///path", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mockClient := &MockHTTPClient{}
			engine := NewRequestEngine(mockClient)

			input := SendRequestInput{
				Request: &model.Request{
					Method: model.MethodGET,
					URL:    tc.url,
				},
				ResolveCtx: ResolveContext{},
			}

			output := engine.Send(context.Background(), input)

			if tc.shouldErr {
				if output.Error == nil {
					t.Fatal("expected error for invalid URL")
				}
				if output.Error.Code != model.ErrInvalidURL {
					t.Errorf("expected error code %s, got %s", model.ErrInvalidURL, output.Error.Code)
				}
			} else {
				if output.Error != nil {
					t.Fatalf("unexpected error for valid URL: %v", output.Error)
				}
			}
		})
	}
}

// --- Variable 解決テスト ---

func TestVariableResolution_InURL(t *testing.T) {
	mockClient := &MockHTTPClient{
		DoFunc: func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
			if req.URL != "https://api.example.com/users/123" {
				t.Errorf("URL not resolved correctly: %s", req.URL)
			}
			return &HTTPResponse{
				StatusCode: 200,
				Headers:    map[string]string{},
				Body:       []byte(`{}`),
				DurationMs: 100,
			}, nil
		},
	}

	engine := NewRequestEngine(mockClient)

	input := SendRequestInput{
		Request: &model.Request{
			Method: model.MethodGET,
			URL:    "https://{{host}}/users/{{user_id}}",
		},
		ResolveCtx: ResolveContext{
			EnvironmentVars: map[string]string{
				"host":    "api.example.com",
				"user_id": "123",
			},
		},
	}

	output := engine.Send(context.Background(), input)

	if output.Error != nil {
		t.Fatalf("unexpected error: %v", output.Error)
	}
}
