package main

import (
	"api-client/internal/application/command"
	"api-client/internal/application/query"
	"api-client/internal/domain/service"
	"api-client/internal/infrastructure/http"
	"api-client/internal/infrastructure/persistence"
	"api-client/internal/infrastructure/sqlite"
	"api-client/internal/presentation"
	"context"
	"log"
)

// App struct
type App struct {
	ctx context.Context

	// Handlers (Wails バインディング)
	CollectionHandler  *presentation.CollectionHandler
	RequestHandler     *presentation.RequestHandler
	EnvironmentHandler *presentation.EnvironmentHandler
	HistoryHandler     *presentation.HistoryHandler
	RunnerHandler      *presentation.RunnerHandler
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// SQLite 接続とマイグレーション
	if err := a.initializeDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// DI ワイヤリング
	a.wireHandlers()
}

// initializeDatabase は SQLite 接続とマイグレーションを実行する
func (a *App) initializeDatabase() error {
	// SQLite 接続は各リポジトリで必要になるため、ここでグローバル接続を作成
	// （実際には各リポジトリが Connection を共有する）
	_, err := sqlite.NewConnection("")
	if err != nil {
		return err
	}
	return nil
}

// wireHandlers は全 Handler の DI ワイヤリングを構築する
func (a *App) wireHandlers() {
	// SQLite 接続を作成
	conn, err := sqlite.NewConnection("")
	if err != nil {
		log.Fatalf("Failed to create SQLite connection: %v", err)
	}

	// Infrastructure 層: リポジトリ実装
	collectionRepo, err := persistence.NewJSONCollectionRepository("./collections")
	if err != nil {
		log.Fatalf("Failed to create collection repository: %v", err)
	}
	
	environmentRepo, err := persistence.NewJSONEnvironmentRepository("./environments")
	if err != nil {
		log.Fatalf("Failed to create environment repository: %v", err)
	}
	
	secretRepo := persistence.NewSQLiteSecretRepository(conn.DB())
	historyRepo := persistence.NewSQLiteHistoryRepository(conn.DB())
	httpClient := http.NewClient()

	// Domain 層: サービス
	variableResolver := service.NewVariableResolver()
	testRunner := service.NewTestRunner()
	requestResolver := command.NewRequestResolver(collectionRepo)
	requestEngine := service.NewRequestEngine(httpClient, requestResolver)
	collectionRunner := service.NewCollectionRunner(requestEngine)

	// Application 層: Command
	collectionCommands := command.NewCollectionCommands(collectionRepo, collectionRepo)
	requestCommands := command.NewRequestCommands(
		requestEngine,
		historyRepo,
		collectionRepo,
		environmentRepo,
		secretRepo,
	)
	environmentCommands := command.NewEnvironmentCommands(
		environmentRepo,
		environmentRepo,
		secretRepo,
	)

	// Application 層: Query
	collectionQueries := query.NewCollectionQueries(collectionRepo)
	environmentQueries := query.NewEnvironmentQueries(
		environmentRepo,
		secretRepo,
		collectionRepo,
	)
	historyQueries := query.NewHistoryQueries(historyRepo)

	// Presentation 層: Handler
	a.CollectionHandler = presentation.NewCollectionHandler(collectionCommands, collectionQueries)
	a.RequestHandler = presentation.NewRequestHandler(requestCommands)
	a.EnvironmentHandler = presentation.NewEnvironmentHandler(environmentCommands, environmentQueries)
	a.HistoryHandler = presentation.NewHistoryHandler(historyQueries)
	a.RunnerHandler = presentation.NewRunnerHandler(collectionRunner)

	// 使用されていない変数の警告を回避（将来的に使用される）
	_ = variableResolver
	_ = testRunner
}
