package command

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"api-client/internal/pkg/uuid"
	"context"
	"time"
)

// EnvironmentCommands は環境変数関連のコマンドを提供する
type EnvironmentCommands struct {
	environmentRepo repository.EnvironmentCommandRepository
	queryRepo       repository.EnvironmentQueryRepository
	secretRepo      repository.SecretCommandRepository
}

// NewEnvironmentCommands は新しい EnvironmentCommands を生成する
func NewEnvironmentCommands(
	environmentRepo repository.EnvironmentCommandRepository,
	queryRepo repository.EnvironmentQueryRepository,
	secretRepo repository.SecretCommandRepository,
) *EnvironmentCommands {
	return &EnvironmentCommands{
		environmentRepo: environmentRepo,
		queryRepo:       queryRepo,
		secretRepo:      secretRepo,
	}
}

// CreateEnvironmentInput は CreateEnvironment の入力パラメータ
type CreateEnvironmentInput struct {
	Name      string            `json:"name"`
	Variables []model.Variable  `json:"variables"`
}

// CreateEnvironmentOutput は CreateEnvironment の出力
type CreateEnvironmentOutput struct {
	Environment *model.Environment `json:"environment"`
	Error       *model.AppError    `json:"error,omitempty"`
}

// CreateEnvironment は新しい環境を作成する
func (c *EnvironmentCommands) CreateEnvironment(ctx context.Context, input CreateEnvironmentInput) CreateEnvironmentOutput {
	// 既存の環境名チェック
	envs, err := c.queryRepo.ListAll(ctx)
	if err == nil {
		for _, env := range envs {
			if env.Name == input.Name {
				return CreateEnvironmentOutput{
					Error: model.NewAppError(
						model.ErrDuplicateName,
						"environment name already exists",
						map[string]string{"name": input.Name},
					),
				}
			}
		}
	}

	// UUID 生成
	id, genErr := uuid.New()
	if genErr != nil {
		return CreateEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrLimitExceeded,
				"failed to generate environment ID",
				genErr,
			),
		}
	}

	// 環境を作成
	now := time.Now()
	environment := &model.Environment{
		ID:        id,
		Name:      input.Name,
		Variables: []model.Variable{},
		IsActive:  false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 変数を分類して保存
	for _, v := range input.Variables {
		if v.IsSecret {
			// Secret 変数は SQLite に保存
			if secretErr := c.secretRepo.SaveSecret(ctx, id, v.Key, v.Value); secretErr != nil {
				return CreateEnvironmentOutput{
					Error: model.NewAppError(
						model.ErrFileWrite,
						"failed to save secret variable",
						secretErr,
					),
				}
			}
		} else {
			// 通常変数は Environment に追加
			environment.Variables = append(environment.Variables, v)
		}
	}

	// 環境を保存
	if saveErr := c.environmentRepo.Save(ctx, environment); saveErr != nil {
		return CreateEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save environment",
				saveErr,
			),
		}
	}

	return CreateEnvironmentOutput{
		Environment: environment,
	}
}

// UpdateEnvironmentInput は UpdateEnvironment の入力パラメータ
type UpdateEnvironmentInput struct {
	EnvironmentID string           `json:"environmentId"`
	Name          string           `json:"name"`
	Variables     []model.Variable `json:"variables"`
}

// UpdateEnvironmentOutput は UpdateEnvironment の出力
type UpdateEnvironmentOutput struct {
	Environment *model.Environment `json:"environment"`
	Error       *model.AppError    `json:"error,omitempty"`
}

// UpdateEnvironment は環境を更新する
func (c *EnvironmentCommands) UpdateEnvironment(ctx context.Context, input UpdateEnvironmentInput) UpdateEnvironmentOutput {
	// 環境を取得
	environment, err := c.queryRepo.FindByID(ctx, input.EnvironmentID)
	if err != nil {
		return UpdateEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"environment not found",
				map[string]string{"environmentId": input.EnvironmentID},
			),
		}
	}

	// 名前が変更されている場合、重複チェック
	if environment.Name != input.Name {
		envs, listErr := c.queryRepo.ListAll(ctx)
		if listErr == nil {
			for _, env := range envs {
				if env.Name == input.Name && env.ID != input.EnvironmentID {
					return UpdateEnvironmentOutput{
						Error: model.NewAppError(
							model.ErrDuplicateName,
							"environment name already exists",
							map[string]string{"name": input.Name},
						),
					}
				}
			}
		}
	}

	// 環境を更新
	environment.Name = input.Name
	environment.Variables = []model.Variable{}
	environment.UpdatedAt = time.Now()

	// 変数を分類して保存
	for _, v := range input.Variables {
		if v.IsSecret {
			// Secret 変数は SQLite に保存
			if secretErr := c.secretRepo.SaveSecret(ctx, input.EnvironmentID, v.Key, v.Value); secretErr != nil {
				return UpdateEnvironmentOutput{
					Error: model.NewAppError(
						model.ErrFileWrite,
						"failed to save secret variable",
						secretErr,
					),
				}
			}
		} else {
			// 通常変数は Environment に追加
			environment.Variables = append(environment.Variables, v)
		}
	}

	// 環境を保存
	if saveErr := c.environmentRepo.Save(ctx, environment); saveErr != nil {
		return UpdateEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save environment",
				saveErr,
			),
		}
	}

	return UpdateEnvironmentOutput{
		Environment: environment,
	}
}

// DeleteEnvironmentInput は DeleteEnvironment の入力パラメータ
type DeleteEnvironmentInput struct {
	EnvironmentID string `json:"environmentId"`
}

// DeleteEnvironmentOutput は DeleteEnvironment の出力
type DeleteEnvironmentOutput struct {
	Success bool            `json:"success"`
	Error   *model.AppError `json:"error,omitempty"`
}

// DeleteEnvironment は環境を削除する
func (c *EnvironmentCommands) DeleteEnvironment(ctx context.Context, input DeleteEnvironmentInput) DeleteEnvironmentOutput {
	// 環境を削除
	if err := c.environmentRepo.Delete(ctx, input.EnvironmentID); err != nil {
		return DeleteEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to delete environment",
				err,
			),
		}
	}

	return DeleteEnvironmentOutput{
		Success: true,
	}
}

// SetActiveEnvironmentInput は SetActiveEnvironment の入力パラメータ
type SetActiveEnvironmentInput struct {
	EnvironmentID string `json:"environmentId"`
}

// SetActiveEnvironmentOutput は SetActiveEnvironment の出力
type SetActiveEnvironmentOutput struct {
	Success bool            `json:"success"`
	Error   *model.AppError `json:"error,omitempty"`
}

// SetActiveEnvironment は環境をアクティブにする
func (c *EnvironmentCommands) SetActiveEnvironment(ctx context.Context, input SetActiveEnvironmentInput) SetActiveEnvironmentOutput {
	// 環境をアクティブにする
	if err := c.environmentRepo.SetActive(ctx, input.EnvironmentID); err != nil {
		return SetActiveEnvironmentOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to set active environment",
				err,
			),
		}
	}

	return SetActiveEnvironmentOutput{
		Success: true,
	}
}
