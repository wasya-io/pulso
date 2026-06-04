package persistence

import (
	"api-client/internal/domain/model"
	"api-client/internal/pkg/uuid"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestNewJSONCollectionRepository_CreatesDirectory はディレクトリが存在しない場合に作成されることを検証する
func TestNewJSONCollectionRepository_CreatesDirectory(t *testing.T) {
	// テスト用の一時ディレクトリ
	tmpDir := t.TempDir()
	baseDir := filepath.Join(tmpDir, "collections")

	repo, err := NewJSONCollectionRepository(baseDir)
	if err != nil {
		t.Fatalf("NewJSONCollectionRepository failed: %v", err)
	}

	if repo == nil {
		t.Fatal("repository is nil")
	}

	// ディレクトリが作成されていることを確認
	if _, err := os.Stat(baseDir); os.IsNotExist(err) {
		t.Errorf("base directory was not created: %s", baseDir)
	}
}

// TestSaveAndFindByID_ValidCollection はコレクションの保存と取得が正しく動作することを検証する
func TestSaveAndFindByID_ValidCollection(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	// テスト用コレクションを作成
	id, _ := uuid.New()
	now := time.Now()
	collection := &model.Collection{
		ID:        id,
		Name:      "Test Collection",
		Variables: []model.Variable{},
		RootNodes: []model.Node{},
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 保存
	if err := repo.Save(ctx, collection); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 取得
	retrieved, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}

	// 検証
	if retrieved.ID != collection.ID {
		t.Errorf("ID mismatch: got %s, want %s", retrieved.ID, collection.ID)
	}
	if retrieved.Name != collection.Name {
		t.Errorf("Name mismatch: got %s, want %s", retrieved.Name, collection.Name)
	}
}

// TestSave_AtomicWrite は一時ファイル経由のアトミック書き込みが動作することを検証する
func TestSave_AtomicWrite(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	id, _ := uuid.New()
	collection := &model.Collection{
		ID:        id,
		Name:      "Atomic Test",
		Variables: []model.Variable{},
		RootNodes: []model.Node{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 保存
	if err := repo.Save(ctx, collection); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 一時ファイルが残っていないことを確認
	tmpPath := filepath.Join(tmpDir, id+".json.tmp")
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Errorf("temporary file still exists: %s", tmpPath)
	}

	// 本体ファイルが存在することを確認
	finalPath := filepath.Join(tmpDir, id+".json")
	if _, err := os.Stat(finalPath); os.IsNotExist(err) {
		t.Errorf("final file does not exist: %s", finalPath)
	}
}

// TestSave_Update は既存のコレクションを更新できることを検証する
func TestSave_Update(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	id, _ := uuid.New()
	collection := &model.Collection{
		ID:        id,
		Name:      "Original Name",
		Variables: []model.Variable{},
		RootNodes: []model.Node{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 初回保存
	if err := repo.Save(ctx, collection); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 更新
	collection.Name = "Updated Name"
	collection.UpdatedAt = time.Now()
	if err := repo.Save(ctx, collection); err != nil {
		t.Fatalf("Save (update) failed: %v", err)
	}

	// 取得して確認
	retrieved, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}

	if retrieved.Name != "Updated Name" {
		t.Errorf("Name was not updated: got %s, want Updated Name", retrieved.Name)
	}
}

// TestSave_InvalidCollectionName は無効なコレクション名でエラーを返すことを検証する
func TestSave_InvalidCollectionName(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	id, _ := uuid.New()
	collection := &model.Collection{
		ID:        id,
		Name:      "", // 空の名前は無効
		Variables: []model.Variable{},
		RootNodes: []model.Node{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 保存してエラーを期待
	err := repo.Save(ctx, collection)
	if err == nil {
		t.Fatal("Save should fail with invalid collection name")
	}

	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("error is not AppError: %T", err)
	}

	if appErr.Code != model.ErrLimitExceeded {
		t.Errorf("error code mismatch: got %s, want %s", appErr.Code, model.ErrLimitExceeded)
	}
}

// TestFindByID_NotFound は存在しないコレクションの取得でエラーを返すことを検証する
func TestFindByID_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	nonExistentID := "non-existent-id"

	_, err := repo.FindByID(ctx, nonExistentID)
	if err == nil {
		t.Fatal("FindByID should fail for non-existent collection")
	}

	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("error is not AppError: %T", err)
	}

	if appErr.Code != model.ErrNodeNotFound {
		t.Errorf("error code mismatch: got %s, want %s", appErr.Code, model.ErrNodeNotFound)
	}
}

// TestFindByID_JSONParseError は不正な JSON ファイルでパースエラーを返すことを検証する
func TestFindByID_JSONParseError(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	// 不正な JSON ファイルを作成
	id := "invalid-json-id"
	filePath := filepath.Join(tmpDir, id+".json")
	invalidJSON := []byte(`{"id": "invalid-json-id", "name": "Test", invalid}`)
	if err := os.WriteFile(filePath, invalidJSON, 0644); err != nil {
		t.Fatalf("Failed to write invalid JSON: %v", err)
	}

	_, err := repo.FindByID(ctx, id)
	if err == nil {
		t.Fatal("FindByID should fail with invalid JSON")
	}

	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("error is not AppError: %T", err)
	}

	if appErr.Code != model.ErrJSONParse {
		t.Errorf("error code mismatch: got %s, want %s", appErr.Code, model.ErrJSONParse)
	}

	// エラー詳細にファイルパスが含まれることを確認
	details, ok := appErr.Details.(map[string]any)
	if !ok {
		t.Fatal("error details is not a map")
	}

	if path, ok := details["path"].(string); !ok || path != filePath {
		t.Errorf("error details should contain file path: got %v", details)
	}
}

// TestListAll_EmptyDirectory は空のディレクトリで空のリストを返すことを検証する
func TestListAll_EmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	summaries, err := repo.ListAll(ctx)
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}

	if len(summaries) != 0 {
		t.Errorf("ListAll should return empty slice: got %d items", len(summaries))
	}
}

