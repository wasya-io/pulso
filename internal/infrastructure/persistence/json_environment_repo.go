package persistence

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// JSONEnvironmentRepository は JSON ファイルによる環境変数永続化の実装
type JSONEnvironmentRepository struct {
	baseDir string // 環境設定を保存するディレクトリ
}

// NewJSONEnvironmentRepository は新しい JSONEnvironmentRepository を生成する
func NewJSONEnvironmentRepository(baseDir string) (*JSONEnvironmentRepository, error) {
	// ディレクトリが存在しない場合は作成
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, model.NewAppError(
			model.ErrFileWrite,
			"failed to create environments directory",
			map[string]any{"path": baseDir, "error": err.Error()},
		)
	}

	return &JSONEnvironmentRepository{
		baseDir: baseDir,
	}, nil
}

// FindByID は指定された ID の環境を取得する
func (r *JSONEnvironmentRepository) FindByID(ctx context.Context, id string) (*model.Environment, error) {
	filePath := r.getFilePath(id)

	// ファイルの存在確認
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, model.NewAppError(
			model.ErrNodeNotFound,
			"environment not found",
			map[string]string{"id": id, "path": filePath},
		)
	}

	// ファイル読み込み
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrFileWrite,
			"failed to read environment file",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	// JSON パース
	var env model.Environment
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, model.NewAppError(
			model.ErrJSONParse,
			"failed to parse environment JSON",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	return &env, nil
}

// ListAll は全ての環境のサマリーを取得する
func (r *JSONEnvironmentRepository) ListAll(ctx context.Context) ([]repository.EnvironmentSummary, error) {
	// ディレクトリ内の全 JSON ファイルを走査
	entries, err := os.ReadDir(r.baseDir)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrFileWrite,
			"failed to read environments directory",
			map[string]any{"path": r.baseDir, "error": err.Error()},
		)
	}

	var summaries []repository.EnvironmentSummary

	for _, entry := range entries {
		// JSON ファイルのみ対象
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(r.baseDir, entry.Name())

		// ファイル読み込み
		data, err := os.ReadFile(filePath)
		if err != nil {
			// 読み込みエラーは警告してスキップ
			continue
		}

		// JSON パース
		var env model.Environment
		if err := json.Unmarshal(data, &env); err != nil {
			// パースエラーは警告してスキップ
			continue
		}

		summaries = append(summaries, repository.EnvironmentSummary{
			ID:       env.ID,
			Name:     env.Name,
			IsActive: env.IsActive,
		})
	}

	return summaries, nil
}

// GetActiveEnvironment は現在アクティブな環境を取得する
func (r *JSONEnvironmentRepository) GetActiveEnvironment(ctx context.Context) (*model.Environment, error) {
	// 全環境を取得してアクティブな環境を探す
	entries, err := os.ReadDir(r.baseDir)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrFileWrite,
			"failed to read environments directory",
			map[string]any{"path": r.baseDir, "error": err.Error()},
		)
	}

	for _, entry := range entries {
		// JSON ファイルのみ対象
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(r.baseDir, entry.Name())

		// ファイル読み込み
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		// JSON パース
		var env model.Environment
		if err := json.Unmarshal(data, &env); err != nil {
			continue
		}

		// アクティブな環境を発見
		if env.IsActive {
			return &env, nil
		}
	}

	// アクティブな環境が見つからない
	return nil, model.NewAppError(
		model.ErrNodeNotFound,
		"no active environment found",
		nil,
	)
}

// Save は環境を保存する（作成または更新）
func (r *JSONEnvironmentRepository) Save(ctx context.Context, env *model.Environment) error {
	// 環境名のバリデーション
	if len(env.Name) == 0 || len(env.Name) > 128 {
		return model.NewAppError(
			model.ErrInvalidVariableKey,
			"environment name must be 1-128 characters",
			map[string]any{"name": env.Name},
		)
	}

	// 名前の重複チェック（自分自身以外）
	summaries, err := r.ListAll(ctx)
	if err != nil {
		return err
	}

	for _, summary := range summaries {
		if summary.Name == env.Name && summary.ID != env.ID {
			return model.NewAppError(
				model.ErrDuplicateName,
				"environment name already exists",
				map[string]string{"name": env.Name},
			)
		}
	}

	// 最大件数チェック（新規作成の場合のみ）
	filePath := r.getFilePath(env.ID)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// 新規作成の場合
		if len(summaries) >= 100 {
			return model.NewAppError(
				model.ErrLimitExceeded,
				"maximum environment limit (100) exceeded",
				nil,
			)
		}
	}

	// IsSecret=false の Variable のみを JSON に保存
	filteredEnv := *env
	filteredVariables := make([]model.Variable, 0)
	for _, v := range env.Variables {
		if !v.IsSecret {
			filteredVariables = append(filteredVariables, v)
		}
	}
	filteredEnv.Variables = filteredVariables

	// JSON シリアライズ（インデント付き）
	data, err := json.MarshalIndent(filteredEnv, "", "  ")
	if err != nil {
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to serialize environment to JSON",
			map[string]any{"id": env.ID, "error": err.Error()},
		)
	}

	// アトミック書き込み: 一時ファイル → rename
	tmpPath := filePath + ".tmp"

	// 一時ファイルに書き込み
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to write temporary environment file",
			map[string]any{"path": tmpPath, "error": err.Error()},
		)
	}

	// rename でアトミックに上書き
	if err := os.Rename(tmpPath, filePath); err != nil {
		// rename 失敗時は一時ファイルを削除
		os.Remove(tmpPath)
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to save environment file",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	return nil
}

// Delete は指定された ID の環境を削除する
func (r *JSONEnvironmentRepository) Delete(ctx context.Context, id string) error {
	filePath := r.getFilePath(id)

	// ファイルの存在確認
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return model.NewAppError(
			model.ErrNodeNotFound,
			"environment not found",
			map[string]string{"id": id, "path": filePath},
		)
	}

	// ファイル削除
	if err := os.Remove(filePath); err != nil {
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to delete environment file",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	return nil
}

// SetActive は指定された ID の環境をアクティブにする
func (r *JSONEnvironmentRepository) SetActive(ctx context.Context, id string) error {
	// 指定された環境が存在するか確認
	targetEnv, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// 全環境を取得して、IsActive フラグを更新
	entries, err := os.ReadDir(r.baseDir)
	if err != nil {
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to read environments directory",
			map[string]any{"path": r.baseDir, "error": err.Error()},
		)
	}

	for _, entry := range entries {
		// JSON ファイルのみ対象
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		filePath := filepath.Join(r.baseDir, entry.Name())

		// ファイル読み込み
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		// JSON パース
		var env model.Environment
		if err := json.Unmarshal(data, &env); err != nil {
			continue
		}

		// IsActive フラグを更新
		wasActive := env.IsActive
		env.IsActive = (env.ID == id)

		// 変更があった場合のみ保存
		if wasActive != env.IsActive {
			if err := r.Save(ctx, &env); err != nil {
				return err
			}
		}
	}

	// ターゲット環境をアクティブに設定
	targetEnv.IsActive = true
	return r.Save(ctx, targetEnv)
}

// getFilePath は環境 ID からファイルパスを生成する
func (r *JSONEnvironmentRepository) getFilePath(id string) string {
	return filepath.Join(r.baseDir, fmt.Sprintf("%s.json", id))
}
