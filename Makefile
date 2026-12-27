.DEFAULT_GOAL := help

ADVENTURE ?= adventure-5.yaml
REPO_ROOT ?= $(CURDIR)

.PHONY: help test cli map web

help: ## 📖 Show available commands
	@awk -F ':.*## ' 'BEGIN { print "🧭 FSM Quest\n" } \
		/^[a-zA-Z0-9_-]+:.*## / { printf "  make %-8s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

test: ## 🧪 Run all Go tests
	@go test -v ./...

cli: ## 🎮 Play the interactive demo
	@go run ./cmd/cli $(ADVENTURE)

map: ## 🗺️  Generate an interactive adventure map in map.html
	@go run ./cmd/map "data/$(ADVENTURE)"

web: ## 🌐 Run the web server with Air hot restart
	@go run github.com/air-verse/air@v1.68.0 \
		-tmp_dir .air-web -misc.clean_on_exit true \
		-build.cmd "go build -o ./.air-web/web ./cmd/web" \
		-build.entrypoint ./.air-web/web \
		-build.include_dir cmd/web,pkg,data \
		-build.include_ext go,html,css,svg,yaml \
		-- '"$(REPO_ROOT)/data/$(ADVENTURE)"'