package sync

import (
	"fmt"
	"strings"
	"time"

	"cherry-pick-permissions/pkg/config"
	"cherry-pick-permissions/pkg/github"
)

type SyncResult struct {
	Repository string
	Added      []string
	Removed    []string
	Errors     []error
	StartTime  time.Time
	EndTime    time.Time
}

type SyncManager struct {
	githubClient *github.Client
	logger       *Logger
}

func NewSyncManager(githubClient *github.Client) *SyncManager {
	return &SyncManager{
		githubClient: githubClient,
		logger:       NewLogger(),
	}
}

func (sm *SyncManager) SyncPermissions(config *config.Config) error {
	sm.logger.Info("Starting permission synchronization...")

	var allErrors []error
	for _, repoConfig := range config.Repositories {
		result, err := sm.syncRepositoryPermissionsWithResult(repoConfig)
		if err != nil {
			sm.logger.Errorf("Failed to sync permissions for repo %s: %v", repoConfig.Repo, err)
			allErrors = append(allErrors, err)
			continue
		}

		sm.loggerSyncResult(result)
	}

	sm.logger.Info("Permission synchronization completed.")
	if len(allErrors) > 0 {
		return fmt.Errorf("some repositories failed to sync: %v", allErrors)
	}
	return nil
}

func (sm *SyncManager) SyncPermissionsWithResult(config *config.Config) ([]SyncResult, error) {
	sm.logger.Info("Starting permission synchronization...")

	var results []SyncResult
	var allErrors []error

	for _, repoConfig := range config.Repositories {
		result, err := sm.syncRepositoryPermissionsWithResult(repoConfig)
		if err != nil {
			sm.logger.Errorf("Failed to sync permissions for repo %s: %v", repoConfig.Repo, err)
			allErrors = append(allErrors, err)
			continue
		}

		results = append(results, *result)
		sm.loggerSyncResult(result)
	}

	sm.logger.Info("Permission synchronization completed.")
	if len(allErrors) > 0 {
		return results, fmt.Errorf("some repositories failed to sync: %v", allErrors)
	}
	return results, nil
}

func (sm *SyncManager) syncRepositoryPermissionsWithResult(repoConfig config.RepositoryConfig) (*SyncResult, error) {
	startTime := time.Now()
	result := &SyncResult{
		Repository: repoConfig.Repo,
		Added:      make([]string, 0),
		Removed:    make([]string, 0),
		Errors:     make([]error, 0),
		StartTime:  startTime,
	}

	parts := strings.Split(repoConfig.Repo, "/")
	if len(parts) != 2 {
		err := fmt.Errorf("invalid repo format: %s", repoConfig.Repo)
		result.Errors = append(result.Errors, err)
		result.EndTime = time.Now()
		return result, err
	}

	owner, repo := parts[0], parts[1]

	currentCollaborators, err := sm.githubClient.GetRepoCollaborators(owner, repo)
	if err != nil {
		err = fmt.Errorf("failed to get current repo collaborators: %v", err)
		result.Errors = append(result.Errors, err)
		result.EndTime = time.Now()
		return result, err
	}
	for _, user := range currentCollaborators {
		sm.logger.Infof("Current collaborator: %s (ID: %d, Role: %s)", user.GetLogin(), user.GetID(), user.GetRoleName())
	}

	// pendingInvitations, err := sm.githubClient.GetPendingInvitations(owner, repo)
	// if err != nil {
	// 	sm.logger.Warnf("Failed to get pending invitations: %v", err)
	// 	pendingInvitations = make([]*githubapi.User, 0) // Ignore error
	// }

	currentUsers := make(map[string]bool)
	for _, user := range currentCollaborators {
		currentUsers[user.GetLogin()] = true
	}

	// for _, user := range pendingInvitations {
	// 	currentUsers[user.GetLogin()] = true
	// 	sm.logger.Infof("Found pending invitation for %s", user.GetLogin())
	// }

	// Add new collaborators
	for roleName, role := range repoConfig.Collaborators {
		for _, username := range role.Members {
			permission := role.Permission

			if !currentUsers[username] {
				if err := sm.githubClient.AddCollaborator(owner, repo, username, permission); err != nil {
					sm.logger.Errorf("Failed to add collaborator %s (role: %s) to repo %s: %v", username, roleName, repoConfig.Repo, err)
					result.Errors = append(result.Errors, fmt.Errorf("failed to add %s (role: %s): %v", username, roleName, err))
					continue
				}
				result.Added = append(result.Added, username)
				sm.logger.Infof("Sent invitation to %s (role: %s) for repo %s with permission %s", username, roleName, repoConfig.Repo, permission)
			} else {
				// user existed, check if they have the correct permission
				currentPermission, err := sm.githubClient.GetCollaboratorPermissionLevel(owner, repo, username)
				if err != nil {
					sm.logger.Errorf("Failed to get permission for %s: %v", username, err)
					result.Errors = append(result.Errors, fmt.Errorf("failed to get permission for %s: %v", username, err))
					continue
				}

				if currentPermission != permission {
					if err := sm.githubClient.UpdateCollaboratorPermission(owner, repo, username, permission); err != nil {
						sm.logger.Errorf("Failed to add collaborator %s with permission %s to repo %s: %v", username, permission, repo, err)
						result.Errors = append(result.Errors, fmt.Errorf("failed to add collaborator %s with permission %s to repo %s: %v", username, permission, repo, err))
						continue
					}
					result.Added = append(result.Added, username)
					sm.logger.Infof("Added collaborator %s with permission %s to repo %s", username, permission, repo)
				} else {
					sm.logger.Infof("User %s already been a collaborator with permission %s in repo %w", username, permission, repo)
				}
			}
		}
	}

	// Remove collaborators that are not in the config
	for username := range currentUsers {
		// Check if the user is the actual repository owner
		isOwner, err := sm.githubClient.IsRepoOwner(owner, repo, username)
		if err != nil {
			sm.logger.Warnf("Failed to check if user %s is owner of repo %s: %v", username, repoConfig.Repo, err)
		}
		if isOwner {
			sm.logger.Infof("Skipping repository owner %s", username)
			continue
		}

		found := false
		for _, role := range repoConfig.Collaborators {
			for _, member := range role.Members {
				if username == member {
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			if err := sm.githubClient.RemoveCollaborator(owner, repo, username); err != nil {
				sm.logger.Errorf("Failed to remove collaborator %s from repo %s: %v", username, repoConfig.Repo, err)
				result.Errors = append(result.Errors, fmt.Errorf("failed to remove %s: %v", username, err))
				continue
			}
			result.Removed = append(result.Removed, username)
			sm.logger.Infof("Removed collaborator %s from repo %s", username, repoConfig.Repo)
		}
	}

	result.EndTime = time.Now()
	return result, nil
}

func (sm *SyncManager) loggerSyncResult(result *SyncResult) {
	duration := result.EndTime.Sub(result.StartTime)
	sm.logger.Infof("Sync result for %s (took %v):", result.Repository, duration)
	sm.logger.Infof("  Added: %v", result.Added)
	sm.logger.Infof("  Removed: %v", result.Removed)
	if len(result.Errors) > 0 {
		sm.logger.Errorf("  Errors: %v", result.Errors)
	}
}
