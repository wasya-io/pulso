package query

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"context"
)

// EnvironmentQueries は環境変数関連のクエリを提供する
type EnvironmentQueries struct {
	environmentRepo repository.EnvironmentQueryRepository
	secretRepo      repository.SecretQueryRepository
	collectionRepo  repository.CollectionQueryRepository
}

// NewEnvironmentQueries は新しい EnvironmentQueries を生成する
func NewEnvironmentQueries(
	environmentRepo repository.EnvironmentQueryRepository,
	secretRepo repository.SecretQueryRepository,
	collectionRepo repository.CollectionQueryRepository,
) *EnvironmentQueries {
	return &EnvironmentQueries{
		environmentRepo: environmentRepo,
		secretRepo:      secretRepo,
		collectionRepo:  collectionRepo,
	}
}

// GetEnvironmentInput は GetEnvironment の入力パラメータ
type GetEnvironmentInput struct {
	EnvironmentID string `json:"environmentId"`
}

// GetEnvironmentOutput は GetEnvironment の出力
type GetEnvironmentOutput struct {
	Environment *model.Environment `json:"environment"`
	Error       *model.AppError    `json:"error,omitempty"`
}

// GetEnvironment は指定された ID の環境を取得する
func (q *EnvironmentQueries) GetEnvironment(ctx context.Context, input GetEnvironmentInput) GetEnvironmentOutput {
	environment, err := q.environmentRepo.FindByID(ctx, input.EnvironmentID)
	if err != nil {
		return GetEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"environment not found",
				map[string]string{"environmentId": input.EnvironmentID},
			),
		}
	}

	return GetEnvironmentOutput{
		Environment: environment,
	}
}

// ListEnvironmentsInput は ListEnvironments の入力パラメータ
type ListEnvironmentsInput struct {
	// 現時点ではフィルタリングやページネーションはサポートしない
}

// ListEnvironmentsOutput は ListEnvironments の出力
type ListEnvironmentsOutput struct {
	Environments []repository.EnvironmentSummary `json:"environments"`
	Error        *model.AppError                 `json:"error,omitempty"`
}

// ListEnvironments は全ての環境のサマリーを取得する
func (q *EnvironmentQueries) ListEnvironments(ctx context.Context, input ListEnvironmentsInput) ListEnvironmentsOutput {
	environments, err := q.environmentRepo.ListAll(ctx)
	if err != nil {
		return ListEnvironmentsOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to list environments",
				err,
			),
		}
	}

	return ListEnvironmentsOutput{
		Environments: environments,
	}
}

// GetActiveEnvironmentInput は GetActiveEnvironment の入力パラメータ
type GetActiveEnvironmentInput struct {
	// 現時点では入力パラメータはない
}

// GetActiveEnvironmentOutput は GetActiveEnvironment の出力
type GetActiveEnvironmentOutput struct {
	Environment *model.Environment `json:"environment"`
	Error       *model.AppError    `json:"error,omitempty"`
}

// GetActiveEnvironment は現在アクティブな環境を取得する
func (q *EnvironmentQueries) GetActiveEnvironment(ctx context.Context, input GetActiveEnvironmentInput) GetActiveEnvironmentOutput {
	environment, err := q.environmentRepo.GetActiveEnvironment(ctx)
	if err != nil {
		return GetActiveEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"no active environment found",
				nil,
			),
		}
	}

	return GetActiveEnvironmentOutput{
		Environment: environment,
	}
}

// ListVariablesForScopeInput は ListVariablesForScope の入力パラメータ
type ListVariablesForScopeInput struct {
	CollectionID string `json:"collectionId"`
	NodeID       string `json:"nodeId"`       // リクエストノードまたはフォルダノード
}

// ListVariablesForScopeOutput は ListVariablesForScope の出力
type ListVariablesForScopeOutput struct {
	Variables []VariableWithScope `json:"variables"`
	Error     *model.AppError     `json:"error,omitempty"`
}

// VariableWithScope はスコープ情報付きの変数
type VariableWithScope struct {
	Key   string              `json:"key"`
	Value string              `json:"value"`
	Scope model.VariableScope `json:"scope"`
}

// ListVariablesForScope は指定されたノードに適用される全スコープの変数を取得する
// Variable 補完のために使用される
func (q *EnvironmentQueries) ListVariablesForScope(ctx context.Context, input ListVariablesForScopeInput) ListVariablesForScopeOutput {
	variables := []VariableWithScope{}

	// 1. アクティブな環境変数を取得
	activeEnv, err := q.environmentRepo.GetActiveEnvironment(ctx)
	if err == nil && activeEnv != nil {
		for _, v := range activeEnv.Variables {
			variables = append(variables, VariableWithScope{
				Key:   v.Key,
				Value: v.Value,
				Scope: model.ScopeEnvironment,
			})
		}

		// Secret 変数も取得
		secrets, secretErr := q.secretRepo.ListSecrets(ctx, activeEnv.ID)
		if secretErr == nil {
			for key := range secrets {
				variables = append(variables, VariableWithScope{
					Key:   key,
					Value: "***",
					Scope: model.ScopeEnvironment,
				})
			}
		}
	}

	// 2. コレクション変数を取得
	if input.CollectionID != "" {
		collection, collErr := q.collectionRepo.FindByID(ctx, input.CollectionID)
		if collErr == nil && collection != nil {
			for _, v := range collection.Variables {
				variables = append(variables, VariableWithScope{
					Key:   v.Key,
					Value: v.Value,
					Scope: model.ScopeCollection,
				})
			}
		}

		// 3. フォルダ変数とリクエスト変数を取得
		if input.NodeID != "" && collection != nil {
			node, folderVars := q.findNodeAndFolderVars(collection.RootNodes, input.NodeID, []map[string]string{})
			
			// フォルダ変数を追加（最上位から順に）
			for _, folderVarMap := range folderVars {
				for key, value := range folderVarMap {
					variables = append(variables, VariableWithScope{
						Key:   key,
						Value: value,
						Scope: model.ScopeFolder,
					})
				}
			}

			// リクエスト変数を追加
			if node != nil && node.Type == model.NodeTypeRequest && node.Request != nil {
				for _, v := range node.Request.Variables {
					variables = append(variables, VariableWithScope{
						Key:   v.Key,
						Value: v.Value,
						Scope: model.ScopeRequest,
					})
				}
			}
		}
	}

	return ListVariablesForScopeOutput{
		Variables: variables,
	}
}

// findNodeAndFolderVars はノードを検索し、その経路上のフォルダ変数を収集する
func (q *EnvironmentQueries) findNodeAndFolderVars(nodes []model.Node, nodeID string, folderVars []map[string]string) (*model.Node, []map[string]string) {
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

			if found, vars := q.findNodeAndFolderVars(nodes[i].Children, nodeID, newFolderVars); found != nil {
				return found, vars
			}
		}
	}

	return nil, folderVars
}
