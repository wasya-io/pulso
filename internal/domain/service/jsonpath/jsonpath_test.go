package jsonpath

import (
	"encoding/json"
	"reflect"
	"testing"

	"api-client/internal/domain/model"
)

// テストヘルパー: JSON 文字列をパースして any に変換
func parseJSON(t *testing.T, jsonStr string) any {
	t.Helper()
	var data any
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}
	return data
}

// テストヘルパー: エラーコードを確認
func assertErrorCode(t *testing.T, err error, expectedCode model.ErrorCode) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with code %s, got nil", expectedCode)
	}
	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("expected *model.AppError, got %T", err)
	}
	if appErr.Code != expectedCode {
		t.Errorf("expected error code %s, got %s", expectedCode, appErr.Code)
	}
}

// TestParse_RootOnly はルートのみのパスをテスト
func TestParse_RootOnly(t *testing.T) {
	jp := New()
	segments, err := jp.Parse("$")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(segments) != 1 {
		t.Fatalf("expected 1 segment, got %d", len(segments))
	}

	if segments[0].Type != SegmentTypeRoot {
		t.Errorf("expected root segment, got %s", segments[0].Type)
	}
}

// TestParse_DotNotation はドット記法のパースをテスト
func TestParse_DotNotation(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected []PathSegment
	}{
		{
			name: "single field",
			path: "$.user",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user"},
			},
		},
		{
			name: "nested fields",
			path: "$.user.name",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user"},
				{Type: SegmentTypeField, Value: "name"},
			},
		},
		{
			name: "deep nesting",
			path: "$.a.b.c.d",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "a"},
				{Type: SegmentTypeField, Value: "b"},
				{Type: SegmentTypeField, Value: "c"},
				{Type: SegmentTypeField, Value: "d"},
			},
		},
		{
			name: "field with underscore",
			path: "$.user_name",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user_name"},
			},
		},
		{
			name: "field with hyphen",
			path: "$.user-name",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user-name"},
			},
		},
	}

	jp := New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segments, err := jp.Parse(tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(segments) != len(tt.expected) {
				t.Fatalf("expected %d segments, got %d", len(tt.expected), len(segments))
			}

			for i, seg := range segments {
				if seg.Type != tt.expected[i].Type {
					t.Errorf("segment %d: expected type %s, got %s", i, tt.expected[i].Type, seg.Type)
				}
				if seg.Value != tt.expected[i].Value {
					t.Errorf("segment %d: expected value %s, got %s", i, tt.expected[i].Value, seg.Value)
				}
			}
		})
	}
}

// TestParse_BracketNotation はブラケット記法のパースをテスト
func TestParse_BracketNotation(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected []PathSegment
	}{
		{
			name: "single quote field",
			path: "$['user']",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user"},
			},
		},
		{
			name: "double quote field",
			path: `$["user"]`,
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user"},
			},
		},
		{
			name: "field with space",
			path: "$['user name']",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user name"},
			},
		},
		{
			name: "field with special chars",
			path: "$['user-name@domain']",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "user-name@domain"},
			},
		},
		{
			name: "array index",
			path: "$[0]",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeIndex, Value: "0"},
			},
		},
		{
			name: "multiple array indices",
			path: "$[0][1][2]",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeIndex, Value: "0"},
				{Type: SegmentTypeIndex, Value: "1"},
				{Type: SegmentTypeIndex, Value: "2"},
			},
		},
		{
			name: "mixed dot and bracket",
			path: "$.users[0].name",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "users"},
				{Type: SegmentTypeIndex, Value: "0"},
				{Type: SegmentTypeField, Value: "name"},
			},
		},
	}

	jp := New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segments, err := jp.Parse(tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(segments) != len(tt.expected) {
				t.Fatalf("expected %d segments, got %d", len(tt.expected), len(segments))
			}

			for i, seg := range segments {
				if seg.Type != tt.expected[i].Type {
					t.Errorf("segment %d: expected type %s, got %s", i, tt.expected[i].Type, seg.Type)
				}
				if seg.Value != tt.expected[i].Value {
					t.Errorf("segment %d: expected value %s, got %s", i, tt.expected[i].Value, seg.Value)
				}
			}
		})
	}
}

