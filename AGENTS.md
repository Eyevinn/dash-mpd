# AGENTS.md

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. It has the code conventions, the commit message rules,
how to credit an agent as a co-author, how to add changelog entries in
[changelog.d](changelog.d/README.md) and how releases are prepared. In addition:

- End each commit message with a `Co-Authored-By:` trailer that names you and your model.
- Activate the virtual environment before committing, `source venv/bin/activate`, so that the
  pre-commit hooks find their tools. If the hooks are not installed, run
  `go fmt ./mpd/... ./examples/...`, `golangci-lint run`, `make test` and `scripts/check-changelog.sh`
  before committing.
- Don't edit CHANGELOG.md in a pull request that changes code. Add a file to changelog.d instead.
- Only commit messages and pull request descriptions tell history: what was broken, why it changed,
  and measurements. Code comments, test comments and changelog entries describe the current behaviour.
