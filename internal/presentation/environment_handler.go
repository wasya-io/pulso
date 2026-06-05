package presentation

import (
	"api-client/internal/application/command"
	"api-client/internal/application/query"
	"context"
)

// EnvironmentHandler は環境変数関連の Wails バインディングを提供する
type EnvironmentHandler struct {
	commands *command.EnvironmentCommands
	queries  *query.EnvironmentQueries
}

// NewEnvironmentHandler は新しい EnvironmentHandler を生成する
func NewEnvironmentHandler(
	commands *command.EnvironmentCommands,
	queries *query.EnvironmentQueries,
) *EnvironmentHandler {
	return &EnvironmentHandler{
		commands: commands,
		queries:  queries,
	}
}

// CreateEnvironment は環境を作成する
func (h *EnvironmentHandler) CreateEnvironment(input command.CreateEnvironmentInput) command.CreateEnvironmentOutput {
	return h.commands.CreateEnvironment(context.Background(), input)
}

// UpdateEnvironment は環境を更新する
func (h *EnvironmentHandler) UpdateEnvironment(input command.UpdateEnvironmentInput) command.UpdateEnvironmentOutput {
	return h.commands.UpdateEnvironment(context.Background(), input)
}

// DeleteEnvironment は環境を削除する
func (h *EnvironmentHandler) DeleteEnvironment(environmentID string) command.DeleteEnvironmentOutput {
	return h.commands.DeleteEnvironment(context.Background(), command.DeleteEnvironmentInput{
		EnvironmentID: environmentID,
	})
}

// SetActiveEnvironment は環境をアクティブにする
func (h *EnvironmentHandler) SetActiveEnvironment(environmentID string) command.SetActiveEnvironmentOutput {
	return h.commands.SetActiveEnvironment(context.Background(), command.SetActiveEnvironmentInput{
		EnvironmentID: environmentID,
	})
}

// GetEnvironment は環境を取得する
func (h *EnvironmentHandler) GetEnvironment(environmentID string) query.GetEnvironmentOutput {
	return h.queries.GetEnvironment(context.Background(), query.GetEnvironmentInput{
		EnvironmentID: environmentID,
	})
}

// ListEnvironments は環境一覧を取得する
func (h *EnvironmentHandler) ListEnvironments() query.ListEnvironmentsOutput {
	return h.queries.ListEnvironments(context.Background(), query.ListEnvironmentsInput{})
}

// GetActiveEnvironment は現在アクティブな環境を取得する
func (h *EnvironmentHandler) GetActiveEnvironment() query.GetActiveEnvironmentOutput {
	return h.queries.GetActiveEnvironment(context.Background(), query.GetActiveEnvironmentInput{})
}

// ListVariablesForScope は指定されたノードに適用される全スコープの変数を取得する
func (h *EnvironmentHandler) ListVariablesForScope(input query.ListVariablesForScopeInput) query.ListVariablesForScopeOutput {
	return h.queries.ListVariablesForScope(context.Background(), input)
}
