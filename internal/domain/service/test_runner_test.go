package service

import (
	"api-client/internal/domain/model"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
)

// Feature: api-client-core, Property 16: テスト比較演算の正しさ
// 任意の二つの数値 a, b に対して、比較演算子 eq/neq/gt/lt/gte/lte の結果は
// 数学的な同値/不等/大小関係と一致する
//
// **Validates: Requirements 5.4**
func TestProperty16_ComparisonOperatorsCorrectness(t *testing.T) {
	runner := NewTestRunner()

	// テストケース: 各演算子について数学的正しさを検証
	f := func(a, b float64) bool {
		// NaN や Inf を除外
		if math.IsNaN(a) || math.IsNaN(b) || math.IsInf(a, 0) || math.IsInf(b, 0) {
			return true
		}

		// 各演算子について検証
		tests := []struct {
			op       model.CompareOp
			expected bool
		}{
			{model.OpEq, a == b},
			{model.OpNeq, a != b},
			{model.OpGt, a > b},
			{model.OpLt, a < b},
			{model.OpGte, a >= b},
			{model.OpLte, a <= b},
		}

		for _, test := range tests {
			actual := runner.compare(a, b, test.op)
			if actual != test.expected {
				t.Logf("FAIL: compare(%f, %f, %s) = %v, expected %v", a, b, test.op, actual, test.expected)
				return false
			}
		}

		return true
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Errorf("Property 16 violated: %v", err)
	}
}

// Feature: api-client-core, Property 17: テストアサーションのヘッダー名照合（大文字小文字不区別）
// 任意のレスポンスヘッダー名とアサーション内のヘッダー名において、
// 大文字小文字のみが異なる場合でも同一ヘッダーとして照合される
//
// **Validates: Requirements 5.2**
func TestProperty17_HeaderNameCaseInsensitiveMatching(t *testing.T) {
	runner := NewTestRunner()

	// ヘッダー名のケースバリエーションを生成する関数
	generateCaseVariations := func(s string) []string {
		if len(s) == 0 {
			return []string{""}
		}
		
		variations := []string{
			strings.ToLower(s),
			strings.ToUpper(s),
			strings.Title(strings.ToLower(s)),
		}
		
		// ランダムな混在ケース
		chars := []rune(s)
		for i := range chars {
			if rand.Intn(2) == 0 {
				chars[i] = []rune(strings.ToUpper(string(chars[i])))[0]
			} else {
				chars[i] = []rune(strings.ToLower(string(chars[i])))[0]
			}
		}
		variations = append(variations, string(chars))
		
		return variations
	}

	// テストケース
	testHeaders := []string{
		"Content-Type",
		"Authorization",
		"X-Custom-Header",
		"Accept",
		"User-Agent",
	}

	for _, originalHeader := range testHeaders {
		variations := generateCaseVariations(originalHeader)
		
		for _, responseHeaderCase := range variations {
			for _, assertionHeaderCase := range variations {
				// レスポンスヘッダーを作成
				response := &HTTPResponse{
					StatusCode: 200,
					Headers:    map[string]string{responseHeaderCase: "test-value"},
					Body:       []byte{},
					DurationMs: 100,
				}

				// アサーションを作成
				assertion := model.Assertion{
					Name:       "header test",
					Target:     model.TargetHeader,
					Expression: assertionHeaderCase,
					Operator:   model.OpEq,
					Expected:   "test-value",
				}

				// テスト実行
				result := runner.executeAssertion(response, assertion, false, nil)

				// 検証: 常に成功するべき
				if result.Status != model.AssertPass {
					t.Errorf("Property 17 violated: header '%s' (response) vs '%s' (assertion) should match, got status %s, error: %s",
						responseHeaderCase, assertionHeaderCase, result.Status, result.Error)
				}
			}
		}
	}
}

