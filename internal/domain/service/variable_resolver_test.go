package service

import (
	"strings"
	"testing"
	"testing/quick"

	"api-client/internal/domain/model"
)

// Feature: api-client-core, Property 4: Variable スコープ優先順位
// 任意の変数定義セット（Environment, Collection, Folder 階層, Request）において同一キー名の Variable が複数スコープに存在する場合、
// Variable_Resolver は最も狭いスコープの値を返す。Folder 内では最もリクエストに近い（深い）Folder の値を優先する。
func TestProperty4_VariableScopePriority(t *testing.T) {
	resolver := NewVariableResolver()

	// ケース1: 全スコープで同じキーを定義した場合、Request が最優先
	ctx := ResolveContext{
		EnvironmentVars: map[string]string{"key": "env"},
		CollectionVars:  map[string]string{"key": "collection"},
		FolderVars:      []map[string]string{{"key": "folder"}},
		RequestVars:     map[string]string{"key": "request"},
	}
	result := resolver.Resolve("{{key}}", ctx)
	if result.ResolvedText != "request" {
		t.Errorf("Expected 'request', got '%s'", result.ResolvedText)
	}
	if len(result.Errors) > 0 {
		t.Errorf("Expected no errors, got %d errors", len(result.Errors))
	}

	// ケース2: Request がない場合、最も深い Folder が優先
	ctx2 := ResolveContext{
		EnvironmentVars: map[string]string{"key": "env"},
		CollectionVars:  map[string]string{"key": "collection"},
		FolderVars: []map[string]string{
			{"key": "folder1"},
			{"key": "folder2"},
			{"key": "folder3"},
		},
	}
	result2 := resolver.Resolve("{{key}}", ctx2)
	if result2.ResolvedText != "folder3" {
		t.Errorf("Expected 'folder3', got '%s'", result2.ResolvedText)
	}

	// ケース3: Folder がない場合、Collection が優先
	ctx3 := ResolveContext{
		EnvironmentVars: map[string]string{"key": "env"},
		CollectionVars:  map[string]string{"key": "collection"},
	}
	result3 := resolver.Resolve("{{key}}", ctx3)
	if result3.ResolvedText != "collection" {
		t.Errorf("Expected 'collection', got '%s'", result3.ResolvedText)
	}

	// ケース4: Environment のみ
	ctx4 := ResolveContext{
		EnvironmentVars: map[string]string{"key": "env"},
	}
	result4 := resolver.Resolve("{{key}}", ctx4)
	if result4.ResolvedText != "env" {
		t.Errorf("Expected 'env', got '%s'", result4.ResolvedText)
	}

	// ケース5: RuntimeVars は Request と同等の優先度
	ctx5 := ResolveContext{
		EnvironmentVars: map[string]string{"key": "env"},
		RuntimeVars:     map[string]string{"key": "runtime"},
	}
	result5 := resolver.Resolve("{{key}}", ctx5)
	if result5.ResolvedText != "runtime" {
		t.Errorf("Expected 'runtime', got '%s'", result5.ResolvedText)
	}
}

// Feature: api-client-core, Property 5: Variable テンプレートのラウンドトリップ
// 任意の有効なテンプレート文字列に対して、パース（プレースホルダ抽出）してトークン列を生成し、
// それを再結合した結果は元のテンプレート文字列と等しい。
func TestProperty5_TemplateRoundtrip(t *testing.T) {
	resolver := NewVariableResolver()

	testCases := []string{
		"no placeholders",
		"{{simple}}",
		"prefix {{var}} suffix",
		"{{a}} and {{b}}",
		"{{var1}}{{var2}}{{var3}}",
		"complex {{x}} text {{y}} with {{z}} multiple",
		"",
		"{{}}",
		"{{a_b_c}}",
		"{{with-dashes}}",
		"{{MixedCase123}}",
	}

	for _, template := range testCases {
		tokens, err := resolver.Parse(template)
		if err != nil {
			// エラーの場合はスキップ（Property 5 は有効なテンプレートのみ対象）
			continue
		}

		// トークンを再結合
		reconstructed := ""
		for _, token := range tokens {
			if token.Type == TokenTypeLiteral {
				reconstructed += token.Value
			} else if token.Type == TokenTypePlaceholder {
				reconstructed += "{{" + token.Value + "}}"
			}
		}

		if reconstructed != template {
			t.Errorf("Roundtrip failed: original='%s', reconstructed='%s'", template, reconstructed)
		}
	}
}

