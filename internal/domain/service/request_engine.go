package service

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/service/jsonpath"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
)

// RequestEngine は HTTP リクエストの送信とレスポンスの受信を担うドメインサービス
type RequestEngine struct {
	httpClient      HTTPClient
	resolver        *VariableResolver
	testRunner      *TestRunner
	jsonPath        *jsonpath.JSONPath
	requestResolver RequestResolver // プリリクエスト参照を解決するためのインターフェース
}

// RequestResolver はプリリクエスト参照を Request に解決するためのインターフェース
type RequestResolver interface {
	ResolveRequest(ctx context.Context, collectionID string, nodeID string) (*model.Request, *model.AppError)
}

// NewRequestEngine は新しい RequestEngine を生成する
func NewRequestEngine(httpClient HTTPClient, requestResolver RequestResolver) *RequestEngine {
	return &RequestEngine{
		httpClient:      httpClient,
		resolver:        NewVariableResolver(),
		testRunner:      NewTestRunner(),
		jsonPath:        jsonpath.New(),
		requestResolver: requestResolver,
	}
}

// SendRequestInput はリクエスト送信の入力パラメータ
type SendRequestInput struct {
	Request          *model.Request
	ResolveCtx       ResolveContext
	CollectionTimeout int   // Collection のデフォルトタイムアウト（0 = システムデフォルト）
	FolderTimeouts   []int // Folder 階層のタイムアウト（index 0 = 最上位フォルダ）
}

// SendRequestOutput はリクエスト送信の結果
type SendRequestOutput struct {
	Response      *HTTPResponse
	TestResult    *TestResult
	Extractions   []ExtractionResult
	PreReqResults []PreReqResult
	Error         *model.AppError
}

// PreReqResult はプリリクエストの実行結果
type PreReqResult struct {
	CollectionID string            `json:"collectionId"`
	NodeID       string            `json:"nodeId"`
	RequestName  string            `json:"requestName"`
	Success      bool              `json:"success"`
	Error        string            `json:"error"`
	RuntimeVars  map[string]string `json:"runtimeVars"` // 抽出された変数
}

// ExtractionResult は値抽出の実行結果
type ExtractionResult struct {
	JSONPath    string           `json:"jsonPath"`
	VariableKey string           `json:"variableKey"`
	Value       string           `json:"value"`
	Status      ExtractionStatus `json:"status"`
	Error       string           `json:"error"`
}

// ExtractionStatus は抽出ステータス
type ExtractionStatus string

const (
	ExtractionSuccess ExtractionStatus = "success"
	ExtractionSkipped ExtractionStatus = "skipped"
)

