package model

import (
	"strings"
	"time"

	"api-client/internal/pkg/uuid"
)

const (
	MaxTreeDepth           = 50
	MinCollectionNameLen   = 1
	MaxCollectionNameLen   = 128
	MinNodeNameLen         = 1
	MaxNodeNameLen         = 128
)

// Collection は API リクエストをグループ化するツリー構造の単位
type Collection struct {
	ID        string     `json:"id"`        // UUID v4
	Name      string     `json:"name"`      // 1〜128文字
	Variables []Variable `json:"variables"` // Collection スコープ変数
	RootNodes []Node     `json:"nodes"`
	TimeoutMs int        `json:"timeoutMs"` // デフォルトタイムアウト（0 = システムデフォルト）
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// Node はコレクション内のフォルダまたはリクエストを表す
type Node struct {
	ID        string     `json:"id"`        // UUID v4
	Name      string     `json:"name"`
	Type      NodeType   `json:"type"`      // "folder" | "request"
	Variables []Variable `json:"variables"` // Folder スコープ変数
	TimeoutMs int        `json:"timeoutMs"` // フォルダのデフォルトタイムアウト（0 = 親を継承）
	Children  []Node     `json:"children"`  // Folder の場合のみ
	Request   *Request   `json:"request"`   // Request の場合のみ
	SortOrder int        `json:"sortOrder"`
}

// NodeType はノードのタイプを表す
type NodeType string

const (
	NodeTypeFolder  NodeType = "folder"
	NodeTypeRequest NodeType = "request"
)

// ValidateName はコレクション名またはノード名をバリデーションする
func ValidateName(name string, minLen, maxLen int) *AppError {
	nameLen := len([]rune(name))
	if nameLen < minLen || nameLen > maxLen {
		return NewAppError(
			ErrLimitExceeded,
			"name length must be between "+string(rune(minLen))+" and "+string(rune(maxLen))+" characters",
			map[string]any{"name": name, "length": nameLen},
		)
	}
	return nil
}

// AddFolder はコレクションに新しいフォルダを追加する
// parentID が空文字列の場合はルートに追加する
func (c *Collection) AddFolder(name string, parentID string) (*Node, *AppError) {
	// ノード名バリデーション
	if err := ValidateName(name, MinNodeNameLen, MaxNodeNameLen); err != nil {
		return nil, err
	}

	// UUID 生成
	id, genErr := uuid.New()
	if genErr != nil {
		return nil, NewAppError(ErrLimitExceeded, "failed to generate node ID", genErr)
	}

	folder := &Node{
		ID:        id,
		Name:      name,
		Type:      NodeTypeFolder,
		Variables: []Variable{},
		Children:  []Node{},
		SortOrder: 0,
	}

	// ルートに追加する場合
	if parentID == "" {
		folder.SortOrder = len(c.RootNodes)
		c.RootNodes = append(c.RootNodes, *folder)
		c.UpdatedAt = time.Now()
		return folder, nil
	}

	// 親ノードを検索して追加
	parent, depth := c.findNode(parentID, c.RootNodes, 0)
	if parent == nil {
		return nil, NewAppError(
			ErrNodeNotFound,
			"parent node not found",
			map[string]string{"parentID": parentID},
		)
	}

	// 親ノードがリクエストの場合はエラー
	if parent.Type != NodeTypeFolder {
		return nil, NewAppError(
			ErrLimitExceeded,
			"cannot add folder to request node",
			map[string]string{"parentID": parentID},
		)
	}

	// 深度チェック（親の深度 + 1 が上限を超えないか）
	if depth+1 >= MaxTreeDepth {
		return nil, NewAppError(
			ErrDepthExceeded,
			"maximum tree depth exceeded",
			map[string]int{"maxDepth": MaxTreeDepth, "currentDepth": depth + 1},
		)
	}

	folder.SortOrder = len(parent.Children)
	parent.Children = append(parent.Children, *folder)
	c.UpdatedAt = time.Now()

	return folder, nil
}

// AddRequest はコレクションに新しいリクエストノードを追加する
// parentID が空文字列の場合はルートに追加する
func (c *Collection) AddRequest(name string, parentID string, request *Request) (*Node, *AppError) {
	// ノード名バリデーション
	if err := ValidateName(name, MinNodeNameLen, MaxNodeNameLen); err != nil {
		return nil, err
	}

	// UUID 生成
	id, genErr := uuid.New()
	if genErr != nil {
		return nil, NewAppError(ErrLimitExceeded, "failed to generate node ID", genErr)
	}

	reqNode := &Node{
		ID:        id,
		Name:      name,
		Type:      NodeTypeRequest,
		Variables: []Variable{},
		Children:  nil,
		Request:   request,
		SortOrder: 0,
	}

	// ルートに追加する場合
	if parentID == "" {
		reqNode.SortOrder = len(c.RootNodes)
		c.RootNodes = append(c.RootNodes, *reqNode)
		c.UpdatedAt = time.Now()
		return reqNode, nil
	}

	// 親ノードを検索して追加
	parent, depth := c.findNode(parentID, c.RootNodes, 0)
	if parent == nil {
		return nil, NewAppError(
			ErrNodeNotFound,
			"parent node not found",
			map[string]string{"parentID": parentID},
		)
	}

	// 親ノードがリクエストの場合はエラー
	if parent.Type != NodeTypeFolder {
		return nil, NewAppError(
			ErrLimitExceeded,
			"cannot add request to request node",
			map[string]string{"parentID": parentID},
		)
	}

	// 深度チェック
	if depth+1 >= MaxTreeDepth {
		return nil, NewAppError(
			ErrDepthExceeded,
			"maximum tree depth exceeded",
			map[string]int{"maxDepth": MaxTreeDepth, "currentDepth": depth + 1},
		)
	}

	reqNode.SortOrder = len(parent.Children)
	parent.Children = append(parent.Children, *reqNode)
	c.UpdatedAt = time.Now()

	return reqNode, nil
}

// UpdateRequest は既存のリクエストノードの内容（名前・リクエスト）を更新する
func (c *Collection) UpdateRequest(nodeID string, name string, request *Request) *AppError {
	if err := ValidateName(name, MinNodeNameLen, MaxNodeNameLen); err != nil {
		return err
	}
	if updated := c.updateRequestInNodes(nodeID, name, request, &c.RootNodes); !updated {
		return NewAppError(ErrNodeNotFound, "node not found", map[string]string{"nodeID": nodeID})
	}
	c.UpdatedAt = time.Now()
	return nil
}

func (c *Collection) updateRequestInNodes(nodeID string, name string, request *Request, nodes *[]Node) bool {
	for i := range *nodes {
		if (*nodes)[i].ID == nodeID {
			if (*nodes)[i].Type != NodeTypeRequest {
				return false
			}
			(*nodes)[i].Name = name
			(*nodes)[i].Request = request
			return true
		}
		if (*nodes)[i].Type == NodeTypeFolder && len((*nodes)[i].Children) > 0 {
			if c.updateRequestInNodes(nodeID, name, request, &(*nodes)[i].Children) {
				return true
			}
		}
	}
	return false
}

// MoveNode はノードを別の親に移動する
func (c *Collection) MoveNode(nodeID string, newParentID string) *AppError {
	// まず移動対象ノードを検索（削除前に検証するため）
	nodeToMove, _ := c.findNode(nodeID, c.RootNodes, 0)
	if nodeToMove == nil {
		return NewAppError(
			ErrNodeNotFound,
			"node not found",
			map[string]string{"nodeID": nodeID},
		)
	}

	// ルートに移動する場合の検証
	if newParentID == "" {
		// 循環参照はルートへの移動では発生しないのでスキップ
		// ノードを削除して移動
		node, removed := c.removeNode(nodeID, &c.RootNodes)
		if !removed {
			// 理論上は到達しないはずだが、念のため
			return NewAppError(
				ErrNodeNotFound,
				"node not found during removal",
				map[string]string{"nodeID": nodeID},
			)
		}
		node.SortOrder = len(c.RootNodes)
		c.RootNodes = append(c.RootNodes, *node)
		c.UpdatedAt = time.Now()
		return nil
	}

	// 循環参照チェック（削除前に行う）
	if c.isDescendant(newParentID, nodeToMove) {
		return NewAppError(
			ErrCircularReference,
			"circular reference detected: cannot move node to its descendant",
			map[string]string{"nodeID": nodeID, "newParentID": newParentID},
		)
	}

	// 新しい親ノードを検索
	newParent, depth := c.findNode(newParentID, c.RootNodes, 0)
	if newParent == nil {
		return NewAppError(
			ErrNodeNotFound,
			"new parent node not found",
			map[string]string{"newParentID": newParentID},
		)
	}

	// 新しい親がリクエストの場合はエラー
	if newParent.Type != NodeTypeFolder {
		return NewAppError(
			ErrLimitExceeded,
			"cannot move node to request node",
			map[string]string{"newParentID": newParentID},
		)
	}

	// 深度チェック（移動後のサブツリー全体の深度）
	maxSubtreeDepth := c.getMaxDepth(nodeToMove, 0)
	if depth+1+maxSubtreeDepth >= MaxTreeDepth {
		return NewAppError(
			ErrDepthExceeded,
			"maximum tree depth exceeded after move",
			map[string]int{"maxDepth": MaxTreeDepth, "resultingDepth": depth + 1 + maxSubtreeDepth},
		)
	}

	// 全ての検証が通ったのでノードを削除して移動
	node, removed := c.removeNode(nodeID, &c.RootNodes)
	if !removed {
		// 理論上は到達しないはずだが、念のため
		return NewAppError(
			ErrNodeNotFound,
			"node not found during removal",
			map[string]string{"nodeID": nodeID},
		)
	}

	// 削除後に親ノードを再検索（削除によりポインタが無効になる可能性があるため）
	newParent, _ = c.findNode(newParentID, c.RootNodes, 0)
	if newParent == nil {
		// 理論上は到達しないはずだが、念のためロールバック
		node.SortOrder = len(c.RootNodes)
		c.RootNodes = append(c.RootNodes, *node)
		return NewAppError(
			ErrNodeNotFound,
			"new parent node not found after removal",
			map[string]string{"newParentID": newParentID},
		)
	}

	node.SortOrder = len(newParent.Children)
	newParent.Children = append(newParent.Children, *node)
	c.UpdatedAt = time.Now()

	return nil
}

// ReorderNodes は同一階層内のノードを並び替える
// nodeIDs は新しい順序でのノード ID リスト
// parentID が空文字列の場合はルートレベルのノードを並び替える
func (c *Collection) ReorderNodes(parentID string, nodeIDs []string) *AppError {
	var targetNodes *[]Node

	// 対象ノードリストを取得
	if parentID == "" {
		targetNodes = &c.RootNodes
	} else {
		parent, _ := c.findNode(parentID, c.RootNodes, 0)
		if parent == nil {
			return NewAppError(
				ErrNodeNotFound,
				"parent node not found",
				map[string]string{"parentID": parentID},
			)
		}
		if parent.Type != NodeTypeFolder {
			return NewAppError(
				ErrLimitExceeded,
				"parent is not a folder",
				map[string]string{"parentID": parentID},
			)
		}
		targetNodes = &parent.Children
	}

	// 既存ノード数と指定された ID 数が一致するか確認
	if len(*targetNodes) != len(nodeIDs) {
		return NewAppError(
			ErrLimitExceeded,
			"nodeIDs count mismatch",
			map[string]int{"expected": len(*targetNodes), "got": len(nodeIDs)},
		)
	}

	// ノード ID マップを作成
	nodeMap := make(map[string]*Node)
	for i := range *targetNodes {
		nodeMap[(*targetNodes)[i].ID] = &(*targetNodes)[i]
	}

	// 新しい順序でノードを並び替え
	newNodes := make([]Node, 0, len(nodeIDs))
	for i, id := range nodeIDs {
		node, exists := nodeMap[id]
		if !exists {
			return NewAppError(
				ErrNodeNotFound,
				"node not found in target level",
				map[string]string{"nodeID": id, "parentID": parentID},
			)
		}
		// SortOrder を更新
		nodeCopy := *node
		nodeCopy.SortOrder = i
		newNodes = append(newNodes, nodeCopy)
	}

	*targetNodes = newNodes
	c.UpdatedAt = time.Now()

	return nil
}

// findNode はツリー内から指定された ID のノードを検索し、ノードと深度を返す
func (c *Collection) findNode(id string, nodes []Node, depth int) (*Node, int) {
	for i := range nodes {
		if nodes[i].ID == id {
			return &nodes[i], depth
		}
		if nodes[i].Type == NodeTypeFolder && len(nodes[i].Children) > 0 {
			if found, foundDepth := c.findNode(id, nodes[i].Children, depth+1); found != nil {
				return found, foundDepth
			}
		}
	}
	return nil, 0
}

// removeNode はツリーから指定された ID のノードを削除し、削除されたノードと成功フラグを返す
func (c *Collection) removeNode(id string, nodes *[]Node) (*Node, bool) {
	for i := range *nodes {
		if (*nodes)[i].ID == id {
			removed := (*nodes)[i]
			*nodes = append((*nodes)[:i], (*nodes)[i+1:]...)
			// SortOrder を再計算
			for j := range *nodes {
				(*nodes)[j].SortOrder = j
			}
			return &removed, true
		}
		if (*nodes)[i].Type == NodeTypeFolder && len((*nodes)[i].Children) > 0 {
			if node, removed := c.removeNode(id, &(*nodes)[i].Children); removed {
				return node, true
			}
		}
	}
	return nil, false
}

// isDescendant は targetID が ancestor の子孫であるかをチェックする
func (c *Collection) isDescendant(targetID string, ancestor *Node) bool {
	if ancestor.Type != NodeTypeFolder {
		return false
	}
	for i := range ancestor.Children {
		if ancestor.Children[i].ID == targetID {
			return true
		}
		if c.isDescendant(targetID, &ancestor.Children[i]) {
			return true
		}
	}
	return false
}

// getMaxDepth はノードのサブツリーの最大深度を取得する
func (c *Collection) getMaxDepth(node *Node, currentDepth int) int {
	if node.Type != NodeTypeFolder || len(node.Children) == 0 {
		return currentDepth
	}
	maxDepth := currentDepth
	for i := range node.Children {
		depth := c.getMaxDepth(&node.Children[i], currentDepth+1)
		if depth > maxDepth {
			maxDepth = depth
		}
	}
	return maxDepth
}

// DeleteNode はコレクションから指定された ID のノードを削除する（子孫も含む）
func (c *Collection) DeleteNode(nodeID string) *AppError {
	_, removed := c.removeNode(nodeID, &c.RootNodes)
	if !removed {
		return NewAppError(
			ErrNodeNotFound,
			"node not found",
			map[string]string{"nodeID": nodeID},
		)
	}
	c.UpdatedAt = time.Now()
	return nil
}

// ValidateCollectionName はコレクション名をバリデーションする
func (c *Collection) ValidateCollectionName() *AppError {
	name := strings.TrimSpace(c.Name)
	if name == "" || len([]rune(name)) < MinCollectionNameLen || len([]rune(name)) > MaxCollectionNameLen {
		return NewAppError(
			ErrLimitExceeded,
			"collection name must be between 1 and 128 characters",
			map[string]any{"name": c.Name, "length": len([]rune(c.Name))},
		)
	}
	return nil
}