// Feature: api-client-core, Property 18: 非JSON レスポンスでの部分アサーション実行
// 任意の非 JSON レスポンスボディに対して、ステータスコードとヘッダーに対する
// アサーションは正常に実行され、JSONPath ベースのアサーションはスキップとして記録される
//
// **Validates: Requirements 5.7**
func TestProperty18_NonJSONResponsePartialExecution(t *testing.T) {
	runner := NewTestRunner()

	f := func(statusCode uint16, headerValue string, bodyContent string) bool {
		// ステータスコードを有効な範囲に制限
		status := int(statusCode%500 + 100)
		
		// JSON として無効なボディを確保（JSON パース不可能な文字列）
		nonJSONBody := []byte(bodyContent)
		if len(bodyContent) == 0 {
			nonJSONBody = []byte("plain text response")
		}
		
		// JSON としてパース可能でないことを確認
		var testJSON any
		if json.Unmarshal(nonJSONBody, &testJSON) == nil {
			// パース可能な場合は無効化
			nonJSONBody = append([]byte("invalid-json:"), nonJSONBody...)
		}

		response := &HTTPResponse{
			StatusCode: status,
			Headers:    map[string]string{"X-Test-Header": headerValue},
			Body:       nonJSONBody,
			DurationMs: 100,
		}

		assertions := []model.Assertion{
			{
				Name:       "status check",
				Target:     model.TargetStatus,
				Expression: "",
				Operator:   model.OpEq,
				Expected:   strconv.Itoa(status),
			},
			{
				Name:       "header check",
				Target:     model.TargetHeader,
				Expression: "X-Test-Header",
				Operator:   model.OpEq,
				Expected:   headerValue,
			},
			{
				Name:       "jsonpath check",
				Target:     model.TargetJSONPath,
				Expression: "$.data",
				Operator:   model.OpEq,
				Expected:   "value",
			},
		}

		result := runner.Run(response, assertions)

		// 検証1: ステータスコードアサーションは成功
		if result.Assertions[0].Status != model.AssertPass {
			t.Logf("Status assertion should pass, got %s", result.Assertions[0].Status)
			return false
		}

		// 検証2: ヘッダーアサーションは成功
		if result.Assertions[1].Status != model.AssertPass {
			t.Logf("Header assertion should pass, got %s", result.Assertions[1].Status)
			return false
		}

		// 検証3: JSONPath アサーションはスキップ
		if result.Assertions[2].Status != model.AssertSkip {
			t.Logf("JSONPath assertion should be skipped, got %s", result.Assertions[2].Status)
			return false
		}

		// 検証4: サマリーの整合性
		if result.Summary.TotalCount != 3 {
			return false
		}
		if result.Summary.PassCount != 2 {
			return false
		}
		if result.Summary.SkipCount != 1 {
			return false
		}

		return true
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Errorf("Property 18 violated: %v", err)
	}
}

// Feature: api-client-core, Property 19: テスト結果サマリーの整合性
// 任意のアサーション結果リストに対して、サマリーの PassCount + FailCount + SkipCount は
// TotalCount と等しく、FailCount > 0 の場合のみ総合結果が不合格となる
//
// **Validates: Requirements 5.5**
func TestProperty19_TestResultSummaryConsistency(t *testing.T) {
	runner := NewTestRunner()

	// AssertionResult のスライスを生成する関数
	generateAssertionResults := func(passCount, failCount, skipCount int) []AssertionResult {
		results := make([]AssertionResult, 0, passCount+failCount+skipCount)
		
		for i := 0; i < passCount; i++ {
			results = append(results, AssertionResult{
				Name:     fmt.Sprintf("pass_%d", i),
				Status:   model.AssertPass,
				Expected: "value",
				Actual:   "value",
			})
		}
		
		for i := 0; i < failCount; i++ {
			results = append(results, AssertionResult{
				Name:     fmt.Sprintf("fail_%d", i),
				Status:   model.AssertFail,
				Expected: "expected",
				Actual:   "actual",
			})
		}
		
		for i := 0; i < skipCount; i++ {
			results = append(results, AssertionResult{
				Name:   fmt.Sprintf("skip_%d", i),
				Status: model.AssertSkip,
				Error:  "skipped",
			})
		}
		
		return results
	}

	f := func(passCount, failCount, skipCount uint8) bool {
		// カウントを適度な範囲に制限
		pass := int(passCount % 20)
		fail := int(failCount % 20)
		skip := int(skipCount % 20)
		
		results := generateAssertionResults(pass, fail, skip)
		summary := runner.calculateSummary(results)

		// 検証1: TotalCount の整合性
		expectedTotal := pass + fail + skip
		if summary.TotalCount != expectedTotal {
			t.Logf("TotalCount mismatch: got %d, expected %d", summary.TotalCount, expectedTotal)
			return false
		}

		// 検証2: PassCount + FailCount + SkipCount = TotalCount
		sumOfCounts := summary.PassCount + summary.FailCount + summary.SkipCount
		if sumOfCounts != summary.TotalCount {
			t.Logf("Sum of counts (%d) != TotalCount (%d)", sumOfCounts, summary.TotalCount)
			return false
		}

		// 検証3: 各カウントの正確性
		if summary.PassCount != pass {
			t.Logf("PassCount mismatch: got %d, expected %d", summary.PassCount, pass)
			return false
		}
		if summary.FailCount != fail {
			t.Logf("FailCount mismatch: got %d, expected %d", summary.FailCount, fail)
			return false
		}
		if summary.SkipCount != skip {
			t.Logf("SkipCount mismatch: got %d, expected %d", summary.SkipCount, skip)
			return false
		}

		return true
	}

	config := &quick.Config{MaxCount: 100}
	if err := quick.Check(f, config); err != nil {
		t.Errorf("Property 19 violated: %v", err)
	}
}

