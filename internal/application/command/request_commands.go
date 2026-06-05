package command

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"api-client/internal/domain/service"
	"api-client/internal/pkg/uuid"
	"context"
	"time"
)

// RequestCommands はリクエスト関連のコマンドを提供する
type RequestCommands struct {
	requestEngine  *service.RequestEngine
	historyRepo    repository.HistoryCommandRepository
	collectionRepo repository.CollectionQueryRepository
	environmentRepo repository.EnvironmentQueryRepository
	secretRepo     repository.SecretQueryRepository
}

// NewRequestCommands は新しい RequestCommands を生成する
func NewRequestCommands(
	requestEngine *service.RequestEngine,
	historyRepo repository.HistoryCommandRepository,
	collectionRepo repository.CollectionQueryRepository,
	environmentRepo repository.EnvironmentQueryRepository,
	secretRepo repository.SecretQueryRepository,
) *RequestCommands {
	return &RequestCommands{
		requestEngine:   requestEngine,
		historyRepo:     historyRepo,
		collectionRepo:  collectionRepo,
		environmentRepo: environmentRepo,
		secretRepo:      secretRepo,
	}
}

// SendRequestInput は SendRequest の入力パラメータ
type SendRequestInput struct {
	CollectionID string          `json:"collectionId"`
	NodeID       string          `json:"nodeId"`
	Request      *model.Request  `json:"request"`
}

// SendRequestOutput は SendRequest の出力
type SendRequestOutput struct {
	Response      *service.HTTPResponse         `json:"response"`
	TestResult    *service.TestResult           `json:"testResult"`
	Extractions   []service.ExtractionResult    `json:"extractions"`
	PreReqResults []service.PreReqResult        `json:"preReqResults"`
	HistoryID     string                        `json:"historyId"`
	Error         *model.AppError               `json:"error,omitempty"`
}

// SendRequest はリクエストを送信し、履歴に保存する
func (c *RequestCommands) SendRequest(ctx context.Context, input SendRequestInput) SendRequestOutput {
	// CollectionID と NodeID が空の場合はクイックリクエストとして処理
	var resolveCtx service.ResolveContext
	var err *model.AppError

	if input.CollectionID == "" && input.NodeID == "" {
		// クイックリクエスト: 空の ResolveContext を使用
		resolveCtx = service.ResolveContext{
			EnvironmentVars: make(map[string]string),
			CollectionVars:  make(map[string]string),
			FolderVars:      []map[string]string{},
			RequestVars:     make(map[string]string),
			RuntimeVars:     make(map[string]string),
		}
	} else {
		// コレクション内のリクエスト: ResolveContext を構築
		resolveCtx, err = c.buildResolveContext(ctx, input.CollectionID, input.NodeID)
		if err != nil {
			return SendRequestOutput{
				Error: err,
			}
		}
	}

	// リクエストを送信
	engineInput := service.SendRequestInput{
		Request:    input.Request,
		ResolveCtx: resolveCtx,
	}

	result := c.requestEngine.Send(ctx, engineInput)

	output := SendRequestOutput{
		Response:      result.Response,
		TestResult:    result.TestResult,
		Extractions:   result.Extractions,
		PreReqResults: result.PreReqResults,
		Error:         result.Error,
	}

	// エラーがない場合のみ履歴に保存
	if result.Error == nil && result.Response != nil {
		historyID, historyErr := c.saveHistory(ctx, input.Request, result)
		if historyErr != nil {
			// 履歴保存エラーは警告として扱い、リクエスト自体の成功は維持
			// TODO: ログに記録
		} else {
			output.HistoryID = historyID
		}
	}

	return output
}

