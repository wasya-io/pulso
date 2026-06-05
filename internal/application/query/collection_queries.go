package query

import (
	"api-client/internal/domain/model"
	"api-client/internal/domain/repository"
	"context"
)

// CollectionQueries はコレクション関連のクエリを提供する
type CollectionQueries struct {
	collectionRepo repository.CollectionQueryRepository
}

// NewCollectionQueries は新しい CollectionQueries を生成する
func NewCollectionQueries(collectionRepo repository.CollectionQueryRepository) *CollectionQueries {
	return &CollectionQueries{
		collectionRepo: collectionRepo,
	}
}

// GetCollectionInput は GetCollection の入力パラメータ
type GetCollectionInput struct {
	CollectionID string `json:"collectionId"`
}

// GetCollectionOutput は GetCollection の出力
type GetCollectionOutput struct {
	Collection *model.Collection `json:"collection"`
	Error      *model.AppError   `json:"error,omitempty"`
}

// GetCollection は指定された ID のコレクションを取得する
func (q *CollectionQueries) GetCollection(ctx context.Context, input GetCollectionInput) GetCollectionOutput {
	collection, err := q.collectionRepo.FindByID(ctx, input.CollectionID)
	if err != nil {
		return GetCollectionOutput{
			Error: model.NewAppError(
				model.ErrNodeNotFound,
				"collection not found",
				map[string]string{"collectionId": input.CollectionID},
			),
		}
	}

	return GetCollectionOutput{
		Collection: collection,
	}
}

// ListCollectionsInput は ListCollections の入力パラメータ
type ListCollectionsInput struct {
	// 現時点ではフィルタリングやページネーションはサポートしない
}

// ListCollectionsOutput は ListCollections の出力
type ListCollectionsOutput struct {
	Collections []repository.CollectionSummary `json:"collections"`
	Error       *model.AppError                `json:"error,omitempty"`
}

// ListCollections は全てのコレクションのサマリーを取得する
func (q *CollectionQueries) ListCollections(ctx context.Context, input ListCollectionsInput) ListCollectionsOutput {
	collections, err := q.collectionRepo.ListAll(ctx)
	if err != nil {
		return ListCollectionsOutput{
			Error: model.NewAppError(
				model.ErrFileWrite,
				"failed to list collections",
				err,
			),
		}
	}

	return ListCollectionsOutput{
		Collections: collections,
	}
}
