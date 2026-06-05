package service

import (
	"api-client/internal/domain/model"
	"context"
	"testing"
	"time"
)

// Feature: api-client-core, Property 23: CollectionRunner のツリー走査順実行
// **Validates: Requirements 9.1, 9.6**
//
// 任意のツリー構造のフォルダ（サブフォルダを含む）に対して、
// CollectionRunner は深さ優先走査順（ツリー表示順）でリクエストを実行する。
func TestProperty23_CollectionRunner_TreeTraversalOrder(t *testing.T) {
	tests := []struct {
		name     string
		nodes    []model.Node
		expected []string // リクエスト ID の期待される順序
	}{
		{
			name: "単一フォルダ内の複数リクエスト",
			nodes: []model.Node{
				{
					ID:   "folder1",
					Name: "Folder 1",
					Type: model.NodeTypeFolder,
					Children: []model.Node{
						{
							ID:   "req1",
							Name: "Request 1",
							Type: model.NodeTypeRequest,
							Request: &model.Request{
								ID:     "req1",
								Name:   "Request 1",
								Method: model.MethodGET,
								URL:    "http://example.com/1",
							},
						},
						{
							ID:   "req2",
							Name: "Request 2",
							Type: model.NodeTypeRequest,
							Request: &model.Request{
								ID:     "req2",
								Name:   "Request 2",
								Method: model.MethodGET,
								URL:    "http://example.com/2",
							},
						},
						{
							ID:   "req3",
							Name: "Request 3",
							Type: model.NodeTypeRequest,
							Request: &model.Request{
								ID:     "req3",
								Name:   "Request 3",
								Method: model.MethodGET,
								URL:    "http://example.com/3",
							},
						},
					},
				},
			},
			expected: []string{"req1", "req2", "req3"},
		},
		{
			name: "ネストされたフォルダ構造",
			nodes: []model.Node{
				{
					ID:   "folder1",
					Name: "Folder 1",
					Type: model.NodeTypeFolder,
					Children: []model.Node{
						{
							ID:   "req1",
							Name: "Request 1",
							Type: model.NodeTypeRequest,
							Request: &model.Request{
								ID:     "req1",
								Name:   "Request 1",
								Method: model.MethodGET,
								URL:    "http://example.com/1",
							},
						},
						{
							ID:   "folder2",
							Name: "Folder 2",
							Type: model.NodeTypeFolder,
							Children: []model.Node{
								{
									ID:   "req2",
									Name: "Request 2",
									Type: model.NodeTypeRequest,
									Request: &model.Request{
										ID:     "req2",
										Name:   "Request 2",
										Method: model.MethodGET,
										URL:    "http://example.com/2",
									},
								},
								{
									ID:   "req3",
									Name: "Request 3",
									Type: model.NodeTypeRequest,
									Request: &model.Request{
										ID:     "req3",
										Name:   "Request 3",
										Method: model.MethodGET,
										URL:    "http://example.com/3",
									},
								},
							},
						},
						{
							ID:   "req4",
							Name: "Request 4",
							Type: model.NodeTypeRequest,
							Request: &model.Request{
								ID:     "req4",
								Name:   "Request 4",
								Method: model.MethodGET,
								URL:    "http://example.com/4",
							},
						},
					},
				},
			},
			expected: []string{"req1", "req2", "req3", "req4"},
		},
		{
			name: "複数のトップレベルフォルダ",
			nodes: []model.Node{
				{
					ID:   "folder1",
					Name: "Folder 1",
					Type: model.NodeTypeFolder,
					Children: []model.Node{
						{
							ID:   "req1",
							Name: "Request 1",
							Type: model.NodeTypeRequest,
							Request: &model.Request{
								ID:     "req1",
								Name:   "Request 1",
								Method: model.MethodGET,
								URL:    "http://example.com/1",
							},
						},
					},
				},
				{
					ID:   "folder2",
					Name: "Folder 2",
					Type: model.NodeTypeFolder,
					Children: []model.Node{
						{
							ID:   "req2",
							Name: "Request 2",
							Type: model.NodeTypeRequest,
							Request: &model.Request{
								ID:     "req2",
								Name:   "Request 2",
								Method: model.MethodGET,
								URL:    "http://example.com/2",
							},
						},
					},
				},
			},
			expected: []string{"req1", "req2"},
		},
		{
			name: "ルートレベルのリクエスト",
			nodes: []model.Node{
				{
					ID:   "req1",
					Name: "Request 1",
					Type: model.NodeTypeRequest,
					Request: &model.Request{
						ID:     "req1",
						Name:   "Request 1",
						Method: model.MethodGET,
						URL:    "http://example.com/1",
					},
				},
				{
					ID:   "req2",
					Name: "Request 2",
					Type: model.NodeTypeRequest,
					Request: &model.Request{
						ID:     "req2",
						Name:   "Request 2",
						Method: model.MethodGET,
						URL:    "http://example.com/2",
					},
				},
			},
			expected: []string{"req1", "req2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// モック HTTP クライアントを使用
			mockClient := &MockHTTPClient{
				DoFunc: func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
					return &HTTPResponse{
						StatusCode: 200,
						Headers:    map[string]string{},
						Body:       []byte("{}"),
						DurationMs: 100,
					}, nil
				},
			}

			engine := NewRequestEngine(mockClient, nil)
			runner := NewCollectionRunner(engine)

			ctx := context.Background()
			resolveCtx := ResolveContext{
				EnvironmentVars: map[string]string{},
				CollectionVars:  map[string]string{},
				RequestVars:     map[string]string{},
			}

			result := runner.Run(ctx, tt.nodes, resolveCtx, RunOptions{StopOnError: false})

			// 実行順序を検証
			if len(result.Entries) != len(tt.expected) {
				t.Errorf("expected %d entries, got %d", len(tt.expected), len(result.Entries))
			}

			for i, expected := range tt.expected {
				if i >= len(result.Entries) {
					break
				}
				if result.Entries[i].RequestID != expected {
					t.Errorf("entry[%d]: expected request ID %s, got %s", i, expected, result.Entries[i].RequestID)
				}
			}
		})
	}
}

