package command

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"context"
	"testing"
)

// MockCollectionCommandRepository は CollectionCommandRepository のモック実装
type MockCollectionCommandRepository struct {
	SaveFunc   func(ctx context.Context, collection *model.Collection) error
	DeleteFunc func(ctx context.Context, id string) error
}

func (m *MockCollectionCommandRepository) Save(ctx context.Context, collection *model.Collection) error {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, collection)
	}
	return nil
}

func (m *MockCollectionCommandRepository) Delete(ctx context.Context, id string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

// MockCollectionQueryRepository は CollectionQueryRepository のモック実装
type MockCollectionQueryRepository struct {
	FindByIDFunc func(ctx context.Context, id string) (*model.Collection, error)
	ListAllFunc  func(ctx context.Context) ([]repository.CollectionSummary, error)
}

func (m *MockCollectionQueryRepository) FindByID(ctx context.Context, id string) (*model.Collection, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, model.NewAppError(model.ErrNodeNotFound, "collection not found", nil)
}

func (m *MockCollectionQueryRepository) ListAll(ctx context.Context) ([]repository.CollectionSummary, error) {
	if m.ListAllFunc != nil {
		return m.ListAllFunc(ctx)
	}
	return []repository.CollectionSummary{}, nil
}

// TestCreateCollection はコレクション作成のテスト
func TestCreateCollection(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系: コレクションが正しく作成される", func(t *testing.T) {
		var savedCollection *model.Collection

		mockCommandRepo := &MockCollectionCommandRepository{
			SaveFunc: func(ctx context.Context, collection *model.Collection) error {
				savedCollection = collection
				return nil
			},
		}

		mockQueryRepo := &MockCollectionQueryRepository{}

		commands := NewCollectionCommands(mockCommandRepo, mockQueryRepo)

		input := CreateCollectionInput{
			Name: "Test Collection",
		}

		output := commands.CreateCollection(ctx, input)

		// エラーがないことを確認
		if output.Error != nil {
			t.Errorf("expected no error, got: %v", output.Error)
		}

		// コレクションが返されることを確認
		if output.Collection == nil {
			t.Fatal("expected collection to be returned")
		}

		// コレクション名が正しいことを確認
		if output.Collection.Name != "Test Collection" {
			t.Errorf("expected name 'Test Collection', got: %s", output.Collection.Name)
		}

		// コレクション ID が生成されていることを確認
		if output.Collection.ID == "" {
			t.Error("expected collection ID to be generated")
		}

		// 保存されたコレクションが正しいことを確認
		if savedCollection == nil {
			t.Fatal("expected collection to be saved")
		}

		if savedCollection.Name != "Test Collection" {
			t.Errorf("expected saved collection name 'Test Collection', got: %s", savedCollection.Name)
		}
	})

	t.Run("異常系: コレクション名が空", func(t *testing.T) {
		mockCommandRepo := &MockCollectionCommandRepository{}
		mockQueryRepo := &MockCollectionQueryRepository{}

		commands := NewCollectionCommands(mockCommandRepo, mockQueryRepo)

		input := CreateCollectionInput{
			Name: "",
		}

		output := commands.CreateCollection(ctx, input)

		// エラーが返されることを確認
		if output.Error == nil {
			t.Error("expected error for empty collection name")
		}

		// エラーコードが正しいことを確認
		if output.Error.Code != model.ErrLimitExceeded {
			t.Errorf("expected error code %s, got: %s", model.ErrLimitExceeded, output.Error.Code)
		}
	})

	t.Run("異常系: コレクション名が長すぎる", func(t *testing.T) {
		mockCommandRepo := &MockCollectionCommandRepository{}
		mockQueryRepo := &MockCollectionQueryRepository{}

		commands := NewCollectionCommands(mockCommandRepo, mockQueryRepo)

		// 129文字の名前を作成
		longName := ""
		for i := 0; i < 129; i++ {
			longName += "a"
		}

		input := CreateCollectionInput{
			Name: longName,
		}

		output := commands.CreateCollection(ctx, input)

		// エラーが返されることを確認
		if output.Error == nil {
			t.Error("expected error for long collection name")
		}

		// エラーコードが正しいことを確認
		if output.Error.Code != model.ErrLimitExceeded {
			t.Errorf("expected error code %s, got: %s", model.ErrLimitExceeded, output.Error.Code)
		}
	})
}

// TestCreateFolder はフォルダ作成のテスト
func TestCreateFolder(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系: ルートにフォルダが作成される", func(t *testing.T) {
		collection := &model.Collection{
			ID:        "test-collection-id",
			Name:      "Test Collection",
			Variables: []model.Variable{},
			RootNodes: []model.Node{},
		}

		mockCommandRepo := &MockCollectionCommandRepository{
			SaveFunc: func(ctx context.Context, c *model.Collection) error {
				return nil
			},
		}

		mockQueryRepo := &MockCollectionQueryRepository{
			FindByIDFunc: func(ctx context.Context, id string) (*model.Collection, error) {
				if id == "test-collection-id" {
					return collection, nil
				}
				return nil, model.NewAppError(model.ErrNodeNotFound, "collection not found", nil)
			},
		}

		commands := NewCollectionCommands(mockCommandRepo, mockQueryRepo)

		input := CreateFolderInput{
			CollectionID: "test-collection-id",
			ParentID:     "", // ルートに追加
			Name:         "Test Folder",
		}

		output := commands.CreateFolder(ctx, input)

		// エラーがないことを確認
		if output.Error != nil {
			t.Errorf("expected no error, got: %v", output.Error)
		}

		// フォルダが返されることを確認
		if output.Node == nil {
			t.Fatal("expected folder node to be returned")
		}

		// フォルダ名が正しいことを確認
		if output.Node.Name != "Test Folder" {
			t.Errorf("expected name 'Test Folder', got: %s", output.Node.Name)
		}

		// フォルダタイプが正しいことを確認
		if output.Node.Type != model.NodeTypeFolder {
			t.Errorf("expected type 'folder', got: %s", output.Node.Type)
		}

		// コレクションのルートノードに追加されていることを確認
		if len(collection.RootNodes) != 1 {
			t.Errorf("expected 1 root node, got: %d", len(collection.RootNodes))
		}
	})

	t.Run("異常系: コレクションが存在しない", func(t *testing.T) {
		mockCommandRepo := &MockCollectionCommandRepository{}

		mockQueryRepo := &MockCollectionQueryRepository{
			FindByIDFunc: func(ctx context.Context, id string) (*model.Collection, error) {
				return nil, model.NewAppError(model.ErrNodeNotFound, "collection not found", nil)
			},
		}

		commands := NewCollectionCommands(mockCommandRepo, mockQueryRepo)

		input := CreateFolderInput{
			CollectionID: "non-existent-id",
			ParentID:     "",
			Name:         "Test Folder",
		}

		output := commands.CreateFolder(ctx, input)

		// エラーが返されることを確認
		if output.Error == nil {
			t.Error("expected error for non-existent collection")
		}

		// エラーコードが正しいことを確認
		if output.Error.Code != model.ErrNodeNotFound {
			t.Errorf("expected error code %s, got: %s", model.ErrNodeNotFound, output.Error.Code)
		}
	})
}
