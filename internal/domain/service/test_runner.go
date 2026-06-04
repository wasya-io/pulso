package service

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/service/jsonpath"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// TestRunner はレスポンスに対するテストアサーションを実行するドメインサービス
type TestRunner struct {
	jsonPath *jsonpath.JSONPath
}

// NewTestRunner は新しい TestRunner を生成する
func NewTestRunner() *TestRunner {
	return &TestRunner{
		jsonPath: jsonpath.New(),
	}
}

// AssertionResult は個別のアサーション実行結果を表す
type AssertionResult struct {
	Name     string                  `json:"name"`
	Status   model.AssertionStatus   `json:"status"` // Pass, Fail, Skip
	Expected string                  `json:"expected"`
	Actual   string                  `json:"actual"`
	Error    string                  `json:"error,omitempty"`
}

// TestSummary はテスト結果のサマリーを表す
type TestSummary struct {
	TotalCount int `json:"totalCount"`
	PassCount  int `json:"passCount"`
	FailCount  int `json:"failCount"`
	SkipCount  int `json:"skipCount"`
}

// TestResult はテスト実行の全体結果を表す
type TestResult struct {
	Assertions []AssertionResult `json:"assertions"`
	Summary    TestSummary       `json:"summary"`
}

// Run はレスポンスに対してアサーションを実行する
func (t *TestRunner) Run(response *HTTPResponse, assertions []model.Assertion) TestResult {
	results := make([]AssertionResult, 0, len(assertions))

	// レスポンスボディが JSON としてパース可能かチェック
	var jsonData any
	isJSON := false
	if len(response.Body) > 0 {
		err := json.Unmarshal(response.Body, &jsonData)
		isJSON = (err == nil)
	}

	for _, assertion := range assertions {
		result := t.executeAssertion(response, assertion, isJSON, jsonData)
		results = append(results, result)
	}

	// サマリー集計
	summary := t.calculateSummary(results)

	return TestResult{
		Assertions: results,
		Summary:    summary,
	}
}

// executeAssertion は単一のアサーションを実行する
func (t *TestRunner) executeAssertion(
	response *HTTPResponse,
	assertion model.Assertion,
	isJSON bool,
	jsonData any,
) AssertionResult {
	result := AssertionResult{
		Name:     assertion.Name,
		Expected: assertion.Expected,
	}

	switch assertion.Target {
	case model.TargetStatus:
		result = t.assertStatus(response, assertion)
	case model.TargetHeader:
		result = t.assertHeader(response, assertion)
	case model.TargetJSONPath:
		if !isJSON {
			// 非 JSON レスポンスの場合はスキップ
			result.Status = model.AssertSkip
			result.Error = "response body is not JSON"
		} else {
			result = t.assertJSONPath(jsonData, assertion)
		}
	default:
		result.Status = model.AssertFail
		result.Error = fmt.Sprintf("unknown assertion target: %s", assertion.Target)
	}

	return result
}

// assertStatus はステータスコードのアサーションを実行する
func (t *TestRunner) assertStatus(response *HTTPResponse, assertion model.Assertion) AssertionResult {
	result := AssertionResult{
		Name:     assertion.Name,
		Expected: assertion.Expected,
		Actual:   strconv.Itoa(response.StatusCode),
	}

	// ステータスコードは常に数値比較
	actualValue := float64(response.StatusCode)
	expectedValue, err := strconv.ParseFloat(assertion.Expected, 64)
	if err != nil {
		result.Status = model.AssertFail
		result.Error = fmt.Sprintf("expected value is not a number: %s", assertion.Expected)
		return result
	}

	if t.compare(actualValue, expectedValue, assertion.Operator) {
		result.Status = model.AssertPass
	} else {
		result.Status = model.AssertFail
	}

	return result
}