// Feature: api-client-core, Property 24: CollectionRunner のサマリー整合性
// **Validates: Requirements 9.3**
//
// 任意の実行結果リストに対して、Success + Failed + Skipped は合計実行数と等しく、
// TotalDuration は各リクエストの応答時間の合計以上である。
func TestProperty24_CollectionRunner_SummaryConsistency(t *testing.T) {
	tests := []struct {
		name           string
		nodes          []model.Node
		mockResponses  []*HTTPResponse
		mockErrors     []*model.AppError
		expectedStatus []RunStatus
	}{
		{
			name: "全てのリクエストが成功",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
			},
			mockResponses: []*HTTPResponse{
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 100},
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 150},
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 200},
			},
			mockErrors:     []*model.AppError{nil, nil, nil},
			expectedStatus: []RunStatus{RunStatusSuccess, RunStatusSuccess, RunStatusSuccess},
		},
		{
			name: "一部のリクエストが失敗",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
			},
			mockResponses: []*HTTPResponse{
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 100},
				nil,
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 200},
			},
			mockErrors: []*model.AppError{
				nil,
				model.NewAppError(model.ErrTimeout, "timeout", nil),
				nil,
			},
			expectedStatus: []RunStatus{RunStatusSuccess, RunStatusFailed, RunStatusSuccess},
		},
		{
			name: "Variable 解決失敗によるスキップ",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/{{undefined_var}}"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
			},
			mockResponses: []*HTTPResponse{
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 100},
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 150},
				{StatusCode: 200, Headers: map[string]string{}, Body: []byte("{}"), DurationMs: 200},
			},
			mockErrors: []*model.AppError{
				nil,
				nil,
				nil,
			},
			expectedStatus: []RunStatus{RunStatusSuccess, RunStatusSkipped, RunStatusSuccess},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// モック HTTP クライアントを使用
			callCount := 0
			mockClient := &MockHTTPClientWithSequence{
				responses: tt.mockResponses,
				errors:    tt.mockErrors,
				callCount: &callCount,
			}

			engine := NewRequestEngine(mockClient, nil)
			runner := NewCollectionRunner(engine)

			ctx := context.Background()
			resolveCtx := ResolveContext{
				EnvironmentVars: map[string]string{},
				CollectionVars:  map[string]string{},
				RequestVars:     map[string]string{},
			}

			result := runner.Run(ctx, tt.nodes, resolveCtx, RunOptions{StopOnError: false})

			// サマリーの整合性を検証
			totalCount := result.Summary.Success + result.Summary.Failed + result.Summary.Skipped
			if totalCount != result.Summary.Total {
				t.Errorf("summary inconsistency: Success(%d) + Failed(%d) + Skipped(%d) = %d, expected Total = %d",
					result.Summary.Success, result.Summary.Failed, result.Summary.Skipped, totalCount, result.Summary.Total)
			}

			if result.Summary.Total != len(tt.nodes) {
				t.Errorf("expected Total = %d, got %d", len(tt.nodes), result.Summary.Total)
			}

			// TotalDuration の検証（各リクエストの Duration の合計以上であること）
			sumDuration := int64(0)
			for _, entry := range result.Entries {
				sumDuration += entry.Duration
			}
			if result.Summary.TotalDuration < sumDuration {
				t.Errorf("TotalDuration (%d) is less than sum of entry durations (%d)", result.Summary.TotalDuration, sumDuration)
			}

			// 各エントリのステータスを検証
			for i, expectedStatus := range tt.expectedStatus {
				if i >= len(result.Entries) {
					break
				}
				if result.Entries[i].Status != expectedStatus {
					t.Errorf("entry[%d]: expected status %s, got %s", i, expectedStatus, result.Entries[i].Status)
				}
			}
		})
	}
}

