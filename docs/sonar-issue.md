# SonarQube finding to GitHub issue

The `cmd/sonar-issue` utility selectively converts unresolved SonarQube Cloud findings into GitHub issues. It uses only the Go standard library.

## Build

From the repository root:

```sh
go build -o sonar-issue ./cmd/sonar-issue
```

The project uses Go 1.26 or newer.

## Configure

Create a SonarQube Cloud user token with Browse permission on the project, and a GitHub token with Issues read/write permission on the target repository.

```sh
export SONAR_TOKEN="..."
export SONAR_PROJECT="your-sonarqube-project-key"
export GITHUB_TOKEN="..."
export GITHUB_REPO="go-gui-org/go-gui"
```

For a SonarQube Cloud US instance, set `SONAR_URL=https://sonarqube.us`. The default is `https://sonarcloud.io`.

The SonarQube project key is not necessarily the GitHub repository name. Copy it from the SonarQube project configuration.

## Commands

List unresolved findings:

```sh
sonar-issue list
sonar-issue list --severity CRITICAL
sonar-issue list --limit 100
```

Show one finding:

```sh
sonar-issue show <finding-key>
```

Preview the GitHub issue without making changes:

```sh
sonar-issue create --dry-run <finding-key>
```

Create an issue after interactive confirmation:

```sh
sonar-issue create <finding-key>
```

Use `--yes` to skip the confirmation prompt in scripts:

```sh
sonar-issue create --yes <finding-key>
```

## Duplicate protection

Each created issue includes a hidden HTML marker containing the SonarQube finding key:

```html
<!-- sonar-issue-key: FINDING_KEY -->
```

Before creating an issue, the utility searches the target repository's issue bodies for that marker. If it finds a match, it refuses to create a duplicate and prints the existing issue URL.

## Notes

- Only unresolved findings in the configured SonarQube project are listed and eligible for conversion.
- Findings are not changed in SonarQube when a GitHub issue is created.
- The utility does not automatically close GitHub issues when findings are resolved.
- GitHub issue labels are intentionally not assumed; repository label names vary.
- SonarQube Cloud API v1 is used for issue search. SonarSource documents the Web API at [docs.sonarsource.com](https://docs.sonarsource.com/sonarqube-cloud/appendices/web-api).
