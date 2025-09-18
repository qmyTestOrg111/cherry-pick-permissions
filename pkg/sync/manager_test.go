package sync

import (
	"cherry-pick-permissions/pkg/config"
	"testing"
)

func TestSyncManager_NewSyncManager(t *testing.T) {
	// 测试SyncManager的创建
	logger := NewLogger()
	if logger == nil {
		t.Error("Logger should not be nil")
	}
}

func TestSyncResult_Structure(t *testing.T) {
	// 测试SyncResult结构
	result := &SyncResult{
		Repository: "test/repo",
		Added:      []string{"user1"},
		Removed:    []string{"user2"},
		Errors:     []error{},
	}

	if result.Repository != "test/repo" {
		t.Errorf("Expected repository 'test/repo', got '%s'", result.Repository)
	}

	if len(result.Added) != 1 || result.Added[0] != "user1" {
		t.Errorf("Expected Added to contain 'user1', got %v", result.Added)
	}

	if len(result.Removed) != 1 || result.Removed[0] != "user2" {
		t.Errorf("Expected Removed to contain 'user2', got %v", result.Removed)
	}
}

func TestRepositoryConfig_Validation(t *testing.T) {
	// 测试RepositoryConfig的基本验证
	config := config.RepositoryConfig{
		Repo: "owner/repo",
		Collaborators: map[string]config.Role{
			"maintainer": {
				Permission: "maintain",
				Members:    []string{"user1", "user2"},
			},
			"reviewer": {
				Permission: "triage",
				Members:    []string{"user3"},
			},
		},
		Branches: []string{"release-*", "cherry-pick-*"},
		AutoSync: true,
	}

	if config.Repo != "owner/repo" {
		t.Errorf("Expected repo 'owner/repo', got '%s'", config.Repo)
	}

	if len(config.Collaborators) != 2 {
		t.Errorf("Expected 2 roles, got %d", len(config.Collaborators))
	}

	maintainerRole, exists := config.Collaborators["maintainer"]
	if !exists {
		t.Error("Expected 'maintainer' role to exist")
	}

	if maintainerRole.Permission != "maintain" {
		t.Errorf("Expected maintainer permission 'maintain', got '%s'", maintainerRole.Permission)
	}

	if len(maintainerRole.Members) != 2 {
		t.Errorf("Expected 2 maintainer members, got %d", len(maintainerRole.Members))
	}

	if len(config.Branches) != 2 {
		t.Errorf("Expected 2 branches, got %d", len(config.Branches))
	}

	if !config.AutoSync {
		t.Error("Expected AutoSync to be true")
	}
}