// Send はリクエストを送信し、レスポンスを返す
// Variable 解決 → 認証ヘッダー付与 → HTTP 送信 → テスト実行 → 値抽出のパイプラインを実行する
func (e *RequestEngine) Send(ctx context.Context, input SendRequestInput) SendRequestOutput {
	output := SendRequestOutput{
		Extractions:   []ExtractionResult{},
		PreReqResults: []PreReqResult{},
	}

	// 0. プリリクエストの実行
	if len(input.Request.PreRequests) > 0 {
		runtimeVars, preReqResults, err := e.executePreRequests(ctx, input.Request.PreRequests, input.ResolveCtx, make(map[string]bool))
		output.PreReqResults = preReqResults
		if err != nil {
			output.Error = err
			return output
		}
		// プリリクエストから抽出された変数を ResolveCtx に追加
		input.ResolveCtx.RuntimeVars = runtimeVars
	}

	// 1. 認証設定をバリデーション
	if err := e.validateAuth(input.Request.Auth); err != nil {
		output.Error = err
		return output
	}

	// 2. URL を解決
	urlResult := e.resolver.Resolve(input.Request.URL, input.ResolveCtx)
	if len(urlResult.Errors) > 0 {
		output.Error = model.NewAppError(
			model.ErrVariableUndefined,
			fmt.Sprintf("failed to resolve URL: %s", urlResult.Errors[0].Message),
			map[string]any{"errors": urlResult.Errors},
		)
		return output
	}

	// 3. URL をバリデーション
	if err := validateURL(urlResult.ResolvedText); err != nil {
		output.Error = err
		return output
	}

	// 4. ヘッダーを解決
	headers := make(map[string]string)
	for _, h := range input.Request.Headers {
		if !h.Enabled {
			continue
		}

		// キーを解決
		keyResult := e.resolver.Resolve(h.Key, input.ResolveCtx)
		if len(keyResult.Errors) > 0 {
			output.Error = model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve header key: %s", keyResult.Errors[0].Message),
				map[string]any{"errors": keyResult.Errors},
			)
			return output
		}

		// 値を解決
		valueResult := e.resolver.Resolve(h.Value, input.ResolveCtx)
		if len(valueResult.Errors) > 0 {
			output.Error = model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve header value: %s", valueResult.Errors[0].Message),
				map[string]any{"errors": valueResult.Errors},
			)
			return output
		}

		headers[keyResult.ResolvedText] = valueResult.ResolvedText
	}

	// 5. 認証ヘッダーを付与
	if err := e.addAuthHeader(input.Request.Auth, headers, input.ResolveCtx); err != nil {
		output.Error = err
		return output
	}

	// 6. リクエストボディを解決
	var body []byte
	if input.Request.Body != nil {
		bodyResult := e.resolver.Resolve(input.Request.Body.Content, input.ResolveCtx)
		if len(bodyResult.Errors) > 0 {
			output.Error = model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve body: %s", bodyResult.Errors[0].Message),
				map[string]any{"errors": bodyResult.Errors},
			)
			return output
		}
		body = []byte(bodyResult.ResolvedText)

		// Content-Type ヘッダーを追加
		if _, exists := headers["Content-Type"]; !exists {
			headers["Content-Type"] = string(input.Request.Body.ContentType)
		}
	}

	// 7. タイムアウトを設定（階層的に解決）
	timeoutMs := e.resolveTimeout(input.Request.TimeoutMs, input)

	// 8. HTTP リクエストを送信
	httpReq := &HTTPRequest{
		Method:    string(input.Request.Method),
		URL:       urlResult.ResolvedText,
		Headers:   headers,
		Body:      body,
		TimeoutMs: timeoutMs,
	}

	response, err := e.httpClient.Do(ctx, httpReq)
	if err != nil {
		// エラーを分類して返す
		output.Error = classifyHTTPError(err)
		return output
	}

	output.Response = response

	// 9. テストを実行
	if len(input.Request.Tests) > 0 {
		testResult := e.testRunner.Run(response, input.Request.Tests)
		output.TestResult = &testResult
	}

	// 10. レスポンスから値を抽出
	if len(input.Request.Extractions) > 0 {
		extractions := e.extractValues(response, input.Request.Extractions)
		output.Extractions = extractions
	}

	return output
}

// validateAuth は認証設定をバリデーションする
func (e *RequestEngine) validateAuth(auth *model.AuthConfig) *model.AppError {
	if auth == nil {
		return nil
	}

	switch auth.Type {
	case model.AuthTypeNone:
		return nil
	case model.AuthTypeBearer:
		if auth.Token == "" {
			return model.NewAppError(
				model.ErrEmptyToken,
				"bearer token is empty",
				nil,
			)
		}
	case model.AuthTypeBasic:
		if auth.Username == "" || auth.Password == "" {
			return model.NewAppError(
				model.ErrEmptyCredentials,
				"username or password is empty",
				nil,
			)
		}
	}

	return nil
}

// validateURL は URL の基本的なバリデーションを行う
func validateURL(url string) *model.AppError {
	if url == "" {
		return model.NewAppError(
			model.ErrInvalidURL,
			"URL is empty",
			nil,
		)
	}

	// スキームのチェック
	hasHTTP := len(url) >= 7 && url[:7] == "http://"
	hasHTTPS := len(url) >= 8 && url[:8] == "https://"

	if !hasHTTP && !hasHTTPS {
		return model.NewAppError(
			model.ErrInvalidURL,
			"URL must start with http:// or https://",
			map[string]any{"url": url},
		)
	}

	// ホスト名が空でないかチェック
	schemeEnd := 7
	if hasHTTPS {
		schemeEnd = 8
	}

	if len(url) <= schemeEnd || url[schemeEnd] == '/' || url[schemeEnd] == '?' || url[schemeEnd] == '#' {
		return model.NewAppError(
			model.ErrInvalidURL,
			"URL host is empty",
			map[string]any{"url": url},
		)
	}

	return nil
}