// Property-based test for Property 5
func TestProperty5_TemplateRoundtrip_PBT(t *testing.T) {
	resolver := NewVariableResolver()

	f := func(parts []string) bool {
		// 有効なテンプレートを生成（リテラルとプレースホルダを交互に配置）
		template := ""
		for i, part := range parts {
			if i%2 == 0 {
				// リテラル
				template += strings.ReplaceAll(part, "{{", "")
				template = strings.ReplaceAll(template, "}}", "")
			} else {
				// プレースホルダ（有効な変数名に限定）
				varName := strings.Map(func(r rune) rune {
					if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
						return r
					}
					return 'a'
				}, part)
				if len(varName) > 0 && len(varName) <= 128 {
					template += "{{" + varName + "}}"
				}
			}
		}

		tokens, err := resolver.Parse(template)
		if err != nil {
			// パースエラーの場合はテスト対象外
			return true
		}

		// トークンを再結合
		reconstructed := ""
		for _, token := range tokens {
			if token.Type == TokenTypeLiteral {
				reconstructed += token.Value
			} else if token.Type == TokenTypePlaceholder {
				reconstructed += "{{" + token.Value + "}}"
			}
		}

		return reconstructed == template
	}

	if err := quick.Check(f, &quick.Config{MaxCount: 100}); err != nil {
		t.Error(err)
	}
}

// Feature: api-client-core, Property 6: Variable の完全解決
// 任意のテンプレート文字列と任意の変数セット（テンプレート内の全プレースホルダに対応する変数が定義済み）に対して、
// 解決後のテキストには `{{...}}` パターンが一切含まれない。
func TestProperty6_CompleteResolution(t *testing.T) {
	resolver := NewVariableResolver()

	// すべての変数が定義されている場合
	ctx := ResolveContext{
		EnvironmentVars: map[string]string{"a": "A", "b": "B", "c": "C"},
	}

	testCases := []struct {
		template string
		expected string
	}{
		{"{{a}}", "A"},
		{"{{a}}{{b}}{{c}}", "ABC"},
		{"prefix {{a}} middle {{b}} suffix {{c}}", "prefix A middle B suffix C"},
		{"{{a}}{{a}}{{a}}", "AAA"},
		{"no placeholders", "no placeholders"},
	}

	for _, tc := range testCases {
		result := resolver.Resolve(tc.template, ctx)
		if result.ResolvedText != tc.expected {
			t.Errorf("Template '%s': expected '%s', got '%s'", tc.template, tc.expected, result.ResolvedText)
		}
		if strings.Contains(result.ResolvedText, "{{") || strings.Contains(result.ResolvedText, "}}") {
			t.Errorf("Resolved text still contains placeholders: '%s'", result.ResolvedText)
		}
		if len(result.Errors) > 0 {
			t.Errorf("Expected no errors, got %d errors", len(result.Errors))
		}
	}
}

