package command

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"api-client/internal/pkg/uuid"
	"context"
	"time"
)

// CollectionCommands はコレクション関連のコマンドを提供する
type CollectionCommands struct {
	collectionRepo repository.CollectionCommandRepository
	queryRepo      repository.CollectionQueryRepository
}

// NewCollectionCommands は新しい CollectionCommands を生成する
func NewCollectionCommands(
	collectionRepo repository.CollectionCommandRepository,
	queryRepo repository.CollectionQueryRepository,
) *CollectionCommands {
	return &CollectionCommands{
		collectionRepo: collectionRepo,
		queryRepo:      queryRepo,
	}
}

// CreateCollectionInput は CreateCollection の入力パラメータ
type CreateCollectionInput struct {
	Name string `json:"name"`
}

// CreateCollectionOutput は CreateCollection の出力
type CreateCollectionOutput struct {
	Collection *model.Collection `json:"collection"`
	Error      *model.AppError   `json:"error,omitempty"`
}

// CreateCollection は新しいコレクションを作成する
func (c *CollectionCommands) CreateCollection(ctx context.Context, input CreateCollectionInput) CreateCollectionOutput {
	// UUID 生成
	id, err := uuid.New()
	if err != nil {
		return CreateCollectionOutput{
			Error: model.NewAppError(
				model.ErrLimitExceeded,
				"failed to generate collection ID",
				err,
			),
		}
	}

	// コレクションを作成
	now := time.Now()
	collection := &model.Collection{
		ID:        id,
		Name:      input.Name,
		Variables: []model.Variable{},
		RootNodes: []model.Node{},
		CreatedAt: now,
		UpdatedAt: now,
	}

	// コレクション名をバリデーション
	if validationErr := collection.ValidateCollectionName(); validationErr != nil {
		return CreateCollectionOutput{
			Error: validationErr,
		}
	}

	// 保存
	if saveErr := c.collectionRepo.Save(ctx, collection); saveErr != nil {
		return CreateCollectionOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save collection",
				saveErr,
			),
		}
	}

	return CreateCollectionOutput{
		Collection: collection,
	}
}

// CreateFolderInput は CreateFolder の入力パラメータ
type CreateFolderInput struct {
	CollectionID string `json:"collectionId"`
	ParentID     string `json:"parentId"` // 空文字列の場合はルートに追加
	Name         string `json:"name"`
}

// CreateFolderOutput は CreateFolder の出力
type CreateFolderOutput struct {
	Node  *model.Node     `json:"node"`
	Error *model.AppError `json:"error,omitempty"`
}

// CreateFolder はコレクション内に新しいフォルダを作成する
func (c *CollectionCommands) CreateFolder(ctx context.Context, input CreateFolderInput) CreateFolderOutput {
	// コレクションを取得
	collection, err := c.queryRepo.FindByID(ctx, input.CollectionID)
	if err != nil {
		return CreateFolderOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"collection not found",
				map[string]string{"collectionId": input.CollectionID},
			),
		}
	}

	// フォルダを追加
	node, addErr := collection.AddFolder(input.Name, input.ParentID)
	if addErr != nil {
		return CreateFolderOutput{
			Error: addErr,
		}
	}

	// コレクションを保存
	if saveErr := c.collectionRepo.Save(ctx, collection); saveErr != nil {
		return CreateFolderOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save collection",
				saveErr,
			),
		}
	}

	return CreateFolderOutput{
		Node: node,
	}
}

// MoveNodeInput は MoveNode の入力パラメータ
type MoveNodeInput struct {
	CollectionID  string `json:"collectionId"`
	NodeID        string `json:"nodeId"`
	NewParentID   string `json:"newParentId"` // 空文字列の場合はルートに移動
}

// MoveNodeOutput は MoveNode の出力
type MoveNodeOutput struct {
	Success bool            `json:"success"`
	Error   *model.AppError `json:"error,omitempty"`
}

// MoveNode はノードを別の親に移動する
func (c *CollectionCommands) MoveNode(ctx context.Context, input MoveNodeInput) MoveNodeOutput {
	// コレクションを取得
	collection, err := c.queryRepo.FindByID(ctx, input.CollectionID)
	if err != nil {
		return MoveNodeOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"collection not found",
				map[string]string{"collectionId": input.CollectionID},
			),
		}
	}

	// ノードを移動
	if moveErr := collection.MoveNode(input.NodeID, input.NewParentID); moveErr != nil {
		return MoveNodeOutput{
			Error: moveErr,
		}
	}

	// コレクションを保存
	if saveErr := c.collectionRepo.Save(ctx, collection); saveErr != nil {
		return MoveNodeOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save collection",
				saveErr,
			),
		}
	}

	return MoveNodeOutput{
		Success: true,
	}
}

// ReorderNodesInput は ReorderNodes の入力パラメータ
type ReorderNodesInput struct {
	CollectionID string   `json:"collectionId"`
	ParentID     string   `json:"parentId"` // 空文字列の場合はルートレベル
	NodeIDs      []string `json:"nodeIds"`  // 新しい順序でのノード ID リスト
}

// ReorderNodesOutput は ReorderNodes の出力
type ReorderNodesOutput struct {
	Success bool            `json:"success"`
	Error   *model.AppError `json:"error,omitempty"`
}

