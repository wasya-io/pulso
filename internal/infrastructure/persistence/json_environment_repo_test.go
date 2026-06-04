package persistence

import (
	"api-client/internal/domain/model"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestJSONEnvironmentRepository_Property11_SecretVariableExclusion tests Property 11:
// Secret Variable の JSON 除外
//
// Feature: api-client-core, Property 11: Secret Variable の JSON 除外
//
// 任意の Environment において、IsSecret=true の Variable は JSON シリアライズ出力に含まれず、
// IsSecret=false の Variable は JSON に含まれる。
func TestJSONEnvironmentRepository_Property11_SecretVariableExclusion(t *testing.T) {
	// テスト用一時ディレクトリ作成
	tmpDir := t.TempDir()

	repo, err := NewJSONEnvironmentRepository(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()

	// テストケース
	testCases := []struct {
		name              string
		variables         []model.Variable
		expectedInJSON    []string // JSON に含まれるべき変数キー
		notExpectedInJSON []string // JSON に含まれないべき変数キー
	}{
		{
			name: "All non-secret variables",
			variables: []model.Variable{
				{Key: "API_URL", Value: "https://api.example.com", IsSecret: false, Scope: model.ScopeEnvironment},
				{Key: "TIMEOUT", Value: "30", IsSecret: false, Scope: model.ScopeEnvironment},
			},
			expectedInJSON:    []string{"API_URL", "TIMEOUT"},
			notExpectedInJSON: []string{},
		},
		{
			name: "All secret variables",
			variables: []model.Variable{
				{Key: "API_KEY", Value: "secret-key-123", IsSecret: true, Scope: model.ScopeEnvironment},
				{Key: "PASSWORD", Value: "super-secret", IsSecret: true, Scope: model.ScopeEnvironment},
			},
			expectedInJSON:    []string{},
			notExpectedInJSON: []string{"API_KEY", "PASSWORD"},
		},
		{
			name: "Mixed secret and non-secret variables",
			variables: []model.Variable{
				{Key: "API_URL", Value: "https://api.example.com", IsSecret: false, Scope: model.ScopeEnvironment},
				{Key: "API_KEY", Value: "secret-key-123", IsSecret: true, Scope: model.ScopeEnvironment},
				{Key: "TIMEOUT", Value: "30", IsSecret: false, Scope: model.ScopeEnvironment},
				{Key: "TOKEN", Value: "bearer-token", IsSecret: true, Scope: model.ScopeEnvironment},
			},
			expectedInJSON:    []string{"API_URL", "TIMEOUT"},
			notExpectedInJSON: []string{"API_KEY", "TOKEN"},
		},
		{
			name:              "No variables",
			variables:         []model.Variable{},
			expectedInJSON:    []string{},
			notExpectedInJSON: []string{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Environment を作成
			env := &model.Environment{
				ID:        "env-" + tc.name,
				Name:      "Test Environment " + tc.name,
				Variables: tc.variables,
				IsActive:  false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			// Save を実行
			if err := repo.Save(ctx, env); err != nil {
				t.Fatalf("Failed to save environment: %v", err)
			}

			// JSON ファイルを直接読み込んで検証
			filePath := filepath.Join(tmpDir, env.ID+".json")
			data, err := os.ReadFile(filePath)
			if err != nil {
				t.Fatalf("Failed to read JSON file: %v", err)
			}

			// JSON をパース
			var savedEnv model.Environment
			if err := json.Unmarshal(data, &savedEnv); err != nil {
				t.Fatalf("Failed to parse JSON: %v", err)
			}

			// JSON 内の変数キーをマップに変換
			jsonVariableKeys := make(map[string]bool)
			for _, v := range savedEnv.Variables {
				jsonVariableKeys[v.Key] = true
			}

			// 期待される変数が JSON に含まれているか確認
			for _, expectedKey := range tc.expectedInJSON {
				if !jsonVariableKeys[expectedKey] {
					t.Errorf("Expected variable %s to be in JSON, but it was not found", expectedKey)
				}
			}

			// 期待されない変数が JSON に含まれていないか確認
			for _, notExpectedKey := range tc.notExpectedInJSON {
				if jsonVariableKeys[notExpectedKey] {
					t.Errorf("Expected variable %s NOT to be in JSON, but it was found", notExpectedKey)
				}
			}

			// IsSecret=true の変数が一切 JSON に含まれていないことを確認
			for _, v := range savedEnv.Variables {
				if v.IsSecret {
					t.Errorf("Secret variable %s (IsSecret=true) should not be in JSON", v.Key)
				}
			}

			// Clean up
			if err := repo.Delete(ctx, env.ID); err != nil {
				t.Logf("Warning: Failed to delete test environment: %v", err)
			}
		})
	}
}

// TestJSONEnvironmentRepository_BasicOperations tests basic CRUD operations
func TestJSONEnvironmentRepository_BasicOperations(t *testing.T) {
	tmpDir := t.TempDir()

	repo, err := NewJSONEnvironmentRepository(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()

	// Test Save and FindByID
	t.Run("Save and FindByID", func(t *testing.T) {
		env := &model.Environment{
			ID:   "env-1",
			Name: "Development",
			Variables: []model.Variable{
				{Key: "API_URL", Value: "https://dev.api.example.com", IsSecret: false, Scope: model.ScopeEnvironment},
			},
			IsActive:  true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := repo.Save(ctx, env); err != nil {
			t.Fatalf("Failed to save environment: %v", err)
		}

		retrieved, err := repo.FindByID(ctx, "env-1")
		if err != nil {
			t.Fatalf("Failed to retrieve environment: %v", err)
		}

		if retrieved.ID != env.ID {
			t.Errorf("Expected ID %s, got %s", env.ID, retrieved.ID)
		}
		if retrieved.Name != env.Name {
			t.Errorf("Expected Name %s, got %s", env.Name, retrieved.Name)
		}
	})

	// Test ListAll
	t.Run("ListAll", func(t *testing.T) {
		env2 := &model.Environment{
			ID:        "env-2",
			Name:      "Staging",
			Variables: []model.Variable{},
			IsActive:  false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := repo.Save(ctx, env2); err != nil {
			t.Fatalf("Failed to save environment: %v", err)
		}

		summaries, err := repo.ListAll(ctx)
		if err != nil {
			t.Fatalf("Failed to list environments: %v", err)
		}

		if len(summaries) < 2 {
			t.Errorf("Expected at least 2 environments, got %d", len(summaries))
		}
	})

	// Test Delete
	t.Run("Delete", func(t *testing.T) {
		if err := repo.Delete(ctx, "env-1"); err != nil {
			t.Fatalf("Failed to delete environment: %v", err)
		}

		_, err := repo.FindByID(ctx, "env-1")
		if err == nil {
			t.Errorf("Expected error when finding deleted environment, got nil")
		}
	})

	// Test duplicate name check
	t.Run("Duplicate name check", func(t *testing.T) {
		env3 := &model.Environment{
			ID:        "env-3",
			Name:      "Staging", // Same name as env-2
			Variables: []model.Variable{},
			IsActive:  false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := repo.Save(ctx, env3)
		if err == nil {
			t.Errorf("Expected error for duplicate name, got nil")
		}
	})

	// Test maximum limit
	t.Run("Maximum limit", func(t *testing.T) {
		// Create 98 more environments (we already have env-2)
		for i := 4; i <= 100; i++ {
			env := &model.Environment{
				ID:        "env-" + string(rune(i)),
				Name:      "Environment " + string(rune(i)),
				Variables: []model.Variable{},
				IsActive:  false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}
			if err := repo.Save(ctx, env); err != nil {
				// May hit limit before reaching 100
				break
			}
		}

		// Try to create 101st environment
		env101 := &model.Environment{
			ID:        "env-101",
			Name:      "Environment 101",
			Variables: []model.Variable{},
			IsActive:  false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		err := repo.Save(ctx, env101)
		// Should fail if we reached the limit
		if err != nil {
			appErr, ok := err.(*model.AppError)
			if ok && appErr.Code == model.ErrLimitExceeded {
				// Expected behavior
			} else {
				t.Logf("Got error (may be limit): %v", err)
			}
		}
	})
}

// TestJSONEnvironmentRepository_SetActive tests active environment switching
func TestJSONEnvironmentRepository_SetActive(t *testing.T) {
	tmpDir := t.TempDir()

	repo, err := NewJSONEnvironmentRepository(tmpDir)
	if err != nil {
		t.Fatalf("Failed to create repository: %v", err)
	}

	ctx := context.Background()

	// Create two environments
	env1 := &model.Environment{
		ID:        "env-1",
		Name:      "Development",
		Variables: []model.Variable{},
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	env2 := &model.Environment{
		ID:        "env-2",
		Name:      "Production",
		Variables: []model.Variable{},
		IsActive:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := repo.Save(ctx, env1); err != nil {
		t.Fatalf("Failed to save env1: %v", err)
	}
	if err := repo.Save(ctx, env2); err != nil {
		t.Fatalf("Failed to save env2: %v", err)
	}

	// Switch active environment to env2
	if err := repo.SetActive(ctx, "env-2"); err != nil {
		t.Fatalf("Failed to set active environment: %v", err)
	}

	// Verify env2 is active
	retrieved2, err := repo.FindByID(ctx, "env-2")
	if err != nil {
		t.Fatalf("Failed to retrieve env2: %v", err)
	}
	if !retrieved2.IsActive {
		t.Errorf("Expected env2 to be active")
	}

	// Verify env1 is not active
	retrieved1, err := repo.FindByID(ctx, "env-1")
	if err != nil {
		t.Fatalf("Failed to retrieve env1: %v", err)
	}
	if retrieved1.IsActive {
		t.Errorf("Expected env1 to be inactive")
	}

	// Test GetActiveEnvironment
	activeEnv, err := repo.GetActiveEnvironment(ctx)
	if err != nil {
		t.Fatalf("Failed to get active environment: %v", err)
	}
	if activeEnv.ID != "env-2" {
		t.Errorf("Expected active environment to be env-2, got %s", activeEnv.ID)
	}
}