// TestParse_Wildcard はワイルドカードのパースをテスト
func TestParse_Wildcard(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected []PathSegment
	}{
		{
			name: "wildcard dot notation",
			path: "$.*",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeWildcard, Value: "*"},
			},
		},
		{
			name: "wildcard bracket notation",
			path: "$[*]",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeWildcard, Value: "*"},
			},
		},
		{
			name: "wildcard with field",
			path: "$.users[*].name",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeField, Value: "users"},
				{Type: SegmentTypeWildcard, Value: "*"},
				{Type: SegmentTypeField, Value: "name"},
			},
		},
		{
			name: "multiple wildcards",
			path: "$.*.*",
			expected: []PathSegment{
				{Type: SegmentTypeRoot, Value: "$"},
				{Type: SegmentTypeWildcard, Value: "*"},
				{Type: SegmentTypeWildcard, Value: "*"},
			},
		},
	}

	jp := New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			segments, err := jp.Parse(tt.path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(segments) != len(tt.expected) {
				t.Fatalf("expected %d segments, got %d", len(tt.expected), len(segments))
			}

			for i, seg := range segments {
				if seg.Type != tt.expected[i].Type {
					t.Errorf("segment %d: expected type %s, got %s", i, tt.expected[i].Type, seg.Type)
				}
				if seg.Value != tt.expected[i].Value {
					t.Errorf("segment %d: expected value %s, got %s", i, tt.expected[i].Value, seg.Value)
				}
			}
		})
	}
}

// TestParse_SyntaxErrors は構文エラーのケースをテスト
func TestParse_SyntaxErrors(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		expectedCode model.ErrorCode
	}{
		{
			name:         "empty path",
			path:         "",
			expectedCode: model.ErrJSONPathSyntax,
		},
		{
			name:         "unclosed bracket",
			path:         "$[0",
			expectedCode: model.ErrJSONPathSyntax,
		},
		{
			name:         "empty field after dot",
			path:         "$.user.",
			expectedCode: model.ErrJSONPathSyntax,
		},
		{
			name:         "empty bracket content",
			path:         "$['']",
			expectedCode: model.ErrJSONPathSyntax,
		},
		{
			name:         "negative index",
			path:         "$[-1]",
			expectedCode: model.ErrJSONPathSyntax,
		},
		{
			name:         "invalid bracket content",
			path:         "$[abc]",
			expectedCode: model.ErrJSONPathSyntax,
		},
	}

	jp := New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := jp.Parse(tt.path)
			assertErrorCode(t, err, tt.expectedCode)
		})
	}
}

// TestExtract_SimpleFields は単純なフィールド抽出をテスト
func TestExtract_SimpleFields(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"name": "John",
		"age": 30,
		"active": true
	}`)

	tests := []struct {
		name     string
		path     string
		expected any
	}{
		{
			name:     "string field",
			path:     "$.name",
			expected: "John",
		},
		{
			name:     "number field",
			path:     "$.age",
			expected: float64(30),
		},
		{
			name:     "boolean field",
			path:     "$.active",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := jp.Extract(tt.path, data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}

			if !reflect.DeepEqual(results[0], tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, results[0])
			}
		})
	}
}

// TestExtract_NestedFields はネストされたフィールド抽出をテスト
func TestExtract_NestedFields(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"user": {
			"profile": {
				"name": "Alice",
				"email": "alice@example.com"
			}
		}
	}`)

	tests := []struct {
		name     string
		path     string
		expected any
	}{
		{
			name:     "nested name",
			path:     "$.user.profile.name",
			expected: "Alice",
		},
		{
			name:     "nested email",
			path:     "$.user.profile.email",
			expected: "alice@example.com",
		},
		{
			name: "intermediate object",
			path: "$.user.profile",
			expected: map[string]any{
				"name":  "Alice",
				"email": "alice@example.com",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := jp.Extract(tt.path, data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}

			if !reflect.DeepEqual(results[0], tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, results[0])
			}
		})
	}
}

