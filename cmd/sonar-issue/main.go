// Command sonar-issue turns selected SonarQube Cloud findings into GitHub issues.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "sonar-issue:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("list", flag.ContinueOnError)
		severity := fs.String("severity", "", "filter by severity (BLOCKER, CRITICAL, MAJOR, MINOR, INFO)")
		limit := fs.Int("limit", 50, "maximum number of findings to display")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		findings, err := newSonarClient(cfg).ListIssues(cfg.SonarProject)
		if err != nil {
			return err
		}
		findings = filterIssues(findings, *severity)
		if *limit > 0 && len(findings) > *limit {
			findings = findings[:*limit]
		}
		printIssues(findings)
		return nil

	case "show":
		if len(args) != 2 {
			return fmt.Errorf("usage: sonar-issue show <finding-key>")
		}
		finding, err := findIssue(newSonarClient(cfg), cfg.SonarProject, args[1])
		if err != nil {
			return err
		}
		fmt.Print(formatIssue(finding, cfg.SonarProject))
		return nil

	case "create":
		fs := flag.NewFlagSet("create", flag.ContinueOnError)
		dryRun := fs.Bool("dry-run", false, "print the proposed issue without creating it")
		yes := fs.Bool("yes", false, "create without interactive confirmation")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return fmt.Errorf("usage: sonar-issue create [--dry-run] [--yes] <finding-key>")
		}
		finding, err := findIssue(newSonarClient(cfg), cfg.SonarProject, fs.Arg(0))
		if err != nil {
			return err
		}
		title, body := githubIssue(finding, cfg.SonarProject)
		if *dryRun {
			fmt.Printf("Title: %s\n\n%s\n", title, body)
			return nil
		}
		if !*yes {
			fmt.Printf("Create this issue in %s? [y/N] ", cfg.GitHubRepo)
			var answer string
			if _, err := fmt.Scanln(&answer); err != nil && err.Error() != "unexpected newline" {
				return fmt.Errorf("reading confirmation: %w", err)
			}
			if !strings.EqualFold(strings.TrimSpace(answer), "y") && !strings.EqualFold(strings.TrimSpace(answer), "yes") {
				fmt.Println("Cancelled.")
				return nil
			}
		}
		created, err := newGitHubClient(cfg).CreateIssue(cfg.GitHubRepo, title, body, finding.Key)
		if err != nil {
			return err
		}
		fmt.Printf("Created %s\n", created.HTMLURL)
		return nil

	case "help", "-h", "--help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Print(`sonar-issue - selectively turn SonarQube Cloud findings into GitHub issues

Usage:
  sonar-issue list [--severity MAJOR] [--limit 50]
  sonar-issue show <finding-key>
  sonar-issue create [--dry-run] [--yes] <finding-key>

Environment:
  SONAR_TOKEN       SonarQube Cloud user token (required)
  SONAR_PROJECT     SonarQube project key (required)
  GITHUB_TOKEN      GitHub token with Issues: write permission (required for create)
  GITHUB_REPO       GitHub owner/repository (default: go-gui-org/go-gui)

Examples:
  sonar-issue list --severity CRITICAL
  sonar-issue show <key>
  sonar-issue create --dry-run <key>
  sonar-issue create <key>
`)
}
