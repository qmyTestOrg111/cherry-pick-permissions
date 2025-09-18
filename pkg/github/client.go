package github

import (
	"context"
	"fmt"

	"github.com/google/go-github/v50/github"
	"golang.org/x/oauth2"
)

type Client struct {
	client *github.Client
	ctx    context.Context
}

func NewClient(token string) *Client {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)

	return &Client{
		client: client,
		ctx:    ctx,
	}
}

func (c *Client) IsOrgMember(org, username string) (bool, error) {
	isMember, _, err := c.client.Organizations.IsMember(c.ctx, org, username)
	if err != nil {
		return false, fmt.Errorf("failed to check org membership: %v", err)
	}
	return isMember, nil
}

func (c *Client) GetRepoCollaborators(owner, repo string) ([]*github.User, error) {
	var allUsers []*github.User
	page := 1
	perPage := 100

	for {
		users, resp, err := c.client.Repositories.ListCollaborators(c.ctx, owner, repo, &github.ListCollaboratorsOptions{
			ListOptions: github.ListOptions{
				Page:    page,
				PerPage: perPage,
			},
		})
		if err != nil {
			return nil, fmt.Errorf("failed to list collaborators: %v", err)
		}

		// for _, user := range users {
		// 	fmt.Printf("[DEBUG] - %s (ID: %d, Role: %s)\n", user.GetLogin(), user.GetID(), user.GetRoleName())
		// }

		allUsers = append(allUsers, users...)

		if resp.NextPage == 0 {
			break
		}

		page = resp.NextPage
	}

	return allUsers, nil
}

func (c *Client) GetPendingInvitations(owner, repo string) ([]*github.User, error) {
	var allUsers []*github.User
	page := 1
	perPage := 100

	for {
		users, resp, err := c.client.Repositories.ListInvitations(c.ctx, owner, repo, &github.ListOptions{
			Page:    page,
			PerPage: perPage,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to list pending invitations: %v", err)
		}
		for _, invitation := range users {
			if invitation.Invitee != nil {
				allUsers = append(allUsers, invitation.Invitee)
			}
		}

		if resp.NextPage == 0 {
			break
		}

		page = resp.NextPage
	}
	return allUsers, nil
}

func (c *Client) AddCollaborator(owner, repo, username, permission string) error {
	_, _, err := c.client.Repositories.AddCollaborator(c.ctx, owner, repo, username, &github.RepositoryAddCollaboratorOptions{
		Permission: permission,
	})
	if err != nil {
		return fmt.Errorf("failed to add collaborator: %v", err)
	}
	return nil
}

func (c *Client) RemoveCollaborator(owner, repo, username string) error {
	_, err := c.client.Repositories.RemoveCollaborator(c.ctx, owner, repo, username)
	if err != nil {
		return fmt.Errorf("failed to remove collaborator: %v", err)
	}
	return nil
}

func (c *Client) IsRepoOwner(owner, repo, username string) (bool, error) {
	repository, _, err := c.client.Repositories.Get(c.ctx, owner, repo)
	if err != nil {
		return false, fmt.Errorf("failed to get repository: %v", err)
	}
	ownerLogin := repository.GetOwner().GetLogin()
	if ownerLogin == username {
		return true, nil
	}
	permissions, _, err := c.client.Repositories.GetPermissionLevel(c.ctx, owner, repo, username)
	if err != nil {
		// If we can't get permissions, assume user is not owner
		fmt.Printf("[DEBUG] Failed to get permission level for user %s: %v\n", username, err)
		return false, nil
	}
	isAdmin := permissions.GetPermission() == "admin"
	fmt.Printf("[DEBUG] User %s permission level: %s, Is admin: %t\n", username, permissions.GetPermission(), isAdmin)

	return isAdmin, nil
}

func (c *Client) GetCollaboratorPermissionLevel(owner, repo, username string) (string, error) {
	user, _, err := c.client.Repositories.GetPermissionLevel(c.ctx, owner, repo, username)
	if err != nil {
		return "", fmt.Errorf("failed to get collaborator permission: %v", err)
	}

	if user.Permission != nil {
		return *user.Permission, nil
	}

	return "", fmt.Errorf("no permission found for user %s", username)
}

func (c *Client) UpdateCollaboratorPermission(owner, repo, username, permission string) error {
	_, _, err := c.client.Repositories.AddCollaborator(c.ctx, owner, repo, username, &github.RepositoryAddCollaboratorOptions{
		Permission: permission,
	})
	if err != nil {
		return fmt.Errorf("failed to update collaborator permission: %v", err)
	}
	return nil
}

func (c *Client) CreateIssue(owner, repo, title, body string) (*github.Issue, error) {
	issue, _, err := c.client.Issues.Create(c.ctx, owner, repo, &github.IssueRequest{
		Title: &title,
		Body:  &body,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create issue: %v", err)
	}
	return issue, nil
}
