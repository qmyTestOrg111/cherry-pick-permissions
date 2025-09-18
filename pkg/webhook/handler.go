package webhook

import (
	"cherry-pick-permissions/pkg/config"
	"cherry-pick-permissions/pkg/github"
	"cherry-pick-permissions/pkg/sync"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type Handler struct {
	syncManager  *sync.SyncManager
	configDir    string
	validator    *config.Validator
	githubClient *github.Client
}

func NewHandler(syncManager *sync.SyncManager, configDir string, githubClient *github.Client) *Handler {
	return &Handler{
		syncManager:  syncManager,
		configDir:    configDir,
		validator:    config.NewValidator(githubClient),
		githubClient: githubClient,
	}
}

func (h *Handler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	var event map[string]interface{}
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "Failed to parse request body", http.StatusBadRequest)
		return
	}

	eventType := r.Header.Get("X-GitHub-Event")
	if eventType != "pull_request" {
		http.Error(w, "Unsupported event type", http.StatusBadRequest)
		return
	}

	action, ok := event["action"].(string)
	if !ok || action != "closed" {
		http.Error(w, "PR not closed", http.StatusOK)
		return
	}

	pullRequest, ok := event["pull_request"].(map[string]interface{})
	if !ok {
		http.Error(w, "Invalid pull request data", http.StatusBadRequest)
		return
	}

	merged, ok := pullRequest["merged"].(bool)
	if !ok || !merged {
		http.Error(w, "PR not merged", http.StatusOK)
		return
	}

	configs, err := config.LoadConfigsFromDir(h.configDir)
	if err != nil {
		log.Printf("Failed to load configs: %v", err)
		http.Error(w, fmt.Sprintf("Failed to load configs: %v", err), http.StatusInternalServerError)
		return
	}

	// Validate YAML content
	for name, config := range configs {
		if errors := h.validator.ValidateConfig(config); len(errors) > 0 {
			log.Printf("Configuration validation failed for %s: %v", name, errors)
			http.Error(w, fmt.Sprintf("Configuration validation failed for %s: %v", name, errors), http.StatusBadRequest)
			return
		}
	}

	// sync permissions
	var syncErrors []error
	var allResults []sync.SyncResult

	for name, config := range configs {
		log.Printf("Syncing permissions for %s...", name)
		results, err := h.syncManager.SyncPermissionsWithResult(config)
		if err != nil {
			log.Printf("Failed to sync permissions for %s: %v", name, err)
			syncErrors = append(syncErrors, fmt.Errorf("failed to sync %s: %v", name, err))
		} else {
			allResults = append(allResults, results...)
			log.Printf("Successfully synced permissions for %s", name)
		}
	}

	// Create issue to record result
	if err := h.createSyncResultIssue(allResults, syncErrors); err != nil {
		log.Printf("Failed to create sync result issue: %v", err)
	}

	if len(syncErrors) > 0 {
		http.Error(w, fmt.Sprintf("Some sync operations failed: %v", syncErrors), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Permissions synchronized successfully"))
}

func (h *Handler) createSyncResultIssue(results []sync.SyncResult, errors []error) error {
	if len(results) == 0 && len(errors) == 0 {
		return nil
	}

	title := fmt.Sprintf("Permission Synchronization Result - %s", time.Now().Format("2006-01-02 15:04:05"))

	// Build Issue content
	var body strings.Builder

	totalAdded := 0
	totalRemoved := 0
	totalErrors := len(errors)

	for _, result := range results {
		totalAdded += len(result.Added)
		totalRemoved += len(result.Removed)
		totalErrors += len(result.Errors)
	}

	body.WriteString("## Statistical Information\n\n")
	body.WriteString(fmt.Sprintf("- **Collaborator added successfully**: %d \n", totalAdded))
	body.WriteString(fmt.Sprintf("- **Collaborator removed successfully**: %d \n", totalRemoved))

	if len(results) > 0 {
		body.WriteString("## Detailed Results\n\n")
		for _, result := range results {
			body.WriteString(fmt.Sprintf("### Repository: %s\n", result.Repository))
			body.WriteString(fmt.Sprintf("- **Time Consumed**: %v\n", result.EndTime.Sub(result.StartTime)))

			if len(result.Added) > 0 {
				body.WriteString(fmt.Sprintf("- **The Added Collaborator**: %s\n", strings.Join(result.Added, ", ")))
			}

			if len(result.Removed) > 0 {
				body.WriteString(fmt.Sprintf("- **The Removed Collaborator**: %s\n", strings.Join(result.Removed, ", ")))
			}

			if len(result.Errors) > 0 {
				body.WriteString("- **errors**:\n")
				for _, err := range result.Errors {
					body.WriteString(fmt.Sprintf("  - %v\n", err))
				}
			}
			body.WriteString("\n")
		}
	}

	if len(errors) > 0 {
		body.WriteString("## Global Error\n\n")
		for _, err := range errors {
			body.WriteString(fmt.Sprintf("- %v\n", err))
		}
		body.WriteString("\n")
	}

	body.WriteString("---\n")
	body.WriteString("**Explanation**: This Issue is automatically created by the cherry-pick-permissions bot to record the permission synchronization result. \n")
	body.WriteString("If you encounter any issues, please contact the maintenance team. \n")

	// create Issue（这里需要配置仓库信息，暂时使用环境变量）
	configRepo := os.Getenv("CONFIG_REPO")
	if configRepo == "" {
		configRepo = "ti-chi-bot/cherry-pick-permissions" // Default value
	}

	parts := strings.Split(configRepo, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid config repo format: %s", configRepo)
	}

	owner, repo := parts[0], parts[1]

	issue, err := h.githubClient.CreateIssue(owner, repo, title, body.String())
	if err != nil {
		log.Printf("Failed to create issue in %s/%s: %v", owner, repo, err)
		return err
	}

	log.Printf("Created sync result issue: %s", issue.GetHTMLURL())
	return nil
}
