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

// JSONCollectionRepository は JSON ファイルによるコレクション永続化の実装
type JSONCollectionRepository struct {
	baseDir string // コレクションを保存するディレクトリ
}

// NewJSONCollectionRepository は新しい JSONCollectionRepository を生成する
func NewJSONCollectionRepository(baseDir string) (*JSONCollectionRepository, error) {
	// ディレクトリが存在しない場合は作成
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, model.NewAppError(
			model.ErrFileWrite,
			"failed to create collections directory",
			map[string]any{"path": baseDir, "error": err.Error()},
		)
	}

	return &JSONCollectionRepository{
		baseDir: baseDir,
	}, nil
}

// FindByID は指定された ID のコレクションを取得する
func (r *JSONCollectionRepository) FindByID(ctx context.Context, id string) (*model.Collection, error) {
	filePath := r.getFilePath(id)

	// ファイルの存在確認
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, model.NewAppError(
			model.ErrNodeNotFound,
			"collection not found",
			map[string]string{"id": id, "path": filePath},
		)
	}

	// ファイル読み込み
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrFileWrite,
			"failed to read collection file",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	// JSON パース
	var collection model.Collection
	if err := json.Unmarshal(data, &collection); err != nil {
		return nil, model.NewAppError(
			model.ErrJSONParse,
			"failed to parse collection JSON",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	return &collection, nil
}

// ListAll は全てのコレクションのサマリーを取得する
func (r *JSONCollectionRepository) ListAll(ctx context.Context) ([]repository.CollectionSummary, error) {
	// ディレクトリ内の全 JSON ファイルを走査
	entries, err := os.ReadDir(r.baseDir)
	if err != nil {
		return nil, model.NewAppError(
			model.ErrFileWrite,
			"failed to read collections directory",
			map[string]any{"path": r.baseDir, "error": err.Error()},
		)
	}

	var summaries []repository.CollectionSummary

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
		var collection model.Collection
		if err := json.Unmarshal(data, &collection); err != nil {
			// パースエラーは警告してスキップ
			continue
		}

		// ノード数をカウント
		nodeCount := r.countNodes(collection.RootNodes)

		summaries = append(summaries, repository.CollectionSummary{
			ID:        collection.ID,
			Name:      collection.Name,
			NodeCount: nodeCount,
		})
	}

	return summaries, nil
}

// Save はコレクションを保存する（作成または更新）
func (r *JSONCollectionRepository) Save(ctx context.Context, collection *model.Collection) error {
	// コレクション名のバリデーション
	if err := collection.ValidateCollectionName(); err != nil {
		return err
	}

	filePath := r.getFilePath(collection.ID)

	// JSON シリアライズ（インデント付き）
	data, err := json.MarshalIndent(collection, "", "  ")
	if err != nil {
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to serialize collection to JSON",
			map[string]any{"id": collection.ID, "error": err.Error()},
		)
	}

	// アトミック書き込み: 一時ファイル → rename
	tmpPath := filePath + ".tmp"

	// 一時ファイルに書き込み
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to write temporary collection file",
			map[string]any{"path": tmpPath, "error": err.Error()},
		)
	}

	// rename でアトミックに上書き
	if err := os.Rename(tmpPath, filePath); err != nil {
		// rename 失敗時は一時ファイルを削除
		os.Remove(tmpPath)
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to save collection file",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	return nil
}

// Delete は指定された ID のコレクションを削除する
func (r *JSONCollectionRepository) Delete(ctx context.Context, id string) error {
	filePath := r.getFilePath(id)

	// ファイルの存在確認
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return model.NewAppError(
			model.ErrNodeNotFound,
			"collection not found",
			map[string]string{"id": id, "path": filePath},
		)
	}

	// ファイル削除
	if err := os.Remove(filePath); err != nil {
		return model.NewAppError(
			model.ErrFileWrite,
			"failed to delete collection file",
			map[string]any{"path": filePath, "error": err.Error()},
		)
	}

	return nil
}

// getFilePath はコレクション ID からファイルパスを生成する
func (r *JSONCollectionRepository) getFilePath(id string) string {
	return filepath.Join(r.baseDir, fmt.Sprintf("%s.json", id))
}

// countNodes はノードツリーの総ノード数をカウントする
func (r *JSONCollectionRepository) countNodes(nodes []model.Node) int {
	count := len(nodes)
	for _, node := range nodes {
		if node.Type == model.NodeTypeFolder && len(node.Children) > 0 {
			count += r.countNodes(node.Children)
		}
	}
	return count
}