// buildResolveContext は ResolveContext を構築する
func (c *RequestCommands) buildResolveContext(ctx context.Context, collectionID string, nodeID string) (service.ResolveContext, *model.AppError) {
	resolveCtx := service.ResolveContext{
		EnvironmentVars: make(map[string]string),
		CollectionVars:  make(map[string]string),
		FolderVars:      []map[string]string{},
		RequestVars:     make(map[string]string),
		RuntimeVars:     make(map[string]string),
	}

	// 1. アクティブな環境変数を取得
	activeEnv, err := c.environmentRepo.GetActiveEnvironment(ctx)
	if err == nil && activeEnv != nil {
		// 環境変数を追加
		for _, v := range activeEnv.Variables {
			if !v.IsSecret {
				resolveCtx.EnvironmentVars[v.Key] = v.Value
			} else {
				// Secret 変数は SQLite から取得
				secretValue, secretErr := c.secretRepo.GetSecret(ctx, activeEnv.ID, v.Key)
				if secretErr == nil {
					resolveCtx.EnvironmentVars[v.Key] = secretValue
				}
			}
		}
	}

	// 2. コレクション変数を取得
	collection, collErr := c.collectionRepo.FindByID(ctx, collectionID)
	if collErr != nil {
		return resolveCtx, model.NewAppError(
			model.ErrNodeNotFound,
			"collection not found",
			map[string]string{"collectionId": collectionID},
		)
	}

	for _, v := range collection.Variables {
		resolveCtx.CollectionVars[v.Key] = v.Value
	}

	// 3. フォルダ変数とリクエスト変数を取得
	// ノードのパスを辿ってフォルダ変数を収集
	node, folderVars := c.findNodeAndFolderVars(collection.RootNodes, nodeID, []map[string]string{})
	if node == nil {
		return resolveCtx, model.NewAppError(
			model.ErrNodeNotFound,
			"node not found",
			map[string]string{"nodeId": nodeID},
		)
	}

	resolveCtx.FolderVars = folderVars

	// 4. リクエスト変数を取得
	if node.Type == model.NodeTypeRequest && node.Request != nil {
		for _, v := range node.Request.Variables {
			resolveCtx.RequestVars[v.Key] = v.Value
		}
	}

	return resolveCtx, nil
}

// findNodeAndFolderVars はノードを検索し、その経路上のフォルダ変数を収集する
func (c *RequestCommands) findNodeAndFolderVars(nodes []model.Node, nodeID string, folderVars []map[string]string) (*model.Node, []map[string]string) {
	for i := range nodes {
		if nodes[i].ID == nodeID {
			return &nodes[i], folderVars
		}

		// フォルダの場合、子ノードを再帰的に検索
		if nodes[i].Type == model.NodeTypeFolder {
			// 現在のフォルダの変数を追加
			currentFolderVars := make(map[string]string)
			for _, v := range nodes[i].Variables {
				currentFolderVars[v.Key] = v.Value
			}
			newFolderVars := append(folderVars, currentFolderVars)

			if found, vars := c.findNodeAndFolderVars(nodes[i].Children, nodeID, newFolderVars); found != nil {
				return found, vars
			}
		}
	}

	return nil, folderVars
}

// saveHistory は履歴を保存する
func (c *RequestCommands) saveHistory(ctx context.Context, req *model.Request, result service.SendRequestOutput) (string, error) {
	// 履歴 ID を生成
	historyID, err := uuid.New()
	if err != nil {
		return "", err
	}

	// リクエスト情報を構築
	historyReq := model.HistoryRequest{
		Method:  req.Method,
		URL:     req.URL,
		Headers: req.Headers,
		Body:    "",
	}

	if req.Body != nil {
		historyReq.Body = req.Body.Content
	}

	// レスポンス情報を構築
	historyRes := model.HistoryResponse{
		StatusCode: result.Response.StatusCode,
		Headers:    []model.KeyValue{},
		Body:       string(result.Response.Body),
		DurationMs: result.Response.DurationMs,
	}

	// レスポンスヘッダーを変換
	for k, v := range result.Response.Headers {
		historyRes.Headers = append(historyRes.Headers, model.KeyValue{
			Key:     k,
			Value:   v,
			Enabled: true,
		})
	}

	// テスト結果を変換
	var testResult *model.TestResult
	if result.TestResult != nil {
		testResult = &model.TestResult{
			Assertions: []model.AssertionResult{},
			Summary: model.TestSummary{
				TotalCount: result.TestResult.Summary.TotalCount,
				PassCount:  result.TestResult.Summary.PassCount,
				FailCount:  result.TestResult.Summary.FailCount,
				SkipCount:  result.TestResult.Summary.SkipCount,
			},
		}

		for _, a := range result.TestResult.Assertions {
			testResult.Assertions = append(testResult.Assertions, model.AssertionResult{
				Name:     a.Name,
				Status:   model.AssertionStatus(a.Status),
				Expected: a.Expected,
				Actual:   a.Actual,
				Error:    a.Error,
			})
		}
	}

	// 履歴エントリを作成
	entry := &model.HistoryEntry{
		ID:         historyID,
		Request:    historyReq,
		Response:   historyRes,
		TestResult: testResult,
		Timestamp:  time.Now(),
	}

	// 履歴を保存
	if err := c.historyRepo.Save(ctx, entry); err != nil {
		return "", err
	}

	// 履歴の上限チェック（10,000件）
	if err := c.historyRepo.DeleteOldest(ctx, 10000); err != nil {
		// エラーは無視（保存自体は成功しているため）
	}

	return historyID, nil
}