// TestExtract_ArrayIndex は配列インデックスアクセスをテスト
func TestExtract_ArrayIndex(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"users": ["Alice", "Bob", "Charlie"]
	}`)

	tests := []struct {
		name     string
		path     string
		expected any
	}{
		{
			name:     "first element",
			path:     "$.users[0]",
			expected: "Alice",
		},
		{
			name:     "second element",
			path:     "$.users[1]",
			expected: "Bob",
		},
		{
			name:     "third element",
			path:     "$.users[2]",
			expected: "Charlie",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := jp.Extract(tt.path, data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}

			if !reflect.DeepEqual(results[0], tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, results[0])
			}
		})
	}
}

// TestExtract_ComplexArray は複雑な配列構造をテスト
func TestExtract_ComplexArray(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"users": [
			{"name": "Alice", "age": 25},
			{"name": "Bob", "age": 30},
			{"name": "Charlie", "age": 35}
		]
	}`)

	tests := []struct {
		name     string
		path     string
		expected any
	}{
		{
			name:     "first user name",
			path:     "$.users[0].name",
			expected: "Alice",
		},
		{
			name:     "second user age",
			path:     "$.users[1].age",
			expected: float64(30),
		},
		{
			name: "first user object",
			path: "$.users[0]",
			expected: map[string]any{
				"name": "Alice",
				"age":  float64(25),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := jp.Extract(tt.path, data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}

			if !reflect.DeepEqual(results[0], tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, results[0])
			}
		})
	}
}

// TestExtract_Wildcard はワイルドカード抽出をテスト
func TestExtract_Wildcard(t *testing.T) {
	jp := New()

	t.Run("wildcard on object", func(t *testing.T) {
		data := parseJSON(t, `{
			"user1": {"name": "Alice"},
			"user2": {"name": "Bob"},
			"user3": {"name": "Charlie"}
		}`)

		results, err := jp.Extract("$.*", data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(results) != 3 {
			t.Fatalf("expected 3 results, got %d", len(results))
		}

		// 結果はオブジェクトのすべてのフィールド値（順序は保証されない）
		for _, result := range results {
			obj, ok := result.(map[string]any)
			if !ok {
				t.Errorf("expected map[string]any, got %T", result)
				continue
			}
			if _, hasName := obj["name"]; !hasName {
				t.Errorf("expected name field in result")
			}
		}
	})

	t.Run("wildcard on array", func(t *testing.T) {
		data := parseJSON(t, `{
			"users": ["Alice", "Bob", "Charlie"]
		}`)

		results, err := jp.Extract("$.users[*]", data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(results) != 3 {
			t.Fatalf("expected 3 results, got %d", len(results))
		}

		expected := []string{"Alice", "Bob", "Charlie"}
		for i, result := range results {
			if result != expected[i] {
				t.Errorf("result %d: expected %v, got %v", i, expected[i], result)
			}
		}
	})

	t.Run("wildcard with nested field", func(t *testing.T) {
		data := parseJSON(t, `{
			"users": [
				{"name": "Alice", "age": 25},
				{"name": "Bob", "age": 30},
				{"name": "Charlie", "age": 35}
			]
		}`)

		results, err := jp.Extract("$.users[*].name", data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(results) != 3 {
			t.Fatalf("expected 3 results, got %d", len(results))
		}

		expected := []string{"Alice", "Bob", "Charlie"}
		for i, result := range results {
			if result != expected[i] {
				t.Errorf("result %d: expected %v, got %v", i, expected[i], result)
			}
		}
	})
}

// TestExtract_PathNotFound はパスが見つからない場合をテスト
func TestExtract_PathNotFound(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"user": {
			"name": "Alice"
		}
	}`)

	tests := []struct {
		name string
		path string
	}{
		{
			name: "nonexistent field",
			path: "$.user.email",
		},
		{
			name: "nonexistent top-level field",
			path: "$.admin",
		},
		{
			name: "out of bounds array index",
			path: "$.users[10]",
		},
		{
			name: "array index on non-array",
			path: "$.user[0]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := jp.Extract(tt.path, data)
			assertErrorCode(t, err, model.ErrJSONPathNotFound)
		})
	}
}

// TestExtract_BracketNotation はブラケット記法での抽出をテスト
func TestExtract_BracketNotation(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"user-name": "Alice",
		"user email": "alice@example.com",
		"nested": {
			"field-with-dash": "value1"
		}
	}`)

	tests := []struct {
		name     string
		path     string
		expected any
	}{
		{
			name:     "field with dash",
			path:     "$['user-name']",
			expected: "Alice",
		},
		{
			name:     "field with space",
			path:     "$['user email']",
			expected: "alice@example.com",
		},
		{
			name:     "nested field with dash",
			path:     "$.nested['field-with-dash']",
			expected: "value1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := jp.Extract(tt.path, data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}

			if !reflect.DeepEqual(results[0], tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, results[0])
			}
		})
	}
}