// addAuthHeader は認証ヘッダーを追加する
func (e *RequestEngine) addAuthHeader(auth *model.AuthConfig, headers map[string]string, ctx ResolveContext) *model.AppError {
	if auth == nil || auth.Type == model.AuthTypeNone {
		return nil
	}

	switch auth.Type {
	case model.AuthTypeBearer:
		// Bearer Token を解決
		tokenResult := e.resolver.Resolve(auth.Token, ctx)
		if len(tokenResult.Errors) > 0 {
			return model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve bearer token: %s", tokenResult.Errors[0].Message),
				map[string]any{"errors": tokenResult.Errors},
			)
		}

		headers["Authorization"] = "Bearer " + tokenResult.ResolvedText

	case model.AuthTypeBasic:
		// Username と Password を解決
		usernameResult := e.resolver.Resolve(auth.Username, ctx)
		if len(usernameResult.Errors) > 0 {
			return model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve username: %s", usernameResult.Errors[0].Message),
				map[string]any{"errors": usernameResult.Errors},
			)
		}

		passwordResult := e.resolver.Resolve(auth.Password, ctx)
		if len(passwordResult.Errors) > 0 {
			return model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve password: %s", passwordResult.Errors[0].Message),
				map[string]any{"errors": passwordResult.Errors},
			)
		}

		// Basic Auth ヘッダーを生成
		credentials := usernameResult.ResolvedText + ":" + passwordResult.ResolvedText
		encoded := base64.StdEncoding.EncodeToString([]byte(credentials))
		headers["Authorization"] = "Basic " + encoded
	}

	return nil
}

// extractValues はレスポンスから値を抽出する
func (e *RequestEngine) extractValues(response *HTTPResponse, rules []model.ExtractionRule) []ExtractionResult {
	results := make([]ExtractionResult, 0, len(rules))

	// レスポンスボディが JSON かチェック
	var jsonData any
	isJSON := false
	if len(response.Body) > 0 {
		err := json.Unmarshal(response.Body, &jsonData)
		isJSON = (err == nil)
	}

	if !isJSON {
		// JSON でない場合は全てスキップ
		for _, rule := range rules {
			results = append(results, ExtractionResult{
				JSONPath:    rule.JSONPath,
				VariableKey: rule.VariableKey,
				Status:      ExtractionSkipped,
				Error:       "response body is not JSON",
			})
		}
		return results
	}

	// 各ルールを実行
	for _, rule := range rules {
		result := e.extractSingleValue(jsonData, rule)
		results = append(results, result)
	}

	return results
}

// extractSingleValue は単一の抽出ルールを実行する
func (e *RequestEngine) extractSingleValue(jsonData any, rule model.ExtractionRule) ExtractionResult {
	result := ExtractionResult{
		JSONPath:    rule.JSONPath,
		VariableKey: rule.VariableKey,
	}

	// JSONPath で値を抽出
	values, err := e.jsonPath.Extract(rule.JSONPath, jsonData)
	if err != nil {
		// エラーの種類に応じてメッセージを設定
		if appErr, ok := err.(*model.AppError); ok {
			result.Status = ExtractionSkipped
			result.Error = appErr.Message
		} else {
			result.Status = ExtractionSkipped
			result.Error = err.Error()
		}
		return result
	}

	if len(values) == 0 {
		// パス不一致
		result.Status = ExtractionSkipped
		result.Error = fmt.Sprintf("path not found: %s", rule.JSONPath)
		return result
	}

	// 最初の値を使用して文字列に変換
	extractedValue := values[0]
	stringValue := e.valueToString(extractedValue)

	result.Status = ExtractionSuccess
	result.Value = stringValue

	return result
}