// Feature: api-client-core, Property 25: CollectionRunner のデフォルト継続動作
// **Validates: Requirements 9.4, 9.9**
//
// 任意のリクエストリスト中の任意の位置でリクエストが失敗した場合、
// StopOnError=false（デフォルト）では後続の全リクエストが実行される。
func TestProperty25_CollectionRunner_DefaultContinueOnError(t *testing.T) {
	tests := []struct {
		name          string
		nodes         []model.Node
		failAtIndex   int // 失敗させるリクエストのインデックス
		expectedTotal int // 実行されるべきリクエストの総数
	}{
		{
			name: "最初のリクエストが失敗",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
			},
			failAtIndex:   0,
			expectedTotal: 3,
		},
		{
			name: "中間のリクエストが失敗",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
				createRequestNode("req4", "Request 4", "http://example.com/4"),
			},
			failAtIndex:   2,
			expectedTotal: 4,
		},
		{
			name: "最後のリクエストが失敗",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
			},
			failAtIndex:   2,
			expectedTotal: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// モック HTTP クライアントを使用
			callCount := 0
			mockClient := &MockHTTPClientWithFailure{
				failAtIndex: tt.failAtIndex,
				callCount:   &callCount,
			}

			engine := NewRequestEngine(mockClient, nil)
			runner := NewCollectionRunner(engine)

			ctx := context.Background()
			resolveCtx := ResolveContext{
				EnvironmentVars: map[string]string{},
				CollectionVars:  map[string]string{},
				RequestVars:     map[string]string{},
			}

			result := runner.Run(ctx, tt.nodes, resolveCtx, RunOptions{StopOnError: false})

			// 全てのリクエストが実行されたことを検証
			if result.Summary.Total != tt.expectedTotal {
				t.Errorf("expected Total = %d, got %d", tt.expectedTotal, result.Summary.Total)
			}

			// 失敗したリクエストが1つあることを検証
			if result.Summary.Failed != 1 {
				t.Errorf("expected Failed = 1, got %d", result.Summary.Failed)
			}

			// 成功したリクエストが expectedTotal - 1 であることを検証
			if result.Summary.Success != tt.expectedTotal-1 {
				t.Errorf("expected Success = %d, got %d", tt.expectedTotal-1, result.Summary.Success)
			}
		})
	}
}