// TestExtractSingle は単一値抽出をテスト
func TestExtractSingle(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"user": {
			"name": "Alice"
		}
	}`)

	result, err := jp.ExtractSingle("$.user.name", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != "Alice" {
		t.Errorf("expected Alice, got %v", result)
	}
}

// TestExtractSingle_NotFound は単一値抽出で値が見つからない場合をテスト
func TestExtractSingle_NotFound(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"user": {
			"name": "Alice"
		}
	}`)

	_, err := jp.ExtractSingle("$.user.email", data)
	assertErrorCode(t, err, model.ErrJSONPathNotFound)
}

// TestExtractFromJSON は JSON 文字列からの抽出をテスト
func TestExtractFromJSON(t *testing.T) {
	jp := New()
	jsonStr := `{"user": {"name": "Alice"}}`

	results, err := jp.ExtractFromJSON("$.user.name", jsonStr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0] != "Alice" {
		t.Errorf("expected Alice, got %v", results[0])
	}
}

// TestExtractFromJSON_InvalidJSON は不正な JSON をテスト
func TestExtractFromJSON_InvalidJSON(t *testing.T) {
	jp := New()
	jsonStr := `{invalid json}`

	_, err := jp.ExtractFromJSON("$.user", jsonStr)
	assertErrorCode(t, err, model.ErrJSONParse)
}

// TestExtract_RootPath はルートパスのみの場合をテスト
func TestExtract_RootPath(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{"name": "Alice", "age": 30}`)

	results, err := jp.Extract("$", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	expected := map[string]any{
		"name": "Alice",
		"age":  float64(30),
	}

	if !reflect.DeepEqual(results[0], expected) {
		t.Errorf("expected %v, got %v", expected, results[0])
	}
}

// TestExtract_DeepNesting は深いネストをテスト
func TestExtract_DeepNesting(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"a": {
			"b": {
				"c": {
					"d": {
						"e": "value"
					}
				}
			}
		}
	}`)

	result, err := jp.ExtractSingle("$.a.b.c.d.e", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != "value" {
		t.Errorf("expected 'value', got %v", result)
	}
}

// TestExtract_MixedArrayAndObject は配列とオブジェクトの混在をテスト
func TestExtract_MixedArrayAndObject(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"departments": [
			{
				"name": "Engineering",
				"employees": [
					{"name": "Alice", "role": "Developer"},
					{"name": "Bob", "role": "Manager"}
				]
			},
			{
				"name": "Sales",
				"employees": [
					{"name": "Charlie", "role": "Sales Rep"}
				]
			}
		]
	}`)

	tests := []struct {
		name     string
		path     string
		expected any
	}{
		{
			name:     "first department name",
			path:     "$.departments[0].name",
			expected: "Engineering",
		},
		{
			name:     "first employee of first department",
			path:     "$.departments[0].employees[0].name",
			expected: "Alice",
		},
		{
			name:     "second employee role",
			path:     "$.departments[0].employees[1].role",
			expected: "Manager",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := jp.Extract(tt.path, data)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d", len(results))
			}

			if !reflect.DeepEqual(results[0], tt.expected) {
				t.Errorf("expected %v, got %v", tt.expected, results[0])
			}
		})
	}
}

// TestExtract_NullValue は null 値の抽出をテスト
func TestExtract_NullValue(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"user": {
			"name": "Alice",
			"email": null
		}
	}`)

	result, err := jp.ExtractSingle("$.user.email", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

// TestExtract_EmptyArray は空配列をテスト
func TestExtract_EmptyArray(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"users": []
	}`)

	results, err := jp.Extract("$.users[*]", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results for empty array wildcard, got %d", len(results))
	}
}

// TestExtract_EmptyObject は空オブジェクトをテスト
func TestExtract_EmptyObject(t *testing.T) {
	jp := New()
	data := parseJSON(t, `{
		"user": {}
	}`)

	results, err := jp.Extract("$.user.*", data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results for empty object wildcard, got %d", len(results))
	}
}