// RequestResolver は RequestEngine が必要とする RequestResolver インターフェースの実装
type RequestResolver struct {
	collectionRepo repository.CollectionQueryRepository
}

// NewRequestResolver は新しい RequestResolver を生成する
func NewRequestResolver(collectionRepo repository.CollectionQueryRepository) *RequestResolver {
	return &RequestResolver{
		collectionRepo: collectionRepo,
	}
}

// ResolveRequest はプリリクエスト参照を Request に解決する
func (r *RequestResolver) ResolveRequest(ctx context.Context, collectionID string, nodeID string) (*model.Request, *model.AppError) {
	// コレクションを取得
	collection, err := r.collectionRepo.FindByID(ctx, collectionID)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrRefNotFound,
			"collection not found",
			map[string]string{"collectionId": collectionID},
		)
	}

	// ノードを検索
	node := r.findNode(collection.RootNodes, nodeID)
	if node == nil {
		return nil, model.NewAppError(
			model.ErrRefNotFound,
			"node not found",
			map[string]string{"nodeId": nodeID},
		)
	}

	// ノードがリクエストでない場合はエラー
	if node.Type != model.NodeTypeRequest || node.Request == nil {
		return nil, model.NewAppError(
			model.ErrRefNotFound,
			"node is not a request",
			map[string]string{"nodeId": nodeID},
		)
	}

	return node.Request, nil
}

// findNode はツリーからノードを検索する
func (r *RequestResolver) findNode(nodes []model.Node, nodeID string) *model.Node {
	for i := range nodes {
		if nodes[i].ID == nodeID {
			return &nodes[i]
		}

		if nodes[i].Type == model.NodeTypeFolder && len(nodes[i].Children) > 0 {
			if found := r.findNode(nodes[i].Children, nodeID); found != nil {
				return found
			}
		}
	}

	return nil
}

// GenerateCurlInput は GenerateCurl の入力パラメータ
type GenerateCurlInput struct {
	CollectionID string         `json:"collectionId"`
	NodeID       string         `json:"nodeId"`
	Request      *model.Request `json:"request"`
}

// GenerateCurlOutput は GenerateCurl の出力
type GenerateCurlOutput struct {
	CurlCommand string          `json:"curlCommand"`
	Error       *model.AppError `json:"error,omitempty"`
}

// GenerateCurl は curl コマンドを生成する
func (c *RequestCommands) GenerateCurl(ctx context.Context, input GenerateCurlInput) GenerateCurlOutput {
	// ResolveContext を構築
	resolveCtx, err := c.buildResolveContext(ctx, input.CollectionID, input.NodeID)
	if err != nil {
		return GenerateCurlOutput{
			Error: err,
		}
	}

	// curl コマンドを生成
	curlCmd, genErr := service.GenerateCurl(input.Request, resolveCtx)
	if genErr != nil {
		if appErr, ok := genErr.(*model.AppError); ok {
			return GenerateCurlOutput{
				Error: appErr,
			}
		}
		return GenerateCurlOutput{
			Error: model.NewAppError(
				model.ErrLimitExceeded,
				"failed to generate curl command",
				genErr,
			),
		}
	}

	return GenerateCurlOutput{
		CurlCommand: curlCmd,
	}
}