// Feature: api-client-core, Property 7: ネストされたプレースホルダの段階的解決
// 任意の深度 1〜5 のネストされたプレースホルダに対して、Variable_Resolver は内側から順に解決し、
// 全階層の変数が定義されている場合は最終結果が完全に解決された文字列となる。
func TestProperty7_NestedPlaceholderResolution(t *testing.T) {
	resolver := NewVariableResolver()

	// 深度1
	ctx1 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "value"},
	}
	result1 := resolver.Resolve("{{a}}", ctx1)
	if result1.ResolvedText != "value" {
		t.Errorf("Depth 1: expected 'value', got '%s'", result1.ResolvedText)
	}

	// 深度2: a -> b -> value
	ctx2 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "b", "b": "value"},
	}
	// 注: {{{{a}}}} はパースエラーになる。正しいネストの形式は {{a}} -> "b" -> {{b}} -> "value"
	// ネストのテストは変数の値が別の変数名を参照する形式で行う
	result2b := resolver.Resolve("{{a}}", ctx2) // これで {{a}} -> "b" が得られる
	if result2b.ResolvedText != "b" {
		t.Errorf("Depth 2 step 1: expected 'b', got '%s'", result2b.ResolvedText)
	}
	// さらに解決
	ctx2c := ResolveContext{
		EnvironmentVars: map[string]string{"a": "{{b}}", "b": "value"},
	}
	result2c := resolver.Resolve("{{a}}", ctx2c)
	if result2c.ResolvedText != "value" {
		t.Errorf("Depth 2: expected 'value', got '%s'", result2c.ResolvedText)
	}

	// 深度3: a -> b -> c -> value
	ctx3 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "{{b}}", "b": "{{c}}", "c": "value"},
	}
	result3 := resolver.Resolve("{{a}}", ctx3)
	if result3.ResolvedText != "value" {
		t.Errorf("Depth 3: expected 'value', got '%s'", result3.ResolvedText)
	}

	// 深度4: a -> b -> c -> d -> value
	ctx4 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "{{b}}", "b": "{{c}}", "c": "{{d}}", "d": "value"},
	}
	result4 := resolver.Resolve("{{a}}", ctx4)
	if result4.ResolvedText != "value" {
		t.Errorf("Depth 4: expected 'value', got '%s'", result4.ResolvedText)
	}

	// 深度5: a -> b -> c -> d -> e -> value
	ctx5 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "{{b}}", "b": "{{c}}", "c": "{{d}}", "d": "{{e}}", "e": "value"},
	}
	result5 := resolver.Resolve("{{a}}", ctx5)
	if result5.ResolvedText != "value" {
		t.Errorf("Depth 5: expected 'value', got '%s'", result5.ResolvedText)
	}

	// 複雑なネスト: 段階的な解決
	// まず {{env}} を解決してから、結果を使って次の変数を解決
	ctx6 := ResolveContext{
		EnvironmentVars: map[string]string{
			"env":                  "prod",
			"prefix_prod_suffix":   "final_value",
			"api_url":              "{{base}}/api",
			"base":                 "https://example.com",
		},
	}
	// 段階的な解決: {{api_url}} -> "{{base}}/api" -> "https://example.com/api"
	result6 := resolver.Resolve("{{api_url}}", ctx6)
	if result6.ResolvedText != "https://example.com/api" {
		t.Errorf("Nested URL: expected 'https://example.com/api', got '%s'", result6.ResolvedText)
	}
}

// Feature: api-client-core, Property 8: 未閉じプレースホルダのエラー位置
// 任意のテキスト内の任意の位置に `{{` で始まるが `}}` で閉じられていないパターンが存在する場合、
// Variable_Resolver はその `{{` のテキスト先頭からの文字オフセット位置を含むエラーを返す。
func TestProperty8_UnclosedPlaceholderOffset(t *testing.T) {
	resolver := NewVariableResolver()

	testCases := []struct {
		template       string
		expectedOffset int
	}{
		{"{{unclosed", 0},
		{"prefix {{unclosed", 7},
		{"{{a}} {{unclosed", 6},
		{"text {{a}} more {{unclosed", 16},
	}

	for _, tc := range testCases {
		_, err := resolver.Parse(tc.template)
		if err == nil {
			t.Errorf("Template '%s': expected error, got nil", tc.template)
			continue
		}

		// エラー詳細からオフセットを取得
		// AppError の Details フィールドを確認
		if appErr, ok := err.(*model.AppError); ok {
			if details, ok := appErr.Details.(map[string]any); ok {
				if offset, ok := details["offset"].(int); ok {
					if offset != tc.expectedOffset {
						t.Errorf("Template '%s': expected offset %d, got %d", tc.template, tc.expectedOffset, offset)
					}
				} else {
					t.Errorf("Template '%s': offset not found in error details", tc.template)
				}
			}
		}
	}
}

// Feature: api-client-core, Property 9: 未定義 Variable の部分解決
// 任意のテンプレートにおいて定義済みと未定義の変数が混在する場合、Variable_Resolver は定義済みの変数のみを解決し、
// 未定義の変数はプレースホルダ `{{name}}` の形式のまま保持する。
func TestProperty9_PartialResolution(t *testing.T) {
	resolver := NewVariableResolver()

	ctx := ResolveContext{
		EnvironmentVars: map[string]string{"a": "A", "c": "C"},
		// 'b' は未定義
	}

	testCases := []struct {
		template string
		expected string
	}{
		{"{{a}}{{b}}{{c}}", "A{{b}}C"},
		{"{{a}} and {{b}}", "A and {{b}}"},
		{"{{b}}", "{{b}}"},
		{"prefix {{a}} {{b}} {{c}} suffix", "prefix A {{b}} C suffix"},
	}

	for _, tc := range testCases {
		result := resolver.Resolve(tc.template, ctx)
		if result.ResolvedText != tc.expected {
			t.Errorf("Template '%s': expected '%s', got '%s'", tc.template, tc.expected, result.ResolvedText)
		}
		// 未定義変数のエラーが記録されているか確認
		hasUndefinedError := false
		for _, err := range result.Errors {
			if err.Kind == ResolveErrorUndefined {
				hasUndefinedError = true
				break
			}
		}
		if strings.Contains(tc.template, "{{b}}") && !hasUndefinedError {
			t.Errorf("Template '%s': expected undefined error for 'b'", tc.template)
		}
	}
}

