.PHONY: all
all: test check coverage

.PHONY: prepare
prepare:
	go mod tidy

.PHONY: test
test: prepare
	go test ./...

.PHONY: coverage
coverage:
	# Ignore (allow) packages without any tests
	go test ./... -coverprofile coverage.out
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func coverage.out -o coverage.txt
	tail -1 coverage.txt

# venv is a Python virtual environment with the tools for the pre-commit hooks and codespell.
venv:
	python3 -m venv venv
	venv/bin/pip install --upgrade pip
	venv/bin/pip install pre-commit==4.2.0
	venv/bin/pip install codespell

# Installs the pre-commit and commit-msg hooks, as default_install_hook_types in
# .pre-commit-config.yaml lists them.
.PHONY: pre-commit-install
pre-commit-install: venv
	venv/bin/pre-commit install

.PHONY: pre-commit
pre-commit: venv
	venv/bin/pre-commit run --all-files

# codespell checks the tracked files, except test data and the vendored xml package.
.PHONY: codespell
codespell: venv
	git ls-files -z -- ':!:*testdata/*' ':!:xml/*' | xargs -0 venv/bin/codespell -L nD

# check runs all pre-commit hooks, which include golangci-lint, and codespell.
.PHONY: check
check: prepare pre-commit codespell

# images/social-preview.png is the social preview of the repository: the logo
# centred on the 1280x640 that GitHub asks for, on the logo's background colour.
# It is rendered from the logo itself, since an SVG that refers to another file
# shows without it where SVGs are displayed as images, as on GitHub. GitHub has
# no API for the social preview, so a new one is uploaded by hand in the
# repository settings.
images/social-preview.png: images/dash-mpd-logo.svg
	rsvg-convert --page-width 1280 --page-height 640 --width 1176 --height 470 \
		--left 52 --top 85 --background-color '#0f172a' -o $@ $<

.PHONY: update
update:
	go get -t -u ./...
