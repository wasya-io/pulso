package presentation

import (
	"api-client/internal/application/command"
	"api-client/internal/application/query"
	"context"
)

// CollectionHandler はコレクション関連の Wails バインディングを提供する
type CollectionHandler struct {
	commands *command.CollectionCommands
	queries  *query.CollectionQueries
}

// NewCollectionHandler は新しい CollectionHandler を生成する
func NewCollectionHandler(
	commands *command.CollectionCommands,
	queries *query.CollectionQueries,
) *CollectionHandler {
	return &CollectionHandler{
		commands: commands,
		queries:  queries,
	}
}

// CreateCollection はコレクションを作成する
func (h *CollectionHandler) CreateCollection(name string) command.CreateCollectionOutput {
	return h.commands.CreateCollection(context.Background(), command.CreateCollectionInput{
		Name: name,
	})
}

// CreateFolder はフォルダを作成する
func (h *CollectionHandler) CreateFolder(collectionID string, parentID string, name string) command.CreateFolderOutput {
	return h.commands.CreateFolder(context.Background(), command.CreateFolderInput{
		CollectionID: collectionID,
		ParentID:     parentID,
		Name:         name,
	})
}

// MoveNode はノードを移動する
func (h *CollectionHandler) MoveNode(collectionID string, nodeID string, newParentID string) command.MoveNodeOutput {
	return h.commands.MoveNode(context.Background(), command.MoveNodeInput{
		CollectionID: collectionID,
		NodeID:       nodeID,
		NewParentID:  newParentID,
	})
}

// ReorderNodes はノードを並び替える
func (h *CollectionHandler) ReorderNodes(collectionID string, parentID string, nodeIDs []string) command.ReorderNodesOutput {
	return h.commands.ReorderNodes(context.Background(), command.ReorderNodesInput{
		CollectionID: collectionID,
		ParentID:     parentID,
		NodeIDs:      nodeIDs,
	})
}

// DeleteCollection はコレクションを削除する
func (h *CollectionHandler) DeleteCollection(collectionID string) command.DeleteCollectionOutput {
	return h.commands.DeleteCollection(context.Background(), command.DeleteCollectionInput{
		CollectionID: collectionID,
	})
}

// SaveRequest はリクエストを保存する
func (h *CollectionHandler) SaveRequest(input command.SaveRequestInput) command.SaveRequestOutput {
	return h.commands.SaveRequest(context.Background(), input)
}

// GetCollection はコレクションを取得する
func (h *CollectionHandler) GetCollection(collectionID string) query.GetCollectionOutput {
	return h.queries.GetCollection(context.Background(), query.GetCollectionInput{
		CollectionID: collectionID,
	})
}

// ListCollections はコレクション一覧を取得する
func (h *CollectionHandler) ListCollections() query.ListCollectionsOutput {
	return h.queries.ListCollections(context.Background(), query.ListCollectionsInput{})
}