// ユニットテスト: 基本的な機能の検証

func TestTestRunner_StatusAssertion(t *testing.T) {
	runner := NewTestRunner()

	tests := []struct {
		name           string
		statusCode     int
		operator       model.CompareOp
		expected       string
		expectedStatus model.AssertionStatus
	}{
		{"equal 200", 200, model.OpEq, "200", model.AssertPass},
		{"equal fail", 200, model.OpEq, "404", model.AssertFail},
		{"not equal", 200, model.OpNeq, "404", model.AssertPass},
		{"greater than", 404, model.OpGt, "200", model.AssertPass},
		{"less than", 200, model.OpLt, "404", model.AssertPass},
		{"greater or equal", 200, model.OpGte, "200", model.AssertPass},
		{"less or equal", 200, model.OpLte, "200", model.AssertPass},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &HTTPResponse{
				StatusCode: tt.statusCode,
				Headers:    map[string]string{},
				Body:       []byte{},
				DurationMs: 100,
			}

			assertion := model.Assertion{
				Name:     tt.name,
				Target:   model.TargetStatus,
				Operator: tt.operator,
				Expected: tt.expected,
			}

			result := runner.Run(response, []model.Assertion{assertion})

			if len(result.Assertions) != 1 {
				t.Fatalf("expected 1 assertion result, got %d", len(result.Assertions))
			}

			if result.Assertions[0].Status != tt.expectedStatus {
				t.Errorf("expected status %s, got %s", tt.expectedStatus, result.Assertions[0].Status)
			}
		})
	}
}

func TestTestRunner_HeaderAssertion(t *testing.T) {
	runner := NewTestRunner()

	tests := []struct {
		name           string
		headers        map[string]string
		headerName     string
		operator       model.CompareOp
		expected       string
		expectedStatus model.AssertionStatus
	}{
		{
			"exact match",
			map[string]string{"Content-Type": "application/json"},
			"Content-Type",
			model.OpEq,
			"application/json",
			model.AssertPass,
		},
		{
			"case insensitive",
			map[string]string{"content-type": "application/json"},
			"Content-Type",
			model.OpEq,
			"application/json",
			model.AssertPass,
		},
		{
			"not found",
			map[string]string{},
			"Missing-Header",
			model.OpEq,
			"value",
			model.AssertFail,
		},
		{
			"not equal",
			map[string]string{"X-Custom": "value1"},
			"X-Custom",
			model.OpNeq,
			"value2",
			model.AssertPass,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &HTTPResponse{
				StatusCode: 200,
				Headers:    tt.headers,
				Body:       []byte{},
				DurationMs: 100,
			}

			assertion := model.Assertion{
				Name:       tt.name,
				Target:     model.TargetHeader,
				Expression: tt.headerName,
				Operator:   tt.operator,
				Expected:   tt.expected,
			}

			result := runner.Run(response, []model.Assertion{assertion})

			if len(result.Assertions) != 1 {
				t.Fatalf("expected 1 assertion result, got %d", len(result.Assertions))
			}

			if result.Assertions[0].Status != tt.expectedStatus {
				t.Errorf("expected status %s, got %s (error: %s)",
					tt.expectedStatus, result.Assertions[0].Status, result.Assertions[0].Error)
			}
		})
	}
}

