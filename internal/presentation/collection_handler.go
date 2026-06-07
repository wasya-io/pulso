package presentation

import (
	"api-client/internal/application/command"
	"api-client/internal/application/query"
	"context"
	"log"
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
	log.Printf("[CollectionHandler] CreateFolder called: collectionID=%s, parentID=%q, name=%s", collectionID, parentID, name)
	result := h.commands.CreateFolder(context.Background(), command.CreateFolderInput{
		CollectionID: collectionID,
		ParentID:     parentID,
		Name:         name,
	})
	if result.Error != nil {
		log.Printf("[CollectionHandler] CreateFolder error: %+v", result.Error)
	} else {
		log.Printf("[CollectionHandler] CreateFolder success: nodeID=%s", result.Node.ID)
	}
	return result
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

// UpdateRequest は既存のリクエストノードを上書き更新する
func (h *CollectionHandler) UpdateRequest(input command.UpdateRequestInput) command.UpdateRequestOutput {
	log.Printf("[CollectionHandler] UpdateRequest called: collectionID=%s, nodeID=%s, name=%s",
		input.CollectionID, input.NodeID, input.Name)
	result := h.commands.UpdateRequest(context.Background(), input)
	if result.Error != nil {
		log.Printf("[CollectionHandler] UpdateRequest error: %+v", result.Error)
	} else {
		log.Printf("[CollectionHandler] UpdateRequest success")
	}
	return result
}

// DeleteNode はコレクション内のノードを削除する
func (h *CollectionHandler) DeleteNode(collectionID string, nodeID string) command.DeleteNodeOutput {
	log.Printf("[CollectionHandler] DeleteNode called: collectionID=%s, nodeID=%s", collectionID, nodeID)
	result := h.commands.DeleteNode(context.Background(), command.DeleteNodeInput{
		CollectionID: collectionID,
		NodeID:       nodeID,
	})
	if result.Error != nil {
		log.Printf("[CollectionHandler] DeleteNode error: %+v", result.Error)
	} else {
		log.Printf("[CollectionHandler] DeleteNode success")
	}
	return result
}

// GetCollection はコレクションを取得する
func (h *CollectionHandler) GetCollection(collectionID string) query.GetCollectionOutput {
	log.Printf("[CollectionHandler] GetCollection called: collectionID=%s", collectionID)
	result := h.queries.GetCollection(context.Background(), query.GetCollectionInput{
		CollectionID: collectionID,
	})
	if result.Error != nil {
		log.Printf("[CollectionHandler] GetCollection error: %+v", result.Error)
	} else if result.Collection != nil {
		log.Printf("[CollectionHandler] GetCollection success: name=%s, nodeCount=%d",
			result.Collection.Name, len(result.Collection.RootNodes))
	}
	return result
}

// ListCollections はコレクション一覧を取得する
func (h *CollectionHandler) ListCollections() query.ListCollectionsOutput {
	return h.queries.ListCollections(context.Background(), query.ListCollectionsInput{})
}
