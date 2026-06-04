package persistence

import (
	"api-client/internal/infrastructure/sqlite"
	"context"
	"testing"
)

func TestSQLiteSecretRepository_BasicOperations(t *testing.T) {
	// テスト用の一時 DB を作成
	conn, err := sqlite.NewConnection(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer conn.Close()

	repo := NewSQLiteSecretRepository(conn.DB())
	ctx := context.Background()

	envID := "env-test-1"

	// Test SaveSecret and GetSecret
	t.Run("SaveSecret and GetSecret", func(t *testing.T) {
		key := "API_KEY"
		value := "secret-value-123"

		if err := repo.SaveSecret(ctx, envID, key, value); err != nil {
			t.Fatalf("Failed to save secret: %v", err)
		}

		retrieved, err := repo.GetSecret(ctx, envID, key)
		if err != nil {
			t.Fatalf("Failed to get secret: %v", err)
		}

		if retrieved != value {
			t.Errorf("Expected value %s, got %s", value, retrieved)
		}
	})

	// Test SaveSecret (update)
	t.Run("SaveSecret (update)", func(t *testing.T) {
		key := "API_KEY"
		newValue := "updated-secret-456"

		if err := repo.SaveSecret(ctx, envID, key, newValue); err != nil {
			t.Fatalf("Failed to update secret: %v", err)
		}

		retrieved, err := repo.GetSecret(ctx, envID, key)
		if err != nil {
			t.Fatalf("Failed to get updated secret: %v", err)
		}

		if retrieved != newValue {
			t.Errorf("Expected updated value %s, got %s", newValue, retrieved)
		}
	})

	// Test ListSecrets
	t.Run("ListSecrets", func(t *testing.T) {
		// Add more secrets
		if err := repo.SaveSecret(ctx, envID, "TOKEN", "token-value"); err != nil {
			t.Fatalf("Failed to save TOKEN: %v", err)
		}
		if err := repo.SaveSecret(ctx, envID, "PASSWORD", "password-value"); err != nil {
			t.Fatalf("Failed to save PASSWORD: %v", err)
		}

		secrets, err := repo.ListSecrets(ctx, envID)
		if err != nil {
			t.Fatalf("Failed to list secrets: %v", err)
		}

		if len(secrets) != 3 {
			t.Errorf("Expected 3 secrets, got %d", len(secrets))
		}

		if secrets["API_KEY"] != "updated-secret-456" {
			t.Errorf("Expected API_KEY value %s, got %s", "updated-secret-456", secrets["API_KEY"])
		}
		if secrets["TOKEN"] != "token-value" {
			t.Errorf("Expected TOKEN value %s, got %s", "token-value", secrets["TOKEN"])
		}
		if secrets["PASSWORD"] != "password-value" {
			t.Errorf("Expected PASSWORD value %s, got %s", "password-value", secrets["PASSWORD"])
		}
	})

	// Test DeleteSecret
	t.Run("DeleteSecret", func(t *testing.T) {
		key := "TOKEN"

		if err := repo.DeleteSecret(ctx, envID, key); err != nil {
			t.Fatalf("Failed to delete secret: %v", err)
		}

		_, err := repo.GetSecret(ctx, envID, key)
		if err == nil {
			t.Errorf("Expected error when getting deleted secret, got nil")
		}

		// Verify other secrets still exist
		secrets, err := repo.ListSecrets(ctx, envID)
		if err != nil {
			t.Fatalf("Failed to list secrets after delete: %v", err)
		}

		if len(secrets) != 2 {
			t.Errorf("Expected 2 secrets after delete, got %d", len(secrets))
		}
	})

	// Test DeleteSecret (non-existent)
	t.Run("DeleteSecret (non-existent)", func(t *testing.T) {
		err := repo.DeleteSecret(ctx, envID, "NON_EXISTENT")
		if err == nil {
			t.Errorf("Expected error when deleting non-existent secret, got nil")
		}
	})

	// Test GetSecret (non-existent)
	t.Run("GetSecret (non-existent)", func(t *testing.T) {
		_, err := repo.GetSecret(ctx, envID, "NON_EXISTENT")
		if err == nil {
			t.Errorf("Expected error when getting non-existent secret, got nil")
		}
	})
}

func TestSQLiteSecretRepository_VariableKeyValidation(t *testing.T) {
	conn, err := sqlite.NewConnection(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer conn.Close()

	repo := NewSQLiteSecretRepository(conn.DB())
	ctx := context.Background()

	envID := "env-test-validation"

	testCases := []struct {
		name      string
		key       string
		expectErr bool
	}{
		{"Valid alphanumeric", "API_KEY_123", false},
		{"Valid with underscore", "api_key", false},
		{"Valid with hyphen", "api-key", false},
		{"Valid mixed case", "ApiKey", false},
		{"Empty key", "", true},
		{"Too long (>128 chars)", string(make([]byte, 129)), true},
		{"Invalid character space", "API KEY", true},
		{"Invalid character dot", "api.key", true},
		{"Invalid character slash", "api/key", true},
		{"Single character", "A", false},
		{"128 characters (boundary)", string(make([]byte, 128)), false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// For the 128 char test, fill with valid characters
			key := tc.key
			if len(tc.key) == 128 || len(tc.key) == 129 {
				b := make([]byte, len(tc.key))
				for i := range b {
					b[i] = 'A'
				}
				key = string(b)
			}

			err := repo.SaveSecret(ctx, envID, key, "test-value")

			if tc.expectErr && err == nil {
				t.Errorf("Expected error for key %q, got nil", tc.name)
			}
			if !tc.expectErr && err != nil {
				t.Errorf("Expected no error for key %q, got: %v", tc.name, err)
			}
		})
	}
}

func TestSQLiteSecretRepository_EnvironmentIsolation(t *testing.T) {
	conn, err := sqlite.NewConnection(":memory:")
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}
	defer conn.Close()

	repo := NewSQLiteSecretRepository(conn.DB())
	ctx := context.Background()

	env1 := "env-1"
	env2 := "env-2"

	// Save same key in different environments
	if err := repo.SaveSecret(ctx, env1, "API_KEY", "env1-secret"); err != nil {
		t.Fatalf("Failed to save secret for env1: %v", err)
	}
	if err := repo.SaveSecret(ctx, env2, "API_KEY", "env2-secret"); err != nil {
		t.Fatalf("Failed to save secret for env2: %v", err)
	}

	// Verify values are isolated
	value1, err := repo.GetSecret(ctx, env1, "API_KEY")
	if err != nil {
		t.Fatalf("Failed to get secret for env1: %v", err)
	}
	if value1 != "env1-secret" {
		t.Errorf("Expected env1-secret, got %s", value1)
	}

	value2, err := repo.GetSecret(ctx, env2, "API_KEY")
	if err != nil {
		t.Fatalf("Failed to get secret for env2: %v", err)
	}
	if value2 != "env2-secret" {
		t.Errorf("Expected env2-secret, got %s", value2)
	}

	// List secrets for each environment
	secrets1, err := repo.ListSecrets(ctx, env1)
	if err != nil {
		t.Fatalf("Failed to list secrets for env1: %v", err)
	}
	if len(secrets1) != 1 {
		t.Errorf("Expected 1 secret for env1, got %d", len(secrets1))
	}

	secrets2, err := repo.ListSecrets(ctx, env2)
	if err != nil {
		t.Fatalf("Failed to list secrets for env2: %v", err)
	}
	if len(secrets2) != 1 {
		t.Errorf("Expected 1 secret for env2, got %d", len(secrets2))
	}
}