// ReorderNodes は同一階層内のノードを並び替える
func (c *CollectionCommands) ReorderNodes(ctx context.Context, input ReorderNodesInput) ReorderNodesOutput {
	// コレクションを取得
	collection, err := c.queryRepo.FindByID(ctx, input.CollectionID)
	if err != nil {
		return ReorderNodesOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"collection not found",
				map[string]string{"collectionId": input.CollectionID},
			),
		}
	}

	// ノードを並び替え
	if reorderErr := collection.ReorderNodes(input.ParentID, input.NodeIDs); reorderErr != nil {
		return ReorderNodesOutput{
			Error: reorderErr,
		}
	}

	// コレクションを保存
	if saveErr := c.collectionRepo.Save(ctx, collection); saveErr != nil {
		return ReorderNodesOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save collection",
				saveErr,
			),
		}
	}

	return ReorderNodesOutput{
		Success: true,
	}
}

// DeleteCollectionInput は DeleteCollection の入力パラメータ
type DeleteCollectionInput struct {
	CollectionID string `json:"collectionId"`
}

// DeleteCollectionOutput は DeleteCollection の出力
type DeleteCollectionOutput struct {
	Success bool            `json:"success"`
	Error   *model.AppError `json:"error,omitempty"`
}

// DeleteCollection はコレクションを削除する
func (c *CollectionCommands) DeleteCollection(ctx context.Context, input DeleteCollectionInput) DeleteCollectionOutput {
	// コレクションを削除
	if err := c.collectionRepo.Delete(ctx, input.CollectionID); err != nil {
		return DeleteCollectionOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to delete collection",
				err,
			),
		}
	}

	return DeleteCollectionOutput{
		Success: true,
	}
}

// DeleteNodeInput は DeleteNode の入力パラメータ
type DeleteNodeInput struct {
	CollectionID string `json:"collectionId"`
	NodeID       string `json:"nodeId"`
}

// DeleteNodeOutput は DeleteNode の出力
type DeleteNodeOutput struct {
	Success bool            `json:"success"`
	Error   *model.AppError `json:"error,omitempty"`
}

// DeleteNode はコレクション内のノードを削除する（フォルダの場合は子孫も含む）
func (c *CollectionCommands) DeleteNode(ctx context.Context, input DeleteNodeInput) DeleteNodeOutput {
	collection, err := c.queryRepo.FindByID(ctx, input.CollectionID)
	if err != nil {
		return DeleteNodeOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"collection not found",
				map[string]string{"collectionId": input.CollectionID},
			),
		}
	}

	if deleteErr := collection.DeleteNode(input.NodeID); deleteErr != nil {
		return DeleteNodeOutput{Error: deleteErr}
	}

	if saveErr := c.collectionRepo.Save(ctx, collection); saveErr != nil {
		return DeleteNodeOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save collection",
				saveErr,
			),
		}
	}

	return DeleteNodeOutput{Success: true}
}

// UpdateRequestInput は UpdateRequest の入力パラメータ
type UpdateRequestInput struct {
	CollectionID string         `json:"collectionId"`
	NodeID       string         `json:"nodeId"`
	Name         string         `json:"name"`
	Request      *model.Request `json:"request"`
}

// UpdateRequestOutput は UpdateRequest の出力
type UpdateRequestOutput struct {
	Success bool            `json:"success"`
	Error   *model.AppError `json:"error,omitempty"`
}

// UpdateRequest は既存のリクエストノードを上書き更新する
func (c *CollectionCommands) UpdateRequest(ctx context.Context, input UpdateRequestInput) UpdateRequestOutput {
	collection, err := c.queryRepo.FindByID(ctx, input.CollectionID)
	if err != nil {
		return UpdateRequestOutput{
			Error: model.NewAppError(model.ErrNodeNotFound, "collection not found",
				map[string]string{"collectionId": input.CollectionID}),
		}
	}

	if updateErr := collection.UpdateRequest(input.NodeID, input.Name, input.Request); updateErr != nil {
		return UpdateRequestOutput{Error: updateErr}
	}

	if saveErr := c.collectionRepo.Save(ctx, collection); saveErr != nil {
		return UpdateRequestOutput{
			Error: model.NewAppError(model.ErrFileWrite, "failed to save collection", saveErr),
		}
	}

	return UpdateRequestOutput{Success: true}
}

// SaveRequestInput は SaveRequest の入力パラメータ
type SaveRequestInput struct {
	CollectionID string          `json:"collectionId"`
	ParentID     string          `json:"parentId"` // 空文字列の場合はルートに追加
	Name         string          `json:"name"`
	Request      *model.Request  `json:"request"`
}

// SaveRequestOutput は SaveRequest の出力
type SaveRequestOutput struct {
	Node  *model.Node     `json:"node"`
	Error *model.AppError `json:"error,omitempty"`
}

// SaveRequest はリクエストを保存する
func (c *CollectionCommands) SaveRequest(ctx context.Context, input SaveRequestInput) SaveRequestOutput {
	// コレクションを取得
	collection, err := c.queryRepo.FindByID(ctx, input.CollectionID)
	if err != nil {
		return SaveRequestOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"collection not found",
				map[string]string{"collectionId": input.CollectionID},
			),
		}
	}

	// リクエストノードを追加
	node, addErr := collection.AddRequest(input.Name, input.ParentID, input.Request)
	if addErr != nil {
		return SaveRequestOutput{
			Error: addErr,
		}
	}

	// コレクションを保存
	if saveErr := c.collectionRepo.Save(ctx, collection); saveErr != nil {
		return SaveRequestOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to save collection",
				saveErr,
			),
		}
	}

	return SaveRequestOutput{
		Node: node,
	}
}