// assertHeader はヘッダーのアサーションを実行する
func (t *TestRunner) assertHeader(response *HTTPResponse, assertion model.Assertion) AssertionResult {
	result := AssertionResult{
		Name:     assertion.Name,
		Expected: assertion.Expected,
	}

	// ヘッダー名を大文字小文字不区別で検索
	headerName := strings.ToLower(assertion.Expression)
	var actualValue string
	found := false

	for key, value := range response.Headers {
		if strings.ToLower(key) == headerName {
			actualValue = value
			found = true
			break
		}
	}

	if !found {
		result.Status = model.AssertFail
		result.Actual = "<not found>"
		result.Error = fmt.Sprintf("header '%s' not found", assertion.Expression)
		return result
	}

	result.Actual = actualValue

	// 比較演算を実行
	if t.compareValues(actualValue, assertion.Expected, assertion.Operator) {
		result.Status = model.AssertPass
	} else {
		result.Status = model.AssertFail
	}

	return result
}

// assertJSONPath は JSONPath ベースのアサーションを実行する
func (t *TestRunner) assertJSONPath(jsonData any, assertion model.Assertion) AssertionResult {
	result := AssertionResult{
		Name:     assertion.Name,
		Expected: assertion.Expected,
	}

	// JSONPath で値を抽出
	values, err := t.jsonPath.Extract(assertion.Expression, jsonData)
	if err != nil {
		result.Status = model.AssertFail
		result.Actual = "<error>"
		
		// エラーの種類に応じてメッセージを設定
		if appErr, ok := err.(*model.AppError); ok {
			switch appErr.Code {
			case model.ErrJSONPathSyntax:
				result.Error = fmt.Sprintf("JSONPath syntax error: %s", appErr.Message)
			case model.ErrJSONPathNotFound:
				result.Error = fmt.Sprintf("path not found: %s", assertion.Expression)
			default:
				result.Error = appErr.Message
			}
		} else {
			result.Error = err.Error()
		}
		return result
	}

	if len(values) == 0 {
		result.Status = model.AssertFail
		result.Actual = "<not found>"
		result.Error = fmt.Sprintf("path not found: %s", assertion.Expression)
		return result
	}

	// 最初の値を使用
	actualValue := values[0]
	
	// 値を文字列に変換
	actualStr := t.valueToString(actualValue)
	result.Actual = actualStr

	// 比較演算を実行
	if t.compareValues(actualStr, assertion.Expected, assertion.Operator) {
		result.Status = model.AssertPass
	} else {
		result.Status = model.AssertFail
	}

	return result
}

// compareValues は2つの値を指定された演算子で比較する
func (t *TestRunner) compareValues(actual, expected string, operator model.CompareOp) bool {
	switch operator {
	case model.OpEq:
		return actual == expected
	case model.OpNeq:
		return actual != expected
	case model.OpGt, model.OpLt, model.OpGte, model.OpLte:
		// 数値比較演算の場合は数値に変換
		actualNum, err1 := strconv.ParseFloat(actual, 64)
		expectedNum, err2 := strconv.ParseFloat(expected, 64)
		
		// どちらかが数値に変換できない場合は失敗
		if err1 != nil || err2 != nil {
			return false
		}
		
		return t.compare(actualNum, expectedNum, operator)
	default:
		return false
	}
}

// compare は数値の比較を実行する
func (t *TestRunner) compare(actual, expected float64, operator model.CompareOp) bool {
	switch operator {
	case model.OpEq:
		return actual == expected
	case model.OpNeq:
		return actual != expected
	case model.OpGt:
		return actual > expected
	case model.OpLt:
		return actual < expected
	case model.OpGte:
		return actual >= expected
	case model.OpLte:
		return actual <= expected
	default:
		return false
	}
}

// valueToString は any 型の値を文字列に変換する
func (t *TestRunner) valueToString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		// 整数として表現可能な場合は整数形式で返す
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return "null"
	case []any, map[string]any:
		// 配列やオブジェクトは JSON 文字列に変換
		bytes, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		return string(bytes)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// calculateSummary はアサーション結果からサマリーを計算する
func (t *TestRunner) calculateSummary(results []AssertionResult) TestSummary {
	summary := TestSummary{
		TotalCount: len(results),
	}

	for _, result := range results {
		switch result.Status {
		case model.AssertPass:
			summary.PassCount++
		case model.AssertFail:
			summary.FailCount++
		case model.AssertSkip:
			summary.SkipCount++
		}
	}

	return summary
}