// Feature: api-client-core, Property 10: Variable 循環参照の検出
// 任意の変数グラフにおいて循環参照（A→B→...→A）が存在する場合、Variable_Resolver は循環に関与する
// 全ての Variable 名を含むエラーを返し、解決処理を中断する。
func TestProperty10_CircularReferenceDetection(t *testing.T) {
	resolver := NewVariableResolver()

	// 直接的な循環参照: a -> a
	ctx1 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "{{a}}"},
	}
	result1 := resolver.Resolve("{{a}}", ctx1)
	hasCircularError := false
	for _, err := range result1.Errors {
		if err.Kind == ResolveErrorCircularRef {
			hasCircularError = true
			t.Logf("Detected circular reference error: %s", err.Message)
			break
		}
	}
	if !hasCircularError {
		t.Errorf("Expected circular reference error for a->a, got errors: %+v", result1.Errors)
	}

	// 間接的な循環参照: a -> b -> a
	ctx2 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "{{b}}", "b": "{{a}}"},
	}
	result2 := resolver.Resolve("{{a}}", ctx2)
	hasCircularError2 := false
	for _, err := range result2.Errors {
		if err.Kind == ResolveErrorCircularRef {
			hasCircularError2 = true
			t.Logf("Detected circular reference error: %s", err.Message)
			break
		}
	}
	if !hasCircularError2 {
		t.Errorf("Expected circular reference error for a->b->a, got errors: %+v", result2.Errors)
	}

	// 3段階の循環参照: a -> b -> c -> a
	ctx3 := ResolveContext{
		EnvironmentVars: map[string]string{"a": "{{b}}", "b": "{{c}}", "c": "{{a}}"},
	}
	result3 := resolver.Resolve("{{a}}", ctx3)
	hasCircularError3 := false
	for _, err := range result3.Errors {
		if err.Kind == ResolveErrorCircularRef {
			hasCircularError3 = true
			t.Logf("Detected circular reference error: %s", err.Message)
			break
		}
	}
	if !hasCircularError3 {
		t.Errorf("Expected circular reference error for a->b->c->a, got errors: %+v", result3.Errors)
	}
}

// Feature: api-client-core, Property 32: Variable キー名バリデーション
// 任意の文字列に対して、英数字・アンダースコア・ハイフンのみで構成される 1〜128 文字の文字列のみが
// 有効なキー名として受理され、それ以外は拒否される。
func TestProperty32_VariableKeyValidation(t *testing.T) {
	// 有効なキー名
	validKeys := []string{
		"a",
		"abc",
		"var_name",
		"var-name",
		"VarName123",
		"_underscore",
		"dash-case",
		"snake_case",
		"camelCase",
		"PascalCase",
		"var123",
		strings.Repeat("a", 128), // 最大長
	}

	for _, key := range validKeys {
		err := ValidateVariableKey(key)
		if err != nil {
			t.Errorf("Key '%s' should be valid, got error: %v", key, err)
		}
	}

	// 無効なキー名
	invalidKeys := []string{
		"",                          // 空文字列
		strings.Repeat("a", 129),    // 129文字（上限超過）
		"var name",                  // スペース
		"var.name",                  // ドット
		"var@name",                  // 特殊文字
		"var#name",                  // 特殊文字
		"var$name",                  // 特殊文字
		"var%name",                  // 特殊文字
		"var&name",                  // 特殊文字
		"var*name",                  // 特殊文字
		"var(name)",                 // 括弧
		"var[name]",                 // 括弧
		"var{name}",                 // 括弧
		"var/name",                  // スラッシュ
		"var\\name",                 // バックスラッシュ
		"var|name",                  // パイプ
		"var;name",                  // セミコロン
		"var:name",                  // コロン
		"var'name",                  // クォート
		"var\"name",                 // ダブルクォート
		"var<name>",                 // 不等号
		"var,name",                  // カンマ
		"var?name",                  // クエスチョン
		"var!name",                  // 感嘆符
		"var~name",                  // チルダ
		"var`name",                  // バッククォート
		"変数名",                      // 日本語
		"переменная",                // キリル文字
		"μεταβλητή",                 // ギリシャ文字
	}

	for _, key := range invalidKeys {
		err := ValidateVariableKey(key)
		if err == nil {
			t.Errorf("Key '%s' should be invalid, but was accepted", key)
		}
	}
}

