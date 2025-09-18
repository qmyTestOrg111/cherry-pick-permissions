package config

import (
	"testing"
)

// MockGithubClient 用于测试的模拟GitHub客户端
type MockGithubClient struct {
	orgMembers map[string]map[string]bool // org -> username -> isMember
}

func NewMockGithubClient() *MockGithubClient {
	return &MockGithubClient{
		orgMembers: make(map[string]map[string]bool),
	}
}

func (m *MockGithubClient) IsOrgMember(org, username string) (bool, error) {
	if orgMembers, exists := m.orgMembers[org]; exists {
		return orgMembers[username], nil
	}
	return false, nil
}

func (m *MockGithubClient) AddOrgMember(org, username string) {
	if m.orgMembers[org] == nil {
		m.orgMembers[org] = make(map[string]bool)
	}
	m.orgMembers[org][username] = true
}

func TestValidator_ValidateConfig(t *testing.T) {
	mockClient := NewMockGithubClient()
	mockClient.AddOrgMember("ti-chi-bot", "user1")
	mockClient.AddOrgMember("ti-chi-bot", "user2")
	mockClient.AddOrgMember("pingcap", "user3")

	validator := NewValidator(mockClient)

	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Version: "1.0",
				Repositories: []RepositoryConfig{
					{
						Repo: "ti-chi-bot/tidb",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "maintain",
								Members:    []string{"user1", "user2"},
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "empty repositories",
			config: &Config{
				Repositories: []RepositoryConfig{},
			},
			wantErr: true,
		},
		{
			name: "invalid repo format",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "invalid-repo",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "maintain",
								Members:    []string{"user1"},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty repo name",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "maintain",
								Members:    []string{"user1"},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty collaborators",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo:          "ti-chi-bot/tidb",
						Collaborators: map[string]Role{},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty role name",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "ti-chi-bot/tidb",
						Collaborators: map[string]Role{
							"": {
								Permission: "write",
								Members:    []string{"user1"},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty role permission",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "ti-chi-bot/tidb",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "",
								Members:    []string{"user1"},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty members list",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "ti-chi-bot/tidb",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "write",
								Members:    []string{},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "empty member username",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "ti-chi-bot/tidb",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "write",
								Members:    []string{"user1", ""},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "duplicate collaborators",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "ti-chi-bot/tidb",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "maintain",
								Members:    []string{"user1"},
							},
							"reviewer": {
								Permission: "read",
								Members:    []string{"user1"},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "user not in org",
			config: &Config{
				Repositories: []RepositoryConfig{
					{
						Repo: "ti-chi-bot/tidb",
						Collaborators: map[string]Role{
							"maintainer": {
								Permission: "write",
								Members:    []string{"user1", "unknown-user"},
							},
						},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := validator.ValidateConfig(tt.config)
			hasError := len(errors) > 0
			if hasError != tt.wantErr {
				t.Errorf("ValidateConfig() hasError = %v, wantErr %v, errors: %v", hasError, tt.wantErr, errors)
			}
		})
	}
}
