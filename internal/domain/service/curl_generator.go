package service

import (
	"api-client/internal/domain/model"
	"fmt"
	"net/url"
	"strings"
)

// GenerateCurl は Request 定義から curl コマンド文字列を生成する
// Variable プレースホルダは resolveCtx に基づいて事前に解決済みであることを前提とする
func GenerateCurl(req *model.Request, resolveCtx ResolveContext) (string, error) {
	// URL の必須チェック
	if req.URL == "" {
		return "", model.NewAppError(
			model.ErrInvalidURL,
			"URL is not set",
			nil,
		)
	}

	// Variable Resolver を使って全プレースホルダを解決
	resolver := NewVariableResolver()

	// URL を解決
	urlResult := resolver.Resolve(req.URL, resolveCtx)
	if len(urlResult.Errors) > 0 {
		// 未解決のプレースホルダがある場合はエラー
		undefinedVars := []string{}
		for _, err := range urlResult.Errors {
			if err.Kind == ResolveErrorUndefined {
				undefinedVars = append(undefinedVars, err.VariableName)
			}
		}
		if len(undefinedVars) > 0 {
			return "", model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("unresolved variables in URL: %s", strings.Join(undefinedVars, ", ")),
				map[string]any{"variables": undefinedVars},
			)
		}
		// その他のエラー
		return "", model.NewAppError(
			model.ErrVariableUndefined,
			"failed to resolve variables in URL",
			nil,
		)
	}

	resolvedURL := urlResult.ResolvedText

	// クエリパラメータを URL に追加
	if len(req.QueryParams) > 0 {
		queryParts := []string{}
		for _, param := range req.QueryParams {
			if !param.Enabled {
				continue
			}
			// クエリパラメータの値も解決
			valueResult := resolver.Resolve(param.Value, resolveCtx)
			if len(valueResult.Errors) > 0 {
				return "", model.NewAppError(
					model.ErrVariableUndefined,
					fmt.Sprintf("unresolved variables in query parameter '%s'", param.Key),
					nil,
				)
			}
			queryParts = append(queryParts, fmt.Sprintf("%s=%s",
				url.QueryEscape(param.Key),
				url.QueryEscape(valueResult.ResolvedText),
			))
		}
		if len(queryParts) > 0 {
			separator := "?"
			if strings.Contains(resolvedURL, "?") {
				separator = "&"
			}
			resolvedURL = resolvedURL + separator + strings.Join(queryParts, "&")
		}
	}

	// curl コマンドの構築開始
	parts := []string{"curl"}

	// メソッド（GET 以外の場合のみ -X フラグを追加）
	if req.Method != model.MethodGET {
		parts = append(parts, "-X", string(req.Method))
	}

	// URL（シェルエスケープ）
	parts = append(parts, shellEscape(resolvedURL))

	// ヘッダー
	headers := make(map[string]string)
	for _, header := range req.Headers {
		if !header.Enabled {
			continue
		}
		// ヘッダー値を解決
		valueResult := resolver.Resolve(header.Value, resolveCtx)
		if len(valueResult.Errors) > 0 {
			return "", model.NewAppError(
				model.ErrVariableUndefined,
				fmt.Sprintf("unresolved variables in header '%s'", header.Key),
				nil,
			)
		}
		headers[header.Key] = valueResult.ResolvedText
	}

	// 認証ヘッダーを追加
	if req.Auth != nil {
		switch req.Auth.Type {
		case model.AuthTypeBearer:
			if req.Auth.Token == "" {
				return "", model.NewAppError(
					model.ErrEmptyToken,
					"Bearer token is empty",
					nil,
				)
			}
			// Token を解決
			tokenResult := resolver.Resolve(req.Auth.Token, resolveCtx)
			if len(tokenResult.Errors) > 0 {
				return "", model.NewAppError(
					model.ErrVariableUndefined,
					"unresolved variables in Bearer token",
					nil,
				)
			}
			headers["Authorization"] = "Bearer " + tokenResult.ResolvedText

		case model.AuthTypeBasic:
			if req.Auth.Username == "" || req.Auth.Password == "" {
				return "", model.NewAppError(
					model.ErrEmptyCredentials,
					"Basic Auth username or password is empty",
					nil,
				)
			}
			// Username と Password を解決
			usernameResult := resolver.Resolve(req.Auth.Username, resolveCtx)
			passwordResult := resolver.Resolve(req.Auth.Password, resolveCtx)
			if len(usernameResult.Errors) > 0 || len(passwordResult.Errors) > 0 {
				return "", model.NewAppError(
					model.ErrVariableUndefined,
					"unresolved variables in Basic Auth credentials",
					nil,
				)
			}
			// Basic Auth は -u フラグを使用（curl が自動で Base64 エンコードする）
			parts = append(parts, "-u", shellEscape(usernameResult.ResolvedText+":"+passwordResult.ResolvedText))
		}
	}

	// ヘッダーを追加（-H フラグ）
	for key, value := range headers {
		parts = append(parts, "-H", shellEscape(fmt.Sprintf("%s: %s", key, value)))
	}

	// リクエストボディ
	if req.Body != nil && req.Body.Content != "" {
		// ボディを解決
		bodyResult := resolver.Resolve(req.Body.Content, resolveCtx)
		if len(bodyResult.Errors) > 0 {
			return "", model.NewAppError(
				model.ErrVariableUndefined,
				"unresolved variables in request body",
				nil,
			)
		}

		// Content-Type ヘッダーが未設定の場合は追加
		if _, hasContentType := headers["Content-Type"]; !hasContentType {
			parts = append(parts, "-H", shellEscape(fmt.Sprintf("Content-Type: %s", req.Body.ContentType)))
		}

		// バイナリの場合は --data-binary、それ以外は -d
		if req.Body.ContentType == model.ContentTypeBinary {
			parts = append(parts, "--data-binary", shellEscape(bodyResult.ResolvedText))
		} else {
			parts = append(parts, "-d", shellEscape(bodyResult.ResolvedText))
		}
	}

	return strings.Join(parts, " "), nil
}

// shellEscape はシェルで安全に使用できるようにシングルクォートでエスケープする
// シングルクォート自体は '\'' パターン（シングルクォート終了・エスケープ済みシングルクォート・シングルクォート開始）でエスケープする
func shellEscape(s string) string {
	// シングルクォート内のシングルクォートを '\'' に置換
	escaped := strings.ReplaceAll(s, "'", "'\\''")
	return "'" + escaped + "'"
}
