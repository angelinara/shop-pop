BOLD := `printf "\033[1m"`
RED := `printf "\033[31m"`
RESET := `printf "\033[0m"`
# Where `just install` puts tparse and golangci-lint; Homebrew's Go leaves it off the PATH.
go_bin := '$(go env GOPATH)/bin'

# List recipes
default:
    @just --list

# Install tools and dependencies
[group('setup')]
install: githooks
    @brew install node # runs the site, its checks and its tests
    @brew install go # builds the Go binary
    @brew install betterleaks # the pre-push hook's secret scan
    @brew install shellcheck # run by `just lint`
    @brew install jq # run by .claude/hooks/openspec-summary.sh
    @cd website && npm ci
    @npm install -g @fission-ai/openspec
    @go install github.com/mfridman/tparse@latest
    @curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.15.0

# Install Git hooks
[group('setup')]
githooks:
    @git config core.hooksPath hooks

# Update dependencies
[group('setup')]
update:
    @cd website && npm update
    @go get -u -t ./cmd/... ./internal/... && go mod tidy # -t includes test-only dependencies such as testify

# Run unit tests
[group('dev')]
test:
    @echo "{{RED}}{{BOLD}}Running Go tests...{{RESET}}"
    @go test -count=1 -cover -json ./cmd/... ./internal/... | PATH="{{ go_bin }}:$PATH" tparse -progress -format plain # -count=1 disables test caching
    @echo "{{RED}}{{BOLD}}Running TypeScript tests...{{RESET}}"
    @cd website && npm test -- --coverage --coverage.reporter=text --coverage.include='src/**/*.ts'

# Write the products the site shows, made fresh each time and not committed
[private]
export:
    @go run ./cmd/shop-pop export > website/products.json

# Lint, type-check and check formatting
[group('dev')]
lint: export
    @echo "{{RED}}{{BOLD}}Linting Go...{{RESET}}"
    @PATH="{{ go_bin }}:$PATH" golangci-lint run ./cmd/... ./internal/...
    @echo "{{RED}}{{BOLD}}Linting site...{{RESET}}"
    @cd website && npm run lint
    @cd website && npm run check
    @cd website && npx prettier --check src eslint.config.js astro.config.mjs
    @echo "{{RED}}{{BOLD}}Linting shell scripts...{{RESET}}"
    @git ls-files '*.sh' '*.bash' '*hooks/*' | xargs shellcheck

# Build the Go binary and the site
[group('dev')]
build: export
    @echo "{{RED}}{{BOLD}}Building Go binary...{{RESET}}"
    @go build -o bin/shop-pop ./cmd/shop-pop
    @echo "{{RED}}{{BOLD}}Building site...{{RESET}}"
    @cd website && npm run build

# Run the site locally
[group('dev')]
run: export
    @cd website && npm run start
