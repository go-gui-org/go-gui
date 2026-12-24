package main

import (
	"fmt"
	"os"
	"strings"
)

type config struct {
	SonarToken   string
	SonarProject string
	SonarBaseURL string
	GitHubToken  string
	GitHubRepo   string
}

func loadConfig() (config, error) {
	cfg := config{
		SonarToken:   strings.TrimSpace(os.Getenv("SONAR_TOKEN")),
		SonarProject: strings.TrimSpace(os.Getenv("SONAR_PROJECT")),
		SonarBaseURL: strings.TrimRight(strings.TrimSpace(os.Getenv("SONAR_URL")), "/"),
		GitHubToken:  strings.TrimSpace(os.Getenv("GITHUB_TOKEN")),
		GitHubRepo:   strings.TrimSpace(os.Getenv("GITHUB_REPO")),
	}
	if cfg.SonarBaseURL == "" {
		cfg.SonarBaseURL = "https://sonarcloud.io"
	}
	if cfg.GitHubRepo == "" {
		cfg.GitHubRepo = "go-gui-org/go-gui"
	}
	if cfg.SonarToken == "" {
		return config{}, fmt.Errorf("SONAR_TOKEN is required")
	}
	if cfg.SonarProject == "" {
		return config{}, fmt.Errorf("SONAR_PROJECT is required (the SonarQube project key, not the GitHub repository name)")
	}
	if !strings.Contains(cfg.GitHubRepo, "/") {
		return config{}, fmt.Errorf("GITHUB_REPO must be in owner/repository form")
	}
	return cfg, nil
}