// Feature: api-client-core, Property 26: CollectionRunner のエラー時停止動作
// **Validates: Requirements 9.5**
//
// 任意のリクエストリスト中の任意の位置でリクエストが失敗し StopOnError=true の場合、
// 失敗位置以降のリクエストは全てスキップとして記録される。
func TestProperty26_CollectionRunner_StopOnError(t *testing.T) {
	tests := []struct {
		name            string
		nodes           []model.Node
		failAtIndex     int // 失敗させるリクエストのインデックス
		expectedSuccess int // 成功するべきリクエスト数
		expectedFailed  int // 失敗するべきリクエスト数
		expectedSkipped int // スキップされるべきリクエスト数
	}{
		{
			name: "最初のリクエストが失敗",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
			},
			failAtIndex:     0,
			expectedSuccess: 0,
			expectedFailed:  1,
			expectedSkipped: 2,
		},
		{
			name: "中間のリクエストが失敗",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
				createRequestNode("req4", "Request 4", "http://example.com/4"),
			},
			failAtIndex:     1,
			expectedSuccess: 1,
			expectedFailed:  1,
			expectedSkipped: 2,
		},
		{
			name: "最後のリクエストが失敗",
			nodes: []model.Node{
				createRequestNode("req1", "Request 1", "http://example.com/1"),
				createRequestNode("req2", "Request 2", "http://example.com/2"),
				createRequestNode("req3", "Request 3", "http://example.com/3"),
			},
			failAtIndex:     2,
			expectedSuccess: 2,
			expectedFailed:  1,
			expectedSkipped: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// モック HTTP クライアントを使用
			callCount := 0
			mockClient := &MockHTTPClientWithFailure{
				failAtIndex: tt.failAtIndex,
				callCount:   &callCount,
			}

			engine := NewRequestEngine(mockClient, nil)
			runner := NewCollectionRunner(engine)

			ctx := context.Background()
			resolveCtx := ResolveContext{
				EnvironmentVars: map[string]string{},
				CollectionVars:  map[string]string{},
				RequestVars:     map[string]string{},
			}

			result := runner.Run(ctx, tt.nodes, resolveCtx, RunOptions{StopOnError: true})

			// サマリーを検証
			if result.Summary.Success != tt.expectedSuccess {
				t.Errorf("expected Success = %d, got %d", tt.expectedSuccess, result.Summary.Success)
			}
			if result.Summary.Failed != tt.expectedFailed {
				t.Errorf("expected Failed = %d, got %d", tt.expectedFailed, result.Summary.Failed)
			}
			if result.Summary.Skipped != tt.expectedSkipped {
				t.Errorf("expected Skipped = %d, got %d", tt.expectedSkipped, result.Summary.Skipped)
			}

			// 失敗以降のエントリが全てスキップされていることを検証
			for i := tt.failAtIndex + 1; i < len(result.Entries); i++ {
				if result.Entries[i].Status != RunStatusSkipped {
					t.Errorf("entry[%d]: expected status Skipped, got %s", i, result.Entries[i].Status)
				}
			}
		})
	}
}

// ユニットテスト: キャンセル処理
func TestCollectionRunner_ContextCancellation(t *testing.T) {
	nodes := []model.Node{
		createRequestNode("req1", "Request 1", "http://example.com/1"),
		createRequestNode("req2", "Request 2", "http://example.com/2"),
		createRequestNode("req3", "Request 3", "http://example.com/3"),
	}

	// モック HTTP クライアント（遅延あり）
	mockClient := &MockHTTPClientWithDelay{
		delayMs: 100,
	}

	engine := NewRequestEngine(mockClient, nil)
	runner := NewCollectionRunner(engine)

	// 短いタイムアウトの Context を作成
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	resolveCtx := ResolveContext{
		EnvironmentVars: map[string]string{},
		CollectionVars:  map[string]string{},
		RequestVars:     map[string]string{},
	}

	result := runner.Run(ctx, nodes, resolveCtx, RunOptions{StopOnError: false})

	// キャンセルされたことを検証
	if result.CancelledAt == nil {
		t.Error("expected CancelledAt to be set, but it was nil")
	}

	// スキップされたエントリがあることを検証
	if result.Summary.Skipped == 0 {
		t.Errorf("expected some entries to be skipped, but Skipped = 0")
	}
}

// ユニットテスト: 空のノードリスト
func TestCollectionRunner_EmptyNodes(t *testing.T) {
	mockClient := &MockHTTPClient{
		DoFunc: func(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
			return &HTTPResponse{
				StatusCode: 200,
				Headers:    map[string]string{},
				Body:       []byte("{}"),
				DurationMs: 100,
			}, nil
		},
	}

	engine := NewRequestEngine(mockClient, nil)
	runner := NewCollectionRunner(engine)

	ctx := context.Background()
	resolveCtx := ResolveContext{
		EnvironmentVars: map[string]string{},
		CollectionVars:  map[string]string{},
		RequestVars:     map[string]string{},
	}

	result := runner.Run(ctx, []model.Node{}, resolveCtx, RunOptions{StopOnError: false})

	if result.Summary.Total != 0 {
		t.Errorf("expected Total = 0, got %d", result.Summary.Total)
	}
	if len(result.Entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(result.Entries))
	}
}

