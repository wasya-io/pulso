package service

import (
	"api-client/internal/domain/model"
	"context"
	"time"
)

// CollectionRunner はフォルダ内のリクエストを順番に連続実行するドメインサービス
type CollectionRunner struct {
	engine   *RequestEngine
	resolver *VariableResolver
}

// NewCollectionRunner は新しい CollectionRunner を生成する
func NewCollectionRunner(engine *RequestEngine) *CollectionRunner {
	return &CollectionRunner{
		engine:   engine,
		resolver: NewVariableResolver(),
	}
}

// RunOptions は実行オプション
type RunOptions struct {
	StopOnError bool // エラー発生時に停止するかどうか
}

// RunResult は連続実行の結果
type RunResult struct {
	Entries     []RunEntry `json:"entries"`            // 各リクエストの実行結果
	Summary     RunSummary `json:"summary"`            // 実行サマリー
	CancelledAt *int       `json:"cancelledAt,omitempty"` // キャンセルされた場合のインデックス
}

// RunEntry は個別リクエストの実行結果
type RunEntry struct {
	RequestID   string      `json:"requestId"`             // リクエスト ID
	RequestName string      `json:"requestName"`           // リクエスト名
	Status      RunStatus   `json:"status"`                // 実行ステータス
	StatusCode  int         `json:"statusCode"`            // HTTP ステータスコード（Success の場合のみ）
	Duration    int64       `json:"duration"`              // 応答時間（ミリ秒）
	TestResult  *TestResult `json:"testResult,omitempty"`  // テスト結果
	Error       string      `json:"error,omitempty"`       // エラーメッセージ（Failed の場合のみ）
}

// RunStatus は実行ステータス
type RunStatus string

const (
	RunStatusSuccess RunStatus = "success" // 成功
	RunStatusFailed  RunStatus = "failed"  // 失敗（ネットワークエラーまたはテスト不合格）
	RunStatusSkipped RunStatus = "skipped" // スキップ（Variable 解決失敗またはエラー時停止）
)

// RunSummary は実行結果のサマリー
type RunSummary struct {
	Total         int   `json:"total"`         // 合計実行数
	Success       int   `json:"success"`       // 成功数
	Failed        int   `json:"failed"`        // 失敗数
	Skipped       int   `json:"skipped"`       // スキップ数
	TotalDuration int64 `json:"totalDuration"` // 合計応答時間（ミリ秒）
}

const (
	maxRequestsPerRun = 500 // 一度に実行できる最大リクエスト数
)

// Run はフォルダ内のリクエストをツリー走査順に連続実行する
func (r *CollectionRunner) Run(
	ctx context.Context,
	nodes []model.Node,
	resolveCtx ResolveContext,
	opts RunOptions,
) RunResult {
	result := RunResult{
		Entries:     []RunEntry{},
		Summary:     RunSummary{},
		CancelledAt: nil,
	}

	// リクエストをツリー走査順に収集（深さ優先）
	requests := r.collectRequests(nodes, []map[string]string{})
	
	// 最大件数チェック
	if len(requests) > maxRequestsPerRun {
		// 最大件数を超える場合は最初の maxRequestsPerRun 件のみ実行
		requests = requests[:maxRequestsPerRun]
	}

	// 実行対象がない場合
	if len(requests) == 0 {
		return result
	}

	// 各リクエストを順番に実行
	stopped := false
	for i, reqItem := range requests {
		// キャンセルチェック
		select {
		case <-ctx.Done():
			// キャンセルされた
			idx := i
			result.CancelledAt = &idx
			// 残りのリクエストをスキップとして記録
			for j := i; j < len(requests); j++ {
				result.Entries = append(result.Entries, RunEntry{
					RequestID:   requests[j].Request.ID,
					RequestName: requests[j].Request.Name,
					Status:      RunStatusSkipped,
					Error:       "cancelled by user",
				})
				result.Summary.Skipped++
				result.Summary.Total++
			}
			return result
		default:
			// 継続
		}

		// エラー時停止が有効で、既に停止している場合はスキップ
		if stopped {
			result.Entries = append(result.Entries, RunEntry{
				RequestID:   reqItem.Request.ID,
				RequestName: reqItem.Request.Name,
				Status:      RunStatusSkipped,
				Error:       "stopped due to previous error",
			})
			result.Summary.Skipped++
			result.Summary.Total++
			continue
		}

		// リクエストを実行
		entry := r.executeRequest(ctx, reqItem, resolveCtx)
		result.Entries = append(result.Entries, entry)

		// サマリーを更新
		result.Summary.Total++
		switch entry.Status {
		case RunStatusSuccess:
			result.Summary.Success++
			result.Summary.TotalDuration += entry.Duration
		case RunStatusFailed:
			result.Summary.Failed++
			result.Summary.TotalDuration += entry.Duration
			// エラー時停止オプションが有効な場合は停止
			if opts.StopOnError {
				stopped = true
			}
		case RunStatusSkipped:
			result.Summary.Skipped++
		}
	}

	return result
}

