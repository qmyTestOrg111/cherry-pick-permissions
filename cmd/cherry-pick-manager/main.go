package main

import (
	"cherry-pick-permissions/pkg/config"
	"cherry-pick-permissions/pkg/github"
	"cherry-pick-permissions/pkg/sync"
	"cherry-pick-permissions/pkg/webhook"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	var (
		configDir = flag.String("config-dir", "./configs", "configuration directory")
		port      = flag.String("port", "8080", "port to listen on")
		mode      = flag.String("mode", "webhook", "Mode: webhook or sync")
	)
	flag.Parse()

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		log.Fatal("GITHUB_TOKEN environment variable is not set")
	}

	githubClient := github.NewClient(token)

	syncManager := sync.NewSyncManager(githubClient)

	if *mode == "sync" {
		configs, err := config.LoadConfigsFromDir(*configDir)
		if err != nil {
			log.Fatalf("Error loading configs: %v", err)
		}

		for name, config := range configs {
			fmt.Printf("Syncing permissions for %s...\n", name)
			if err := syncManager.SyncPermissions(config); err != nil {
				log.Printf("Failed to sync permissions for %s: %v", name, err)
			}
		}
	} else {
		handler := webhook.NewHandler(syncManager, *configDir, githubClient)
		http.HandleFunc("/webhook", handler.HandleWebhook)

		fmt.Printf("Starting webhook server on port %s\n", *port)
		log.Fatal(http.ListenAndServe(":"+*port, nil))
	}

}