// ユニットテスト: Folder 変数のスコープ
func TestCollectionRunner_FolderVariableScope(t *testing.T) {
	nodes := []model.Node{
		{
			ID:   "folder1",
			Name: "Folder 1",
			Type: model.NodeTypeFolder,
			Variables: []model.Variable{
				{Key: "folder_var", Value: "folder1_value", IsSecret: false, Scope: model.ScopeFolder},
			},
			Children: []model.Node{
				{
					ID:   "req1",
					Name: "Request 1",
					Type: model.NodeTypeRequest,
					Request: &model.Request{
						ID:     "req1",
						Name:   "Request 1",
						Method: model.MethodGET,
						URL:    "http://example.com/{{folder_var}}",
					},
				},
			},
		},
	}

	// URL を記録するモック HTTP クライアント
	var capturedURL string
	mockClient := &MockHTTPClientWithURLCapture{
		capturedURL: &capturedURL,
	}

	engine := NewRequestEngine(mockClient, nil)
	runner := NewCollectionRunner(engine)

	ctx := context.Background()
	resolveCtx := ResolveContext{
		EnvironmentVars: map[string]string{},
		CollectionVars:  map[string]string{},
		RequestVars:     map[string]string{},
	}

	result := runner.Run(ctx, nodes, resolveCtx, RunOptions{StopOnError: false})

	if result.Summary.Total != 1 {
		t.Errorf("expected Total = 1, got %d", result.Summary.Total)
	}

	if result.Entries[0].Status != RunStatusSuccess {
		t.Errorf("expected status Success, got %s (error: %s)", result.Entries[0].Status, result.Entries[0].Error)
	}

	// URL が正しく解決されたことを検証
	if capturedURL != "http://example.com/folder1_value" {
		t.Errorf("expected URL http://example.com/folder1_value, got %s", capturedURL)
	}
}

// ヘルパー関数: リクエストノードを作成
func createRequestNode(id, name, url string) model.Node {
	return model.Node{
		ID:   id,
		Name: name,
		Type: model.NodeTypeRequest,
		Request: &model.Request{
			ID:     id,
			Name:   name,
			Method: model.MethodGET,
			URL:    url,
		},
	}
}

// モック HTTP クライアント（シーケンス）
type MockHTTPClientWithSequence struct {
	responses []*HTTPResponse
	errors    []*model.AppError
	callCount *int
}

func (m *MockHTTPClientWithSequence) Do(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
	idx := *m.callCount
	*m.callCount++

	if idx >= len(m.responses) {
		return nil, model.NewAppError(model.ErrTimeout, "unexpected call", nil)
	}

	if m.errors[idx] != nil {
		return nil, m.errors[idx]
	}

	return m.responses[idx], nil
}

// モック HTTP クライアント（指定位置で失敗）
type MockHTTPClientWithFailure struct {
	failAtIndex int
	callCount   *int
}

func (m *MockHTTPClientWithFailure) Do(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
	idx := *m.callCount
	*m.callCount++

	if idx == m.failAtIndex {
		return nil, model.NewAppError(model.ErrTimeout, "timeout", nil)
	}

	return &HTTPResponse{
		StatusCode: 200,
		Headers:    map[string]string{},
		Body:       []byte("{}"),
		DurationMs: 100,
	}, nil
}

// モック HTTP クライアント（遅延あり）
type MockHTTPClientWithDelay struct {
	delayMs int64
}

func (m *MockHTTPClientWithDelay) Do(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(time.Duration(m.delayMs) * time.Millisecond):
		return &HTTPResponse{
			StatusCode: 200,
			Headers:    map[string]string{},
			Body:       []byte("{}"),
			DurationMs: m.delayMs,
		}, nil
	}
}

// モック HTTP クライアント（URL キャプチャ）
type MockHTTPClientWithURLCapture struct {
	capturedURL *string
}

func (m *MockHTTPClientWithURLCapture) Do(ctx context.Context, req *HTTPRequest) (*HTTPResponse, error) {
	*m.capturedURL = req.URL
	return &HTTPResponse{
		StatusCode: 200,
		Headers:    map[string]string{},
		Body:       []byte("{}"),
		DurationMs: 100,
	}, nil
}
