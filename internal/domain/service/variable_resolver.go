package service

import (
	"fmt"
	"regexp"
	"strings"

	"api-client/internal/domain/model"
)

// VariableResolver は Variable プレースホルダの解析と解決を担うドメインサービス
type VariableResolver struct{}

// NewVariableResolver は新しい VariableResolver を生成する
func NewVariableResolver() *VariableResolver {
	return &VariableResolver{}
}

// ResolveContext は Variable 解決に必要なコンテキスト情報
type ResolveContext struct {
	EnvironmentVars map[string]string   `json:"environmentVars"` // Environment スコープの変数
	CollectionVars  map[string]string   `json:"collectionVars"`  // Collection スコープの変数
	FolderVars      []map[string]string `json:"folderVars"`      // Folder スコープの変数（index 0 = 最上位フォルダ）
	RequestVars     map[string]string   `json:"requestVars"`     // Request スコープの変数
	RuntimeVars     map[string]string   `json:"runtimeVars"`     // プリリクエストから抽出された値
}

// ResolveResult は解決処理の結果
type ResolveResult struct {
	ResolvedText string         // 解決後のテキスト
	Errors       []ResolveError // エラーのリスト
}

// ResolveError は Variable 解決時のエラー情報
type ResolveError struct {
	VariableName string           // 問題のある変数名
	Offset       int              // テキスト先頭からの文字オフセット
	Kind         ResolveErrorKind // エラーの種別
	Message      string           // エラーメッセージ
}

// ResolveErrorKind はエラーの種別
type ResolveErrorKind string

const (
	ResolveErrorUndefined   ResolveErrorKind = "undefined"    // 未定義変数
	ResolveErrorUnclosed    ResolveErrorKind = "unclosed"     // 未閉じプレースホルダ
	ResolveErrorCircularRef ResolveErrorKind = "circular_ref" // 循環参照
	ResolveErrorInvalidKey  ResolveErrorKind = "invalid_key"  // 無効なキー名
)

// Token はパース済みのテンプレート要素
type Token struct {
	Type   TokenType // トークンの種別
	Value  string    // トークンの値
	Offset int       // テキスト先頭からのオフセット
}

// TokenType はトークンの種別
type TokenType string

const (
	TokenTypeLiteral     TokenType = "literal"     // 通常のテキスト
	TokenTypePlaceholder TokenType = "placeholder" // プレースホルダ
)

const (
	maxPlaceholders = 64 // 単一テキスト内の最大プレースホルダ数
	maxNestDepth    = 5  // ネストの最大深度
	maxKeyLength    = 128
	minKeyLength    = 1
)

var (
	// Variable 名の正規表現（英数字・_・- のみ）
	keyPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
)

// ValidateVariableKey は Variable のキー名をバリデーションする
func ValidateVariableKey(key string) error {
	if len(key) < minKeyLength || len(key) > maxKeyLength {
		return model.NewAppError(
			model.ErrInvalidVariableKey,
			fmt.Sprintf("variable key length must be between %d and %d characters", minKeyLength, maxKeyLength),
			map[string]any{"key": key, "length": len(key)},
		)
	}
	if !keyPattern.MatchString(key) {
		return model.NewAppError(
			model.ErrInvalidVariableKey,
			"variable key must contain only alphanumeric characters, underscores, and hyphens",
			map[string]any{"key": key},
		)
	}
	return nil
}