// TestListAll_MultipleCollections は複数のコレクションが取得できることを検証する
func TestListAll_MultipleCollections(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	// 複数のコレクションを保存
	collections := []*model.Collection{
		{
			ID:        "col-1",
			Name:      "Collection 1",
			Variables: []model.Variable{},
			RootNodes: []model.Node{},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "col-2",
			Name:      "Collection 2",
			Variables: []model.Variable{},
			RootNodes: []model.Node{
				{ID: "node-1", Name: "Node 1", Type: model.NodeTypeRequest},
				{ID: "node-2", Name: "Node 2", Type: model.NodeTypeFolder, Children: []model.Node{}},
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "col-3",
			Name:      "Collection 3",
			Variables: []model.Variable{},
			RootNodes: []model.Node{
				{ID: "node-3", Name: "Node 3", Type: model.NodeTypeRequest},
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	for _, col := range collections {
		if err := repo.Save(ctx, col); err != nil {
			t.Fatalf("Save failed: %v", err)
		}
	}

	// 一覧取得
	summaries, err := repo.ListAll(ctx)
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}

	if len(summaries) != 3 {
		t.Errorf("ListAll should return 3 items: got %d", len(summaries))
	}

	// 各コレクションのサマリーを検証
	summaryMap := make(map[string]int)
	for _, summary := range summaries {
		summaryMap[summary.ID] = summary.NodeCount
	}

	if summaryMap["col-1"] != 0 {
		t.Errorf("col-1 node count should be 0: got %d", summaryMap["col-1"])
	}
	if summaryMap["col-2"] != 2 {
		t.Errorf("col-2 node count should be 2: got %d", summaryMap["col-2"])
	}
	if summaryMap["col-3"] != 1 {
		t.Errorf("col-3 node count should be 1: got %d", summaryMap["col-3"])
	}
}

// TestListAll_SkipsInvalidFiles は不正なファイルをスキップすることを検証する
func TestListAll_SkipsInvalidFiles(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	// 正常なコレクションを保存
	validCollection := &model.Collection{
		ID:        "valid-col",
		Name:      "Valid Collection",
		Variables: []model.Variable{},
		RootNodes: []model.Node{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := repo.Save(ctx, validCollection); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 不正な JSON ファイルを作成
	invalidPath := filepath.Join(tmpDir, "invalid.json")
	if err := os.WriteFile(invalidPath, []byte(`{invalid json}`), 0644); err != nil {
		t.Fatalf("Failed to write invalid file: %v", err)
	}

	// JSON でないファイルを作成
	nonJSONPath := filepath.Join(tmpDir, "readme.txt")
	if err := os.WriteFile(nonJSONPath, []byte("This is not JSON"), 0644); err != nil {
		t.Fatalf("Failed to write non-JSON file: %v", err)
	}

	// サブディレクトリを作成
	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdirectory: %v", err)
	}

	// 一覧取得
	summaries, err := repo.ListAll(ctx)
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}

	// 正常なコレクションのみ含まれることを確認
	if len(summaries) != 1 {
		t.Errorf("ListAll should return 1 valid item: got %d", len(summaries))
	}

	if summaries[0].ID != "valid-col" {
		t.Errorf("Unexpected collection ID: got %s, want valid-col", summaries[0].ID)
	}
}

// TestListAll_NodeCount は深くネストされたノードを正しくカウントすることを検証する
func TestListAll_NodeCount(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	// ネストされたノードを持つコレクションを作成
	collection := &model.Collection{
		ID:        "nested-col",
		Name:      "Nested Collection",
		Variables: []model.Variable{},
		RootNodes: []model.Node{
			{
				ID:   "folder-1",
				Name: "Folder 1",
				Type: model.NodeTypeFolder,
				Children: []model.Node{
					{ID: "req-1", Name: "Request 1", Type: model.NodeTypeRequest},
					{
						ID:   "folder-2",
						Name: "Folder 2",
						Type: model.NodeTypeFolder,
						Children: []model.Node{
							{ID: "req-2", Name: "Request 2", Type: model.NodeTypeRequest},
							{ID: "req-3", Name: "Request 3", Type: model.NodeTypeRequest},
						},
					},
				},
			},
			{ID: "req-4", Name: "Request 4", Type: model.NodeTypeRequest},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repo.Save(ctx, collection); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 一覧取得
	summaries, err := repo.ListAll(ctx)
	if err != nil {
		t.Fatalf("ListAll failed: %v", err)
	}

	if len(summaries) != 1 {
		t.Fatalf("ListAll should return 1 item: got %d", len(summaries))
	}

	// ノード数の検証
	// folder-1 (1) + req-1 (1) + folder-2 (1) + req-2 (1) + req-3 (1) + req-4 (1) = 6
	expectedNodeCount := 6
	if summaries[0].NodeCount != expectedNodeCount {
		t.Errorf("NodeCount mismatch: got %d, want %d", summaries[0].NodeCount, expectedNodeCount)
	}
}

// TestDelete_ValidCollection はコレクションの削除が正しく動作することを検証する
func TestDelete_ValidCollection(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	// コレクションを保存
	id, _ := uuid.New()
	collection := &model.Collection{
		ID:        id,
		Name:      "To Be Deleted",
		Variables: []model.Variable{},
		RootNodes: []model.Node{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repo.Save(ctx, collection); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 削除
	if err := repo.Delete(ctx, id); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// ファイルが削除されていることを確認
	filePath := filepath.Join(tmpDir, id+".json")
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Errorf("file still exists after deletion: %s", filePath)
	}

	// 取得してエラーを確認
	_, err := repo.FindByID(ctx, id)
	if err == nil {
		t.Fatal("FindByID should fail after deletion")
	}
}

// TestDelete_NotFound は存在しないコレクションの削除でエラーを返すことを検証する
func TestDelete_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	nonExistentID := "non-existent-id"

	err := repo.Delete(ctx, nonExistentID)
	if err == nil {
		t.Fatal("Delete should fail for non-existent collection")
	}

	appErr, ok := err.(*model.AppError)
	if !ok {
		t.Fatalf("error is not AppError: %T", err)
	}

	if appErr.Code != model.ErrNodeNotFound {
		t.Errorf("error code mismatch: got %s, want %s", appErr.Code, model.ErrNodeNotFound)
	}
}

// TestSaveAndFindByID_ComplexCollection は複雑なコレクションのラウンドトリップを検証する
func TestSaveAndFindByID_ComplexCollection(t *testing.T) {
	tmpDir := t.TempDir()
	repo, _ := NewJSONCollectionRepository(tmpDir)
	ctx := context.Background()

	// 複雑なコレクションを作成
	id, _ := uuid.New()
	collection := &model.Collection{
		ID:   id,
		Name: "Complex Collection",
		Variables: []model.Variable{
			{Key: "base_url", Value: "https://api.example.com", IsSecret: false, Scope: model.ScopeCollection},
			{Key: "api_key", Value: "secret123", IsSecret: true, Scope: model.ScopeCollection},
		},
		RootNodes: []model.Node{
			{
				ID:   "folder-1",
				Name: "Auth",
				Type: model.NodeTypeFolder,
				Variables: []model.Variable{
					{Key: "token", Value: "bearer-token", IsSecret: false, Scope: model.ScopeFolder},
				},
				Children: []model.Node{
					{
						ID:   "req-1",
						Name: "Login",
						Type: model.NodeTypeRequest,
						Request: &model.Request{
							ID:     "req-1",
							Name:   "Login",
							Method: model.MethodPOST,
							URL:    "{{base_url}}/auth/login",
							Headers: []model.KeyValue{
								{Key: "Content-Type", Value: "application/json", Enabled: true},
							},
							QueryParams: []model.KeyValue{},
							Body: &model.RequestBody{
								ContentType: model.ContentTypeJSON,
								Content:     `{"username":"user","password":"pass"}`,
							},
							Auth: &model.AuthConfig{
								Type: model.AuthTypeNone,
							},
							Variables:   []model.Variable{},
							Tests:       []model.Assertion{},
							PreRequests: []model.PreRequestRef{},
							Extractions: []model.ExtractionRule{},
							TimeoutMs:   30000,
						},
					},
				},
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 保存
	if err := repo.Save(ctx, collection); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 取得
	retrieved, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID failed: %v", err)
	}

	// JSON でラウンドトリップして比較
	original, _ := json.Marshal(collection)
	retrieved2, _ := json.Marshal(retrieved)

	var originalMap, retrievedMap map[string]any
	json.Unmarshal(original, &originalMap)
	json.Unmarshal(retrieved2, &retrievedMap)

	// 主要なフィールドを検証
	if retrieved.ID != collection.ID {
		t.Errorf("ID mismatch")
	}
	if retrieved.Name != collection.Name {
		t.Errorf("Name mismatch")
	}
	if len(retrieved.Variables) != len(collection.Variables) {
		t.Errorf("Variables count mismatch: got %d, want %d", len(retrieved.Variables), len(collection.Variables))
	}
	if len(retrieved.RootNodes) != len(collection.RootNodes) {
		t.Errorf("RootNodes count mismatch")
	}
	if retrieved.RootNodes[0].Type != model.NodeTypeFolder {
		t.Errorf("Root node type mismatch")
	}
	if len(retrieved.RootNodes[0].Children) != 1 {
		t.Errorf("Children count mismatch")
	}
}