// requestItem はツリー走査で収集されたリクエスト情報
type requestItem struct {
	Request    *model.Request
	FolderVars []map[string]string // Folder スコープ変数（親から子の順）
}

// collectRequests はツリー走査順（深さ優先）でリクエストを収集する
func (r *CollectionRunner) collectRequests(nodes []model.Node, parentFolderVars []map[string]string) []requestItem {
	items := []requestItem{}

	for _, node := range nodes {
		if node.Type == model.NodeTypeRequest && node.Request != nil {
			// リクエストノード
			items = append(items, requestItem{
				Request:    node.Request,
				FolderVars: parentFolderVars,
			})
		} else if node.Type == model.NodeTypeFolder {
			// フォルダノード: Folder 変数を追加して再帰
			folderVarMap := r.variablesToMap(node.Variables)
			newFolderVars := append(parentFolderVars, folderVarMap)
			
			// 子ノードを再帰的に収集
			childItems := r.collectRequests(node.Children, newFolderVars)
			items = append(items, childItems...)
		}
	}

	return items
}

// executeRequest は個別リクエストを実行する
func (r *CollectionRunner) executeRequest(
	ctx context.Context,
	reqItem requestItem,
	baseResolveCtx ResolveContext,
) RunEntry {
	entry := RunEntry{
		RequestID:   reqItem.Request.ID,
		RequestName: reqItem.Request.Name,
	}

	// ResolveContext を構築（Folder 変数と Request 変数を追加）
	resolveCtx := baseResolveCtx
	resolveCtx.FolderVars = reqItem.FolderVars
	resolveCtx.RequestVars = r.variablesToMap(reqItem.Request.Variables)

	// 実行開始時刻を記録
	startTime := time.Now()

	// リクエストを送信
	input := SendRequestInput{
		Request:    reqItem.Request,
		ResolveCtx: resolveCtx,
	}

	output := r.engine.Send(ctx, input)

	// 応答時間を計算
	duration := time.Since(startTime).Milliseconds()
	entry.Duration = duration

	if output.Error != nil {
		// エラー発生
		entry.Status = RunStatusFailed
		entry.Error = output.Error.Message

		// Variable 解決失敗の場合はスキップとする
		if output.Error.Code == model.ErrVariableUndefined ||
			output.Error.Code == model.ErrCircularReference ||
			output.Error.Code == model.ErrUnclosedPlaceholder {
			entry.Status = RunStatusSkipped
		}

		return entry
	}

	// 成功
	entry.Status = RunStatusSuccess
	entry.StatusCode = output.Response.StatusCode
	entry.TestResult = output.TestResult

	// テスト結果が不合格の場合は失敗とする
	if output.TestResult != nil && output.TestResult.Summary.FailCount > 0 {
		entry.Status = RunStatusFailed
	}

	return entry
}

// variablesToMap は Variable スライスを map に変換する
func (r *CollectionRunner) variablesToMap(variables []model.Variable) map[string]string {
	varMap := make(map[string]string)
	for _, v := range variables {
		varMap[v.Key] = v.Value
	}
	return varMap
}
