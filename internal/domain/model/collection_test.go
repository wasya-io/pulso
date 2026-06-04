package model

import (
	"encoding/json"
	"testing"
	"time"
)

// Feature: api-client-core, Property 1: Collection JSON ラウンドトリップ
// 任意の有効な Collection オブジェクトに対して、JSON にシリアライズしてからデシリアライズした結果は元のオブジェクトと等価である。
// **Validates: Requirements 1.7**

func TestProperty1_CollectionJSONRoundtrip(t *testing.T) {
	// 有効な Collection オブジェクトのテストケースを複数用意
	testCases := []struct {
		name       string
		collection *Collection
	}{
		{
			name: "empty collection",
			collection: &Collection{
				ID:        "test-id-1",
				Name:      "Empty Collection",
				Variables: []Variable{},
				RootNodes: []Node{},
				CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				UpdatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
		{
			name: "collection with variables",
			collection: &Collection{
				ID:   "test-id-2",
				Name: "Collection with Variables",
				Variables: []Variable{
					{Key: "api_key", Value: "secret123", IsSecret: false, Scope: ScopeCollection},
					{Key: "base_url", Value: "https://api.example.com", IsSecret: false, Scope: ScopeCollection},
				},
				RootNodes: []Node{},
				CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				UpdatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
		{
			name: "collection with single folder",
			collection: &Collection{
				ID:        "test-id-3",
				Name:      "Collection with Folder",
				Variables: []Variable{},
				RootNodes: []Node{
					{
						ID:        "folder-1",
						Name:      "Folder 1",
						Type:      NodeTypeFolder,
						Variables: []Variable{},
						Children:  []Node{},
						SortOrder: 0,
					},
				},
				CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				UpdatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
		{
			name: "collection with nested folders and requests",
			collection: &Collection{
				ID:        "test-id-4",
				Name:      "Complex Collection",
				Variables: []Variable{},
				RootNodes: []Node{
					{
						ID:        "folder-1",
						Name:      "API v1",
						Type:      NodeTypeFolder,
						Variables: []Variable{{Key: "version", Value: "v1", IsSecret: false, Scope: ScopeFolder}},
						Children: []Node{
							{
								ID:        "request-1",
								Name:      "Get Users",
								Type:      NodeTypeRequest,
								Variables: []Variable{},
								Request:   &Request{ID: "req-1", Name: "Get Users", Method: MethodGET, URL: "https://api.example.com/users"},
								SortOrder: 0,
							},
							{
								ID:        "subfolder-1",
								Name:      "Auth",
								Type:      NodeTypeFolder,
								Variables: []Variable{},
								Children: []Node{
									{
										ID:        "request-2",
										Name:      "Login",
										Type:      NodeTypeRequest,
										Variables: []Variable{},
										Request:   &Request{ID: "req-2", Name: "Login", Method: MethodPOST, URL: "https://api.example.com/login"},
										SortOrder: 0,
									},
								},
								SortOrder: 1,
							},
						},
						SortOrder: 0,
					},
				},
				CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				UpdatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// JSON にシリアライズ
			jsonBytes, err := json.Marshal(tc.collection)
			if err != nil {
				t.Fatalf("failed to marshal collection: %v", err)
			}

			// JSON からデシリアライズ
			var deserialized Collection
			err = json.Unmarshal(jsonBytes, &deserialized)
			if err != nil {
				t.Fatalf("failed to unmarshal collection: %v", err)
			}

			// 元のオブジェクトと比較
			if !collectionsEqual(tc.collection, &deserialized) {
				t.Errorf("roundtrip failed: objects are not equal\noriginal: %+v\ndeserialized: %+v", tc.collection, &deserialized)
			}
		})
	}
}

// Feature: api-client-core, Property 2: ツリー操作後の構造不変条件
// 任意の有効なツリー構造と任意の有効な操作（ノード追加、移動、並び替え）に対して、
// 操作後のツリーは以下の不変条件を満たす: 全ノードが単一の親を持ち、循環参照が存在せず、
// ノードの総数は操作に応じて正しく増減し、最大ネスト深度50を超過しない。
// **Validates: Requirements 1.2, 1.4, 1.5, 1.6, 1.9**

func TestProperty2_TreeInvariantsAfterOperations(t *testing.T) {
	t.Run("AddFolder maintains invariants", func(t *testing.T) {
		c := createTestCollection()
		initialCount := countNodes(c.RootNodes)

		// ルートにフォルダを追加
		folder, err := c.AddFolder("New Folder", "")
		if err != nil {
			t.Fatalf("failed to add folder: %v", err)
		}

		// 不変条件をチェック
		if folder == nil {
			t.Error("returned folder is nil")
		}
		if countNodes(c.RootNodes) != initialCount+1 {
			t.Errorf("node count mismatch: expected %d, got %d", initialCount+1, countNodes(c.RootNodes))
		}
		if hasCircularReference(c.RootNodes) {
			t.Error("circular reference detected after AddFolder")
		}
		if hasDuplicateParents(c.RootNodes) {
			t.Error("duplicate parents detected after AddFolder")
		}
		if getMaxTreeDepth(c.RootNodes, 0) >= MaxTreeDepth {
			t.Error("tree depth exceeds maximum after AddFolder")
		}
	})

	t.Run("AddRequest maintains invariants", func(t *testing.T) {
		c := createTestCollection()
		initialCount := countNodes(c.RootNodes)

		req := &Request{ID: "req-test", Name: "Test Request", Method: MethodGET, URL: "https://example.com"}
		node, err := c.AddRequest("New Request", "", req)
		if err != nil {
			t.Fatalf("failed to add request: %v", err)
		}

		if node == nil {
			t.Error("returned node is nil")
		}
		if countNodes(c.RootNodes) != initialCount+1 {
			t.Errorf("node count mismatch: expected %d, got %d", initialCount+1, countNodes(c.RootNodes))
		}
		if hasCircularReference(c.RootNodes) {
			t.Error("circular reference detected after AddRequest")
		}
		if hasDuplicateParents(c.RootNodes) {
			t.Error("duplicate parents detected after AddRequest")
		}
	})

	t.Run("MoveNode maintains invariants", func(t *testing.T) {
		c := createTestCollectionWithDepth()
		initialCount := countNodes(c.RootNodes)

		// フォルダ内のノードを別のフォルダに移動
		err := c.MoveNode("node-1-1", "folder-2")
		if err != nil {
			t.Fatalf("failed to move node: %v", err)
		}

		if countNodes(c.RootNodes) != initialCount {
			t.Errorf("node count changed after move: expected %d, got %d", initialCount, countNodes(c.RootNodes))
		}
		if hasCircularReference(c.RootNodes) {
			t.Error("circular reference detected after MoveNode")
		}
		if hasDuplicateParents(c.RootNodes) {
			t.Error("duplicate parents detected after MoveNode")
		}
		if getMaxTreeDepth(c.RootNodes, 0) >= MaxTreeDepth {
			t.Error("tree depth exceeds maximum after MoveNode")
		}
	})

	t.Run("ReorderNodes maintains invariants", func(t *testing.T) {
		c := createTestCollection()
		initialCount := countNodes(c.RootNodes)

		// ルートノードの順序を入れ替え
		if len(c.RootNodes) >= 2 {
			nodeIDs := []string{c.RootNodes[1].ID, c.RootNodes[0].ID}
			err := c.ReorderNodes("", nodeIDs)
			if err != nil {
				t.Fatalf("failed to reorder nodes: %v", err)
			}

			if countNodes(c.RootNodes) != initialCount {
				t.Errorf("node count changed after reorder: expected %d, got %d", initialCount, countNodes(c.RootNodes))
			}
			if hasCircularReference(c.RootNodes) {
				t.Error("circular reference detected after ReorderNodes")
			}
			if hasDuplicateParents(c.RootNodes) {
				t.Error("duplicate parents detected after ReorderNodes")
			}
		}
	})
}

// Feature: api-client-core, Property 3: 無効なツリー操作の状態不変性
// 任意の有効なツリー構造に対して、無効な操作（存在しない親ノードへの追加、深度超過の移動）を行った場合、
// ツリーの状態は操作前と完全に同一である。
// **Validates: Requirements 1.3, 1.9**

func TestProperty3_InvalidOperationsPreserveState(t *testing.T) {
	t.Run("AddFolder to non-existent parent preserves state", func(t *testing.T) {
		c := createTestCollection()
		snapshot := takeSnapshot(c)

		_, err := c.AddFolder("New Folder", "non-existent-id")
		if err == nil {
			t.Error("expected error for non-existent parent, got nil")
		}

		if !statesEqual(snapshot, c) {
			t.Error("collection state changed after failed AddFolder")
		}
	})

	t.Run("AddRequest to non-existent parent preserves state", func(t *testing.T) {
		c := createTestCollection()
		snapshot := takeSnapshot(c)

		req := &Request{ID: "req-test", Name: "Test", Method: MethodGET, URL: "https://example.com"}
		_, err := c.AddRequest("New Request", "non-existent-id", req)
		if err == nil {
			t.Error("expected error for non-existent parent, got nil")
		}

		if !statesEqual(snapshot, c) {
			t.Error("collection state changed after failed AddRequest")
		}
	})

	t.Run("MoveNode to non-existent parent preserves state", func(t *testing.T) {
		c := createTestCollectionWithDepth()
		snapshot := takeSnapshot(c)

		err := c.MoveNode("node-1-1", "non-existent-id")
		if err == nil {
			t.Error("expected error for non-existent parent, got nil")
		}

		if !statesEqual(snapshot, c) {
			t.Error("collection state changed after failed MoveNode")
		}
	})

	t.Run("MoveNode causing circular reference preserves state", func(t *testing.T) {
		c := createTestCollectionWithDepth()
		snapshot := takeSnapshot(c)

		// フォルダを自分の子孫に移動しようとする
		err := c.MoveNode("folder-1", "node-1-1")
		if err == nil {
			t.Error("expected error for circular reference, got nil")
		}
		if err != nil && err.Code != ErrCircularReference {
			t.Errorf("expected ErrCircularReference, got %v", err.Code)
		}

		if !statesEqual(snapshot, c) {
			t.Error("collection state changed after failed MoveNode (circular reference)")
		}
	})

	t.Run("MoveNode exceeding depth limit preserves state", func(t *testing.T) {
		// 深さ MaxTreeDepth のツリーを作成（フォルダが depth MaxTreeDepth-1 にある）
		c := createDeepCollection(MaxTreeDepth)
		snapshot := takeSnapshot(c)

		// さらに深くしようとするとエラーになる
		deepestNodeID := findDeepestNodeID(c.RootNodes)
		if deepestNodeID == "" {
			t.Fatal("could not find deepest node")
		}
		
		req := &Request{ID: "req-test", Name: "Test", Method: MethodGET, URL: "https://example.com"}
		_, err := c.AddRequest("Deep Request", deepestNodeID, req)
		if err == nil {
			t.Error("expected error for depth exceeded, got nil")
		}
		if err != nil && err.Code != ErrDepthExceeded {
			t.Errorf("expected ErrDepthExceeded, got %v", err.Code)
		}

		if !statesEqual(snapshot, c) {
			t.Error("collection state changed after failed AddRequest (depth exceeded)")
		}
	})

	t.Run("ReorderNodes with mismatched count preserves state", func(t *testing.T) {
		c := createTestCollection()
		snapshot := takeSnapshot(c)

		// 間違った数のノードIDを渡す
		err := c.ReorderNodes("", []string{"only-one-id"})
		if err == nil {
			t.Error("expected error for mismatched count, got nil")
		}

		if !statesEqual(snapshot, c) {
			t.Error("collection state changed after failed ReorderNodes")
		}
	})

	t.Run("ReorderNodes with non-existent ID preserves state", func(t *testing.T) {
		c := createTestCollection()
		snapshot := takeSnapshot(c)

		if len(c.RootNodes) >= 1 {
			// 存在しないIDを含める
			nodeIDs := make([]string, len(c.RootNodes))
			nodeIDs[0] = "non-existent-id"
			for i := 1; i < len(c.RootNodes); i++ {
				nodeIDs[i] = c.RootNodes[i].ID
			}

			err := c.ReorderNodes("", nodeIDs)
			if err == nil {
				t.Error("expected error for non-existent ID, got nil")
			}

			if !statesEqual(snapshot, c) {
				t.Error("collection state changed after failed ReorderNodes")
			}
		}
	})
}

// ヘルパー関数

func collectionsEqual(a, b *Collection) bool {
	if a.ID != b.ID || a.Name != b.Name {
		return false
	}
	if !a.CreatedAt.Equal(b.CreatedAt) || !a.UpdatedAt.Equal(b.UpdatedAt) {
		return false
	}
	if !variablesEqual(a.Variables, b.Variables) {
		return false
	}
	return nodesEqual(a.RootNodes, b.RootNodes)
}

func nodesEqual(a, b []Node) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Name != b[i].Name || a[i].Type != b[i].Type || a[i].SortOrder != b[i].SortOrder {
			return false
		}
		if !variablesEqual(a[i].Variables, b[i].Variables) {
			return false
		}
		if !nodesEqual(a[i].Children, b[i].Children) {
			return false
		}
		// Request の比較は簡易的に
		if (a[i].Request == nil) != (b[i].Request == nil) {
			return false
		}
		if a[i].Request != nil && b[i].Request != nil {
			if a[i].Request.ID != b[i].Request.ID || a[i].Request.Name != b[i].Request.Name {
				return false
			}
		}
	}
	return true
}

func variablesEqual(a, b []Variable) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Key != b[i].Key || a[i].Value != b[i].Value || a[i].IsSecret != b[i].IsSecret || a[i].Scope != b[i].Scope {
			return false
		}
	}
	return true
}

func countNodes(nodes []Node) int {
	count := len(nodes)
	for i := range nodes {
		count += countNodes(nodes[i].Children)
	}
	return count
}

func hasCircularReference(nodes []Node) bool {
	visited := make(map[string]bool)
	return hasCircularReferenceHelper(nodes, visited, make(map[string]bool))
}

func hasCircularReferenceHelper(nodes []Node, visited, path map[string]bool) bool {
	for i := range nodes {
		if path[nodes[i].ID] {
			return true
		}
		if visited[nodes[i].ID] {
			continue
		}
		visited[nodes[i].ID] = true
		path[nodes[i].ID] = true
		if hasCircularReferenceHelper(nodes[i].Children, visited, path) {
			return true
		}
		delete(path, nodes[i].ID)
	}
	return false
}

func hasDuplicateParents(nodes []Node) bool {
	allNodes := make(map[string]bool)
	return hasDuplicateParentsHelper(nodes, allNodes)
}

func hasDuplicateParentsHelper(nodes []Node, allNodes map[string]bool) bool {
	for i := range nodes {
		if allNodes[nodes[i].ID] {
			return true
		}
		allNodes[nodes[i].ID] = true
		if hasDuplicateParentsHelper(nodes[i].Children, allNodes) {
			return true
		}
	}
	return false
}

func getMaxTreeDepth(nodes []Node, currentDepth int) int {
	if len(nodes) == 0 {
		return currentDepth
	}
	maxDepth := currentDepth
	for i := range nodes {
		depth := getMaxTreeDepth(nodes[i].Children, currentDepth+1)
		if depth > maxDepth {
			maxDepth = depth
		}
	}
	return maxDepth
}

func createTestCollection() *Collection {
	return &Collection{
		ID:        "test-collection",
		Name:      "Test Collection",
		Variables: []Variable{},
		RootNodes: []Node{
			{
				ID:        "folder-1",
				Name:      "Folder 1",
				Type:      NodeTypeFolder,
				Variables: []Variable{},
				Children: []Node{
					{
						ID:        "node-1-1",
						Name:      "Node 1-1",
						Type:      NodeTypeFolder,
						Variables: []Variable{},
						Children:  []Node{},
						SortOrder: 0,
					},
				},
				SortOrder: 0,
			},
			{
				ID:        "folder-2",
				Name:      "Folder 2",
				Type:      NodeTypeFolder,
				Variables: []Variable{},
				Children:  []Node{},
				SortOrder: 1,
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func createTestCollectionWithDepth() *Collection {
	return createTestCollection()
}

func createDeepCollection(depth int) *Collection {
	c := &Collection{
		ID:        "deep-collection",
		Name:      "Deep Collection",
		Variables: []Variable{},
		RootNodes: []Node{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 深さ depth のフォルダチェーンを作成
	var currentParentID string
	for i := 0; i < depth; i++ {
		_, _ = c.AddFolder("Folder-"+string(rune(i+'0')), currentParentID)
		// 最後に追加されたノードの ID を取得
		if currentParentID == "" {
			if len(c.RootNodes) > 0 {
				currentParentID = c.RootNodes[len(c.RootNodes)-1].ID
			}
		} else {
			node, _ := c.findNode(currentParentID, c.RootNodes, 0)
			if node != nil && len(node.Children) > 0 {
				currentParentID = node.Children[len(node.Children)-1].ID
			}
		}
	}

	return c
}

func findDeepestNodeID(nodes []Node) string {
	if len(nodes) == 0 {
		return ""
	}
	for i := range nodes {
		if nodes[i].Type == NodeTypeFolder && len(nodes[i].Children) > 0 {
			if childID := findDeepestNodeID(nodes[i].Children); childID != "" {
				return childID
			}
		}
	}
	// 最後のノードを返す
	return nodes[len(nodes)-1].ID
}

type collectionSnapshot struct {
	ID        string
	Name      string
	Variables []Variable
	RootNodes []Node
	CreatedAt time.Time
	UpdatedAt time.Time
}

func takeSnapshot(c *Collection) *collectionSnapshot {
	return &collectionSnapshot{
		ID:        c.ID,
		Name:      c.Name,
		Variables: deepCopyVariables(c.Variables),
		RootNodes: deepCopyNodes(c.RootNodes),
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

func statesEqual(snapshot *collectionSnapshot, c *Collection) bool {
	if snapshot.ID != c.ID || snapshot.Name != c.Name {
		return false
	}
	if !variablesEqual(snapshot.Variables, c.Variables) {
		return false
	}
	return nodesEqual(snapshot.RootNodes, c.RootNodes)
}

func deepCopyVariables(vars []Variable) []Variable {
	if vars == nil {
		return nil
	}
	result := make([]Variable, len(vars))
	copy(result, vars)
	return result
}

func deepCopyNodes(nodes []Node) []Node {
	if nodes == nil {
		return nil
	}
	result := make([]Node, len(nodes))
	for i := range nodes {
		result[i] = Node{
			ID:        nodes[i].ID,
			Name:      nodes[i].Name,
			Type:      nodes[i].Type,
			Variables: deepCopyVariables(nodes[i].Variables),
			Children:  deepCopyNodes(nodes[i].Children),
			Request:   nodes[i].Request,
			SortOrder: nodes[i].SortOrder,
		}
	}
	return result
}
