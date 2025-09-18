package config

import (
	"fmt"
	"strings"
)

type Validator struct {
	githubClient GithubClient
}

type GithubClient interface {
	IsOrgMember(org, username string) (bool, error)
}

func NewValidator(githubClient GithubClient) *Validator {
	return &Validator{
		githubClient: githubClient,
	}
}

func (v *Validator) ValidateConfig(config *Config) []error {
	var errors []error

	if len(config.Repositories) == 0 {
		errors = append(errors, fmt.Errorf("repositories list cannot be empty"))
	}

	for _, repo := range config.Repositories {
		if repo.Repo == "" {
			errors = append(errors, fmt.Errorf("repository name cannot be empty"))
			continue
		}

		parts := strings.Split(repo.Repo, "/")
		if len(parts) != 2 {
			errors = append(errors, fmt.Errorf("repository '%s': invalid format, should be 'org/repo'", repo.Repo))
			continue
		}

		if len(repo.Collaborators) == 0 {
			errors = append(errors, fmt.Errorf("repository '%s': collaborators list cannot be empty", repo.Repo))
			continue
		}

		collaboratorSet := make(map[string]bool)
		for roleName, role := range repo.Collaborators {
			if roleName == "" {
				errors = append(errors, fmt.Errorf("repository '%s': role name cannot be empty", repo.Repo))
				continue
			}

			if role.Permission == "" {
				errors = append(errors, fmt.Errorf("repository '%s': role '%s' permission cannot be empty", repo.Repo, roleName))
				continue
			}

			if len(role.Members) == 0 {
				errors = append(errors, fmt.Errorf("repository '%s': role '%s' members list cannot be empty", repo.Repo, roleName))
				continue
			}

			for _, username := range role.Members {
				if username == "" {
					errors = append(errors, fmt.Errorf("repository '%s': role '%s' member username cannot be empty", repo.Repo, roleName))
					continue
				}

				if collaboratorSet[username] {
					errors = append(errors, fmt.Errorf("repository '%s': duplicate collaborator '%s' in role '%s'", repo.Repo, username, roleName))
					continue
				}
				collaboratorSet[username] = true

				// Verify whether the user belongs to the target ORG
				org := parts[0]
				isMember, err := v.githubClient.IsOrgMember(org, username)
				if err != nil {
					errors = append(errors, fmt.Errorf("repository '%s', role '%s', member '%s': failed to check org membership: %v", repo.Repo, roleName, username, err))
					continue
				}
				if !isMember {
					errors = append(errors, fmt.Errorf("repository '%s': user '%s' in role '%s' is not a member of the org '%s'", repo.Repo, username, roleName, org))
				}
			}
		}
	}
	return errors
}
