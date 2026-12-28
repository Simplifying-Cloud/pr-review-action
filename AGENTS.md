# AGENTS.md: pr-review-action

## Repository
Model-agnostic PR code review GitHub Action: a Go CLI packaged into a container image by Dockerfile.

    go vet ./...                                                         # lint (CI test job)
    go test ./...                                                        # tests (CI test job)
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/review .  # build, as the Dockerfile builder stage runs it

Install: none — go.mod declares no requires, so there is nothing to fetch.

## How to navigate this codebase
- main.go — entrypoint; the image ENTRYPOINT is /bin/review.
- action.yml — GitHub Action manifest.
- Dockerfile — golang:1.24-alpine builder stage, alpine:3.19 runtime with ca-certificates.
- go.mod — module github.com/Simplifying-Cloud/pr-review-action, go 1.24.4; the only manifest.
- .github/workflows/release.yaml — vet+test on pull_request and push to main; move-v1 job force-retags v1 on push to main.
- internal/config/config.go — run configuration.
- internal/github/client.go — GitHub API client.
- internal/github/diff.go — PR diff retrieval/handling.
- internal/github/types.go — GitHub payload structs.
- internal/llm/client.go — LLM request client.
- internal/llm/client_test.go — tests for that client.
- internal/llm/platform.go — provider/platform handling behind the model-agnostic client.
- internal/llm/types.go — LLM request/response structs.
- internal/review/prompt.go — review prompt text.
- internal/review/parse.go — parses the model reply.
- internal/review/gate.go — review verdict gate.
- internal/review/gate_test.go — tests for the gate.
- internal/review/types.go — review result structs.

## Conventions
- Standard library only: go.mod has no require block; keep this CLI dependency-free (SC-GO-001).
- `go vet ./...` clean and `go test ./...` green before a change is called done (SC-GO-001).
- Tests sit beside the code as *_test.go; extend internal/llm/client_test.go and internal/review/gate_test.go rather than adding a separate test tree.
- Each area package under internal/ keeps its structs in types.go; main.go is the only Go file at the root.
- The Go version is pinned in go.mod and CI reads it via go-version-file; keep the golang:1.24-alpine builder in step with it.
- Build stays static: CGO_ENABLED=0 GOOS=linux with -ldflags="-s -w" for the alpine runtime.
- No catalog-info.yaml exists yet; one with owner, lifecycle and dependencies is still owed (SC-REPO-003).

## Boundaries
- Never tag or move v1 by hand: a push to main runs move-v1, and every caller pinned @v1 picks that commit up immediately.
- Do not rename the module path github.com/Simplifying-Cloud/pr-review-action; all internal imports depend on it.
- Assume nothing in the runtime image beyond /bin/review and ca-certificates.
- No GitHub token or LLM API key in the repository; credentials come from the runtime's secret store (SC-SEC-001).

## Dependencies
Depends on: none recorded.
Depended on by: none recorded.
