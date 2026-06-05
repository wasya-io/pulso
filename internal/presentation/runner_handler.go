package presentation

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/service"
	"context"
)

// RunnerHandler はコレクションランナー関連の Wails バインディングを提供する
type RunnerHandler struct {
	runner *service.CollectionRunner
}

// NewRunnerHandler は新しい RunnerHandler を生成する
func NewRunnerHandler(runner *service.CollectionRunner) *RunnerHandler {
	return &RunnerHandler{
		runner: runner,
	}
}

// RunCollectionInput は RunCollection の入力パラメータ
type RunCollectionInput struct {
	Nodes       []model.Node         `json:"nodes"`
	ResolveCtx  service.ResolveContext `json:"resolveCtx"`
	StopOnError bool                 `json:"stopOnError"`
}

// RunCollection はフォルダ内のリクエストを連続実行する
func (h *RunnerHandler) RunCollection(input RunCollectionInput) service.RunResult {
	return h.runner.Run(context.Background(), input.Nodes, input.ResolveCtx, service.RunOptions{
		StopOnError: input.StopOnError,
	})
}