// Parse はテンプレート文字列をトークン列に分解する
func (r *VariableResolver) Parse(template string) ([]Token, error) {
	tokens := []Token{}
	currentPos := 0
	literalStart := 0

	for currentPos < len(template) {
		// プレースホルダの開始を探す
		openIdx := strings.Index(template[currentPos:], "{{")
		if openIdx == -1 {
			// 残りはすべてリテラル
			if currentPos < len(template) {
				tokens = append(tokens, Token{
					Type:   TokenTypeLiteral,
					Value:  template[literalStart:],
					Offset: literalStart,
				})
			}
			break
		}

		// 開始位置の絶対オフセット
		openAbsIdx := currentPos + openIdx

		// 開始前のリテラル部分を追加
		if openAbsIdx > literalStart {
			tokens = append(tokens, Token{
				Type:   TokenTypeLiteral,
				Value:  template[literalStart:openAbsIdx],
				Offset: literalStart,
			})
		}

		// 閉じ括弧を探す
		closeIdx := strings.Index(template[openAbsIdx+2:], "}}")
		if closeIdx == -1 {
			// 未閉じプレースホルダ
			return nil, model.NewAppError(
				model.ErrUnclosedPlaceholder,
				"unclosed placeholder",
				map[string]any{"offset": openAbsIdx},
			)
		}

		closeAbsIdx := openAbsIdx + 2 + closeIdx

		// プレースホルダ内の変数名を抽出
		varName := template[openAbsIdx+2 : closeAbsIdx]

		// プレースホルダトークンを追加
		tokens = append(tokens, Token{
			Type:   TokenTypePlaceholder,
			Value:  varName,
			Offset: openAbsIdx,
		})

		// 次の位置へ
		currentPos = closeAbsIdx + 2
		literalStart = currentPos
	}

	return tokens, nil
}

// ExtractVariableNames はテンプレートからプレースホルダ名を抽出する
func (r *VariableResolver) ExtractVariableNames(template string) ([]string, error) {
	tokens, err := r.Parse(template)
	if err != nil {
		return nil, err
	}

	names := []string{}
	seen := make(map[string]bool)

	for _, token := range tokens {
		if token.Type == TokenTypePlaceholder {
			// 重複を除去
			if !seen[token.Value] {
				names = append(names, token.Value)
				seen[token.Value] = true
			}
		}
	}

	return names, nil
}