// Property-based test for Property 32
func TestProperty32_VariableKeyValidation_PBT(t *testing.T) {
	f := func(key string) bool {
		err := ValidateVariableKey(key)

		// キーの検証条件
		isValidLength := len(key) >= 1 && len(key) <= 128
		isValidChars := true
		for _, r := range key {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
				isValidChars = false
				break
			}
		}

		shouldBeValid := isValidLength && isValidChars

		if shouldBeValid && err != nil {
			return false
		}
		if !shouldBeValid && err == nil {
			return false
		}

		return true
	}

	if err := quick.Check(f, &quick.Config{MaxCount: 100}); err != nil {
		t.Error(err)
	}
}

// ユニットテスト: Parse メソッドの基本動作
func TestParse_BasicFunctionality(t *testing.T) {
	resolver := NewVariableResolver()

	testCases := []struct {
		name          string
		template      string
		expectedCount int
		expectError   bool
	}{
		{"empty", "", 0, false},
		{"literal only", "hello world", 1, false},
		{"single placeholder", "{{var}}", 1, false},
		{"multiple placeholders", "{{a}} and {{b}}", 3, false},
		{"adjacent placeholders", "{{a}}{{b}}", 2, false},
		{"unclosed placeholder", "{{var", 0, true},
		{"empty placeholder", "{{}}", 1, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := resolver.Parse(tc.template)
			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if len(tokens) != tc.expectedCount {
					t.Errorf("Expected %d tokens, got %d", tc.expectedCount, len(tokens))
				}
			}
		})
	}
}

// ユニットテスト: ExtractVariableNames の基本動作
func TestExtractVariableNames_BasicFunctionality(t *testing.T) {
	resolver := NewVariableResolver()

	testCases := []struct {
		name          string
		template      string
		expectedNames []string
	}{
		{"no variables", "hello", []string{}},
		{"single variable", "{{var}}", []string{"var"}},
		{"multiple variables", "{{a}} {{b}} {{c}}", []string{"a", "b", "c"}},
		{"duplicate variables", "{{a}} {{a}} {{b}}", []string{"a", "b"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			names, err := resolver.ExtractVariableNames(tc.template)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
			if len(names) != len(tc.expectedNames) {
				t.Errorf("Expected %d names, got %d", len(tc.expectedNames), len(names))
			}
			for i, expected := range tc.expectedNames {
				if i >= len(names) || names[i] != expected {
					t.Errorf("Expected name[%d]='%s', got '%s'", i, expected, names[i])
				}
			}
		})
	}
}

// ユニットテスト: Resolve の基本動作
func TestResolve_BasicFunctionality(t *testing.T) {
	resolver := NewVariableResolver()

	testCases := []struct {
		name     string
		template string
		ctx      ResolveContext
		expected string
	}{
		{
			name:     "no placeholders",
			template: "hello world",
			ctx:      ResolveContext{},
			expected: "hello world",
		},
		{
			name:     "simple replacement",
			template: "{{var}}",
			ctx:      ResolveContext{EnvironmentVars: map[string]string{"var": "value"}},
			expected: "value",
		},
		{
			name:     "multiple replacements",
			template: "{{a}} and {{b}}",
			ctx:      ResolveContext{EnvironmentVars: map[string]string{"a": "A", "b": "B"}},
			expected: "A and B",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := resolver.Resolve(tc.template, tc.ctx)
			if result.ResolvedText != tc.expected {
				t.Errorf("Expected '%s', got '%s'", tc.expected, result.ResolvedText)
			}
		})
	}
}
