.DEFAULT_GOAL := help

.PHONY: help test demo

help: ## 📖 Show available commands
	@awk -F ':.*## ' 'BEGIN { print "🧭 FSM Quest\n" } \
		/^[a-zA-Z0-9_-]+:.*## / { printf "  make %-8s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

test: ## 🧪 Run all Go tests
	@go test -v ./...

demo: ## 🎮 Play the interactive demo
	@go run ./cmd adventure-2.yaml