// valueToString は any 型の値を文字列に変換する
func (e *RequestEngine) valueToString(value any) string {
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

// executePreRequests はプリリクエストを順番に実行する
// 循環参照検出、再帰的解決、レスポンスからの変数抽出を行う
func (e *RequestEngine) executePreRequests(
	ctx context.Context,
	preReqRefs []model.PreRequestRef,
	baseResolveCtx ResolveContext,
	visitedRefs map[string]bool,
) (map[string]string, []PreReqResult, *model.AppError) {
	runtimeVars := make(map[string]string)
	results := []PreReqResult{}

	for _, ref := range preReqRefs {
		// 参照キーを作成（循環参照検出用）
		refKey := ref.CollectionID + ":" + ref.NodeID

		// 循環参照チェック
		if visitedRefs[refKey] {
			// 循環参照を検出
			return nil, results, model.NewAppError(
				model.ErrCircularReference,
				"circular reference detected in pre-requests",
				map[string]string{
					"collectionId": ref.CollectionID,
					"nodeId":       ref.NodeID,
				},
			)
		}

		// 訪問済みマークをコピー（バックトラック用）
		newVisited := make(map[string]bool)
		for k, v := range visitedRefs {
			newVisited[k] = v
		}
		newVisited[refKey] = true

		// プリリクエストを解決
		preReq, err := e.requestResolver.ResolveRequest(ctx, ref.CollectionID, ref.NodeID)
		if err != nil {
			results = append(results, PreReqResult{
				CollectionID: ref.CollectionID,
				NodeID:       ref.NodeID,
				RequestName:  "",
				Success:      false,
				Error:        err.Message,
				RuntimeVars:  nil,
			})
			return nil, results, model.NewAppError(
				model.ErrRefNotFound,
				"pre-request reference not found",
				map[string]string{
					"collectionId": ref.CollectionID,
					"nodeId":       ref.NodeID,
					"error":        err.Message,
				},
			)
		}

		// 再帰深度チェック（訪問済みマップのサイズが最大深度を超えていないか）
		if len(newVisited) > 10 {
			return nil, results, model.NewAppError(
				model.ErrDepthExceeded,
				"pre-request nesting depth exceeded (max: 10)",
				map[string]int{"depth": len(newVisited)},
			)
		}

		// プリリクエスト自身のプリリクエストを再帰的に実行
		preReqRuntimeVars := make(map[string]string)
		if len(preReq.PreRequests) > 0 {
			// 現在の runtimeVars を ResolveCtx に追加
			nestedResolveCtx := baseResolveCtx
			nestedResolveCtx.RuntimeVars = mergeMaps(runtimeVars, nestedResolveCtx.RuntimeVars)

			vars, nestedResults, err := e.executePreRequests(ctx, preReq.PreRequests, nestedResolveCtx, newVisited)
			results = append(results, nestedResults...)
			if err != nil {
				return nil, results, err
			}
			preReqRuntimeVars = vars
		}

		// プリリクエストを実行
		preReqResolveCtx := baseResolveCtx
		preReqResolveCtx.RuntimeVars = mergeMaps(mergeMaps(runtimeVars, preReqRuntimeVars), preReqResolveCtx.RuntimeVars)

		preReqInput := SendRequestInput{
			Request:    preReq,
			ResolveCtx: preReqResolveCtx,
		}

		preReqOutput := e.sendWithoutPreRequests(ctx, preReqInput)

		if preReqOutput.Error != nil {
			// プリリクエスト失敗
			results = append(results, PreReqResult{
				CollectionID: ref.CollectionID,
				NodeID:       ref.NodeID,
				RequestName:  preReq.Name,
				Success:      false,
				Error:        preReqOutput.Error.Message,
				RuntimeVars:  nil,
			})
			return nil, results, model.NewAppError(
				model.ErrPreRequestFailed,
				"pre-request failed",
				map[string]any{
					"collectionId": ref.CollectionID,
					"nodeId":       ref.NodeID,
					"requestName":  preReq.Name,
					"error":        preReqOutput.Error.Message,
				},
			)
		}

		// レスポンスから変数を抽出
		extractedVars := make(map[string]string)
		for _, extraction := range preReqOutput.Extractions {
			if extraction.Status == ExtractionSuccess {
				extractedVars[extraction.VariableKey] = extraction.Value
			}
		}

		// runtimeVars に追加
		for k, v := range extractedVars {
			runtimeVars[k] = v
		}

		results = append(results, PreReqResult{
			CollectionID: ref.CollectionID,
			NodeID:       ref.NodeID,
			RequestName:  preReq.Name,
			Success:      true,
			Error:        "",
			RuntimeVars:  extractedVars,
		})
	}

	return runtimeVars, results, nil
}

// sendWithoutPreRequests はプリリクエストを実行せずにリクエストを送信する
// executePreRequests 内で使用する（無限ループ防止）
func (e *RequestEngine) sendWithoutPreRequests(ctx context.Context, input SendRequestInput) SendRequestOutput {
	output := SendRequestOutput{
		Extractions:   []ExtractionResult{},
		PreReqResults: []PreReqResult{},
	}

	// 1. 認証設定をバリデーション
	if err := e.validateAuth(input.Request.Auth); err != nil {
		output.Error = err
		return output
	}

	// 2. URL を解決
	urlResult := e.resolver.Resolve(input.Request.URL, input.ResolveCtx)
	if len(urlResult.Errors) > 0 {
		output.Error = model.NewAppError(
			model.ErrVariableUndefined,
			fmt.Sprintf("failed to resolve URL: %s", urlResult.Errors[0].Message),
			map[string]any{"errors": urlResult.Errors},
		)
		return output
	}

	// 3. URL をバリデーション
	if err := validateURL(urlResult.ResolvedText); err != nil {
		output.Error = err
		return output
	}

	// 4. ヘッダーを解決
	headers := make(map[string]string)
	for _, h := range input.Request.Headers {
		if !h.Enabled {
			continue
		}

		// キーを解決
		keyResult := e.resolver.Resolve(h.Key, input.ResolveCtx)
		if len(keyResult.Errors) > 0 {
			output.Error = model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve header key: %s", keyResult.Errors[0].Message),
				map[string]any{"errors": keyResult.Errors},
			)
			return output
		}

		// 値を解決
		valueResult := e.resolver.Resolve(h.Value, input.ResolveCtx)
		if len(valueResult.Errors) > 0 {
			output.Error = model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve header value: %s", valueResult.Errors[0].Message),
				map[string]any{"errors": valueResult.Errors},
			)
			return output
		}

		headers[keyResult.ResolvedText] = valueResult.ResolvedText
	}

	// 5. 認証ヘッダーを付与
	if err := e.addAuthHeader(input.Request.Auth, headers, input.ResolveCtx); err != nil {
		output.Error = err
		return output
	}

	// 6. リクエストボディを解決
	var body []byte
	if input.Request.Body != nil {
		bodyResult := e.resolver.Resolve(input.Request.Body.Content, input.ResolveCtx)
		if len(bodyResult.Errors) > 0 {
			output.Error = model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("failed to resolve body: %s", bodyResult.Errors[0].Message),
				map[string]any{"errors": bodyResult.Errors},
			)
			return output
		}
		body = []byte(bodyResult.ResolvedText)

		// Content-Type ヘッダーを追加
		if _, exists := headers["Content-Type"]; !exists {
			headers["Content-Type"] = string(input.Request.Body.ContentType)
		}
	}

	// 7. タイムアウトを設定（階層的に解決）
	timeoutMs := e.resolveTimeout(input.Request.TimeoutMs, input)

	// 8. HTTP リクエストを送信
	httpReq := &HTTPRequest{
		Method:    string(input.Request.Method),
		URL:       urlResult.ResolvedText,
		Headers:   headers,
		Body:      body,
		TimeoutMs: timeoutMs,
	}

	response, err := e.httpClient.Do(ctx, httpReq)
	if err != nil {
		// エラーを分類して返す
		output.Error = classifyHTTPError(err)
		return output
	}

	output.Response = response

	// 9. テストを実行
	if len(input.Request.Tests) > 0 {
		testResult := e.testRunner.Run(response, input.Request.Tests)
		output.TestResult = &testResult
	}

	// 10. レスポンスから値を抽出
	if len(input.Request.Extractions) > 0 {
		extractions := e.extractValues(response, input.Request.Extractions)
		output.Extractions = extractions
	}

	return output
}

// mergeMaps は複数の map を結合する（後の map の値が優先される）
func mergeMaps(maps ...map[string]string) map[string]string {
	result := make(map[string]string)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

// classifyHTTPError は HTTP エラーを分類する
func classifyHTTPError(err error) *model.AppError {
	// TODO: エラーの種類に応じて適切なエラーコードを返す
	// 現時点では汎用的なエラーとして返す
	return model.NewAppError(
		model.ErrTimeout,
		err.Error(),
		nil,
	)
}

// resolveTimeout はタイムアウト値を階層的に解決する
// 優先順位: Request → Folder (deepest first) → Collection → System Default (30000ms)
func (e *RequestEngine) resolveTimeout(requestTimeout int, input SendRequestInput) int {
	// Request レベルで設定されている場合
	if requestTimeout > 0 {
		return requestTimeout
	}

	// Folder レベルで設定されている場合（深い階層から優先）
	for i := len(input.FolderTimeouts) - 1; i >= 0; i-- {
		if input.FolderTimeouts[i] > 0 {
			return input.FolderTimeouts[i]
		}
	}

	// Collection レベルで設定されている場合
	if input.CollectionTimeout > 0 {
		return input.CollectionTimeout
	}

	// System Default
	return 30000
}
