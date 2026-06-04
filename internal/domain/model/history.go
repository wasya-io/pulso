package model

import "time"

// HistoryEntry はリクエストとレスポンスの履歴を表す
type HistoryEntry struct {
	ID         string          `json:"id"` // UUID v4
	Request    HistoryRequest  `json:"request"`
	Response   HistoryResponse `json:"response"`
	TestResult *TestResult     `json:"testResult"`
	Timestamp  time.Time       `json:"timestamp"`
}

// HistoryRequest は履歴に記録されたリクエスト情報
type HistoryRequest struct {
	Method  HTTPMethod `json:"method"`
	URL     string     `json:"url"`
	Headers []KeyValue `json:"headers"`
	Body    string     `json:"body"`
}

// HistoryResponse は履歴に記録されたレスポンス情報
type HistoryResponse struct {
	StatusCode int        `json:"statusCode"`
	Headers    []KeyValue `json:"headers"`
	Body       string     `json:"body"`
	DurationMs int64      `json:"durationMs"`
}

// HistorySummary は履歴一覧表示用のサマリー情報
type HistorySummary struct {
	ID          string     `json:"id"`
	Method      HTTPMethod `json:"method"`
	URL         string     `json:"url"`
	StatusCode  int        `json:"statusCode"`
	DurationMs  int64      `json:"durationMs"`
	Timestamp   time.Time  `json:"timestamp"`
	TestSummary string     `json:"testSummary"` // e.g. "3/5"
}

// TestResult はテスト実行結果を表す
type TestResult struct {
	Assertions []AssertionResult `json:"assertions"`
	Summary    TestSummary       `json:"summary"`
}

// AssertionResult は個別のアサーション実行結果
type AssertionResult struct {
	Name     string          `json:"name"`
	Status   AssertionStatus `json:"status"` // Pass, Fail, Skip
	Expected string          `json:"expected"`
	Actual   string          `json:"actual"`
	Error    string          `json:"error"`
}

// TestSummary はテスト結果のサマリー
type TestSummary struct {
	TotalCount int `json:"totalCount"`
	PassCount  int `json:"passCount"`
	FailCount  int `json:"failCount"`
	SkipCount  int `json:"skipCount"`
}