func TestTestRunner_JSONPathAssertion(t *testing.T) {
	runner := NewTestRunner()

	jsonBody := []byte(`{
		"status": "success",
		"data": {
			"id": 123,
			"name": "test",
			"count": 42
		},
		"items": [1, 2, 3]
	}`)

	tests := []struct {
		name           string
		path           string
		operator       model.CompareOp
		expected       string
		expectedStatus model.AssertionStatus
	}{
		{"string field", "$.status", model.OpEq, "success", model.AssertPass},
		{"nested field", "$.data.name", model.OpEq, "test", model.AssertPass},
		{"number field", "$.data.count", model.OpEq, "42", model.AssertPass},
		{"number gt", "$.data.count", model.OpGt, "40", model.AssertPass},
		{"array index", "$.items[0]", model.OpEq, "1", model.AssertPass},
		{"path not found", "$.missing", model.OpEq, "value", model.AssertFail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := &HTTPResponse{
				StatusCode: 200,
				Headers:    map[string]string{},
				Body:       jsonBody,
				DurationMs: 100,
			}

			assertion := model.Assertion{
				Name:       tt.name,
				Target:     model.TargetJSONPath,
				Expression: tt.path,
				Operator:   tt.operator,
				Expected:   tt.expected,
			}

			result := runner.Run(response, []model.Assertion{assertion})

			if len(result.Assertions) != 1 {
				t.Fatalf("expected 1 assertion result, got %d", len(result.Assertions))
			}

			if result.Assertions[0].Status != tt.expectedStatus {
				t.Errorf("expected status %s, got %s (actual: %s, error: %s)",
					tt.expectedStatus, result.Assertions[0].Status,
					result.Assertions[0].Actual, result.Assertions[0].Error)
			}
		})
	}
}

func TestTestRunner_NonJSONResponse(t *testing.T) {
	runner := NewTestRunner()

	response := &HTTPResponse{
		StatusCode: 200,
		Headers:    map[string]string{"Content-Type": "text/plain"},
		Body:       []byte("plain text response"),
		DurationMs: 100,
	}

	assertions := []model.Assertion{
		{
			Name:     "status check",
			Target:   model.TargetStatus,
			Operator: model.OpEq,
			Expected: "200",
		},
		{
			Name:       "header check",
			Target:     model.TargetHeader,
			Expression: "Content-Type",
			Operator:   model.OpEq,
			Expected:   "text/plain",
		},
		{
			Name:       "jsonpath check",
			Target:     model.TargetJSONPath,
			Expression: "$.data",
			Operator:   model.OpEq,
			Expected:   "value",
		},
	}

	result := runner.Run(response, assertions)

	// ステータスとヘッダーは成功
	if result.Assertions[0].Status != model.AssertPass {
		t.Errorf("status assertion should pass, got %s", result.Assertions[0].Status)
	}
	if result.Assertions[1].Status != model.AssertPass {
		t.Errorf("header assertion should pass, got %s", result.Assertions[1].Status)
	}

	// JSONPath はスキップ
	if result.Assertions[2].Status != model.AssertSkip {
		t.Errorf("jsonpath assertion should be skipped, got %s", result.Assertions[2].Status)
	}

	// サマリー確認
	if result.Summary.TotalCount != 3 {
		t.Errorf("expected total 3, got %d", result.Summary.TotalCount)
	}
	if result.Summary.PassCount != 2 {
		t.Errorf("expected 2 pass, got %d", result.Summary.PassCount)
	}
	if result.Summary.SkipCount != 1 {
		t.Errorf("expected 1 skip, got %d", result.Summary.SkipCount)
	}
}

func TestTestRunner_SummaryConsistency(t *testing.T) {
	runner := NewTestRunner()

	jsonBody := []byte(`{"value": 100}`)
	response := &HTTPResponse{
		StatusCode: 200,
		Headers:    map[string]string{"X-Header": "test"},
		Body:       jsonBody,
		DurationMs: 100,
	}

	assertions := []model.Assertion{
		{Name: "pass1", Target: model.TargetStatus, Operator: model.OpEq, Expected: "200"},
		{Name: "pass2", Target: model.TargetHeader, Expression: "X-Header", Operator: model.OpEq, Expected: "test"},
		{Name: "fail1", Target: model.TargetStatus, Operator: model.OpEq, Expected: "404"},
		{Name: "pass3", Target: model.TargetJSONPath, Expression: "$.value", Operator: model.OpEq, Expected: "100"},
	}

	result := runner.Run(response, assertions)

	// サマリー検証
	if result.Summary.TotalCount != 4 {
		t.Errorf("expected total 4, got %d", result.Summary.TotalCount)
	}
	if result.Summary.PassCount != 3 {
		t.Errorf("expected 3 pass, got %d", result.Summary.PassCount)
	}
	if result.Summary.FailCount != 1 {
		t.Errorf("expected 1 fail, got %d", result.Summary.FailCount)
	}
	if result.Summary.SkipCount != 0 {
		t.Errorf("expected 0 skip, got %d", result.Summary.SkipCount)
	}

	// 整合性: PassCount + FailCount + SkipCount = TotalCount
	sum := result.Summary.PassCount + result.Summary.FailCount + result.Summary.SkipCount
	if sum != result.Summary.TotalCount {
		t.Errorf("sum of counts (%d) != total (%d)", sum, result.Summary.TotalCount)
	}
}
