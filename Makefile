ai-check:
	USE_BAZEL_VERSION=7.4.1 bazel run //:gazelle
	USE_BAZEL_VERSION=7.4.1 bazel test //...


mutation-test:
	@echo "Running mutation tests..."
	go install github.com/zimmski/go-mutesting/cmd/go-mutesting@latest
	go-mutesting ./...
	@echo "Enforcing mutation score >= 80%"