// Resolve はテンプレート内の Variable プレースホルダを実際の値に解決する
func (r *VariableResolver) Resolve(template string, ctx ResolveContext) ResolveResult {
	result := ResolveResult{
		ResolvedText: template,
		Errors:       []ResolveError{},
	}

	// 訪問履歴と循環参照チェック用のグローバルな状態
	resolveHistory := make(map[string]int) // 変数名 -> 解決回数
	previousText := ""

	// ネスト解決を最大深度まで繰り返す
	for depth := 0; depth < maxNestDepth+1; depth++ { // +1 for circular reference detection
		// トークンにパース
		tokens, err := r.Parse(result.ResolvedText)
		if err != nil {
			// パースエラー（未閉じプレースホルダ）
			if appErr, ok := err.(*model.AppError); ok {
				if appErr.Code == model.ErrUnclosedPlaceholder {
					if details, ok := appErr.Details.(map[string]any); ok {
						if offset, ok := details["offset"].(int); ok {
							result.Errors = append(result.Errors, ResolveError{
								VariableName: "",
								Offset:       offset,
								Kind:         ResolveErrorUnclosed,
								Message:      appErr.Message,
							})
						}
					}
				}
			}
			return result
		}

		// プレースホルダが残っているか確認
		hasPlaceholders := false
		placeholderVars := make(map[string]bool)
		for _, token := range tokens {
			if token.Type == TokenTypePlaceholder {
				hasPlaceholders = true
				placeholderVars[token.Value] = true
			}
		}

		if !hasPlaceholders {
			// すべて解決済み
			return result
		}

		// 最大深度を超えた場合、循環参照の可能性
		if depth >= maxNestDepth {
			// プレースホルダが残っている = 循環参照
			varNames := []string{}
			for varName := range placeholderVars {
				varNames = append(varNames, varName)
			}
			result.Errors = append(result.Errors, ResolveError{
				VariableName: varNames[0],
				Offset:       0,
				Kind:         ResolveErrorCircularRef,
				Message:      "circular reference detected: maximum resolution depth exceeded",
			})
			return result
		}

		// プレースホルダ数制限チェック
		if len(placeholderVars) > maxPlaceholders {
			result.Errors = append(result.Errors, ResolveError{
				VariableName: "",
				Offset:       0,
				Kind:         ResolveErrorInvalidKey,
				Message:      fmt.Sprintf("too many placeholders (max %d)", maxPlaceholders),
			})
			return result
		}

		// 循環参照チェック: 同じ変数が何度も解決されている場合
		for varName := range placeholderVars {
			resolveHistory[varName]++
			// maxNestDepth 回以上出現した場合は循環参照とみなす
			if resolveHistory[varName] > maxNestDepth {
				// 循環参照を検出
				result.Errors = append(result.Errors, ResolveError{
					VariableName: varName,
					Offset:       0,
					Kind:         ResolveErrorCircularRef,
					Message:      fmt.Sprintf("circular reference detected involving: %s", varName),
				})
				return result
			}
		}

		// 各プレースホルダを解決
		newText := ""
		hasChanges := false
		resolveErrors := []ResolveError{}

		for _, token := range tokens {
			if token.Type == TokenTypeLiteral {
				newText += token.Value
			} else if token.Type == TokenTypePlaceholder {
				varName := token.Value

				// キー名のバリデーション
				if err := ValidateVariableKey(varName); err != nil {
					resolveErrors = append(resolveErrors, ResolveError{
						VariableName: varName,
						Offset:       token.Offset,
						Kind:         ResolveErrorInvalidKey,
						Message:      err.Error(),
					})
					newText += "{{" + varName + "}}"
					continue
				}

				// スコープ優先順位で値を解決
				value, found := r.lookupVariable(varName, ctx)
				if found {
					newText += value
					// 変数が見つかった場合、値が変化したかどうかに関わらず hasChanges = true
					hasChanges = true
				} else {
					// 未定義変数
					resolveErrors = append(resolveErrors, ResolveError{
						VariableName: varName,
						Offset:       token.Offset,
						Kind:         ResolveErrorUndefined,
						Message:      fmt.Sprintf("undefined variable: %s", varName),
					})
					newText += "{{" + varName + "}}"
				}
			}
		}

		// 循環参照チェック: テキストが前回と同じ場合（解決が進んでいない）
		if newText == previousText && hasChanges {
			// プレースホルダが解決されたが、テキストが変化していない = 循環参照
			varNames := []string{}
			for varName := range placeholderVars {
				varNames = append(varNames, varName)
			}
			result.Errors = append(result.Errors, ResolveError{
				VariableName: varNames[0], // 代表として最初の変数
				Offset:       0,
				Kind:         ResolveErrorCircularRef,
				Message:      fmt.Sprintf("circular reference detected involving variables"),
			})
			return result
		}

		previousText = newText
		result.ResolvedText = newText
		result.Errors = append(result.Errors, resolveErrors...)

		if !hasChanges {
			// これ以上の解決ができない
			// ただし、プレースホルダが残っている場合は未定義変数エラーが記録されているはず
			break
		}
	}

	return result
}

// lookupVariable はスコープ優先順位に従って変数を検索する
// Request > Folder（深い方優先） > Collection > Environment の順
func (r *VariableResolver) lookupVariable(key string, ctx ResolveContext) (string, bool) {
	// 1. RuntimeVars（Request スコープと同等の優先度）
	if ctx.RuntimeVars != nil {
		if value, ok := ctx.RuntimeVars[key]; ok {
			return value, true
		}
	}

	// 2. Request スコープ
	if ctx.RequestVars != nil {
		if value, ok := ctx.RequestVars[key]; ok {
			return value, true
		}
	}

	// 3. Folder スコープ（深い方から浅い方へ）
	if ctx.FolderVars != nil {
		for i := len(ctx.FolderVars) - 1; i >= 0; i-- {
			if value, ok := ctx.FolderVars[i][key]; ok {
				return value, true
			}
		}
	}

	// 4. Collection スコープ
	if ctx.CollectionVars != nil {
		if value, ok := ctx.CollectionVars[key]; ok {
			return value, true
		}
	}

	// 5. Environment スコープ
	if ctx.EnvironmentVars != nil {
		if value, ok := ctx.EnvironmentVars[key]; ok {
			return value, true
		}
	}

	return "", false
}
