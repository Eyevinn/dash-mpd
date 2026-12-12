# Contributing to dash-mpd

Contributions are welcome, as issues and as pull requests against the `main` branch.
Coding agents follow these conventions too, with the additions in [AGENTS.md](AGENTS.md).

## Setting up

The module needs Go 1.25 or later. Test and lint with

    make test
    make check

`make check` runs the pre-commit hooks on all files and `codespell` on the tracked files. Run a
single test with `go test -run TestName ./mpd`.

Pre-commit hooks run `go fmt`, `golangci-lint`, the unit tests and the changelog check, and check
the commit message. Install them once per clone with

    make pre-commit-install

which creates a Python virtual environment in `venv` with `pre-commit` and `codespell`, and installs
both the pre-commit and the commit-msg hook.

## Contributing code

1. Create a branch from `main`, or fork the repo.
2. Add tests for the code you add or change.
3. If you change an API, update its documentation.
4. Make sure the tests pass.
5. For a change that users will notice, add a changelog entry file to [changelog.d](changelog.d/)
   instead of editing [CHANGELOG.md](CHANGELOG.md), as described in
   [changelog.d/README.md](changelog.d/README.md).
6. Open a pull request.

Your contributions are understood to be under the same MIT License that covers the project.

### Working with coding agents

Changes written with the help of a coding agent are welcome. Credit the agent as a co-author with a
`Co-Authored-By:` trailer in each commit it helped write, naming the agent and its model, for example
`Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. The person who opens the pull request is
its author, reviews what the agent wrote and answers questions about it.

## Commit messages

Commit messages follow the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
specification, which the commit-msg hook checks with [commitlint](https://commitlint.js.org) as
configured in [.commitlintrc.yaml](.commitlintrc.yaml). The type is one of `feat`, `fix`, `perf`,
`refactor`, `test`, `docs`, `ci`, `build`, `chore`, `style` and `revert`, in lower case, and the
subject does not end with a period. Use the package as scope where it helps. A `!` after the type or
scope marks a breaking change. Examples:

- `feat(mpd): add CICP and Dolby 2015 AudioChannelConfiguration schemes`
- `fix(mpd): parse and write GroupLabel elements as GroupLabel`
- `feat(mpd)!: align with final DASH 6th edition schema`
- `fix(xml): stop Decoder looping forever on '>' in character data`

The subject says what the commit does. The body says why: what was broken, how it was found and what
the change affects.

## Code conventions

### Specification and schema

The MPD structures follow ISO/IEC 23009-1 6th edition and its XML schema, as described in
[README.md](README.md). Since `MPD.Write` and `xml.Marshal` write elements and attributes in the
order of the struct fields, fields follow the order of the schema. Elements that can repeat are
slices with plural names, such as `Periods`. An optional attribute whose absence means something
else than its zero value is a pointer, such as `EventType.Duration`.

Code that implements a rule of a specification says in a comment which clause or table it follows.
ISO and SCTE texts are copyrighted, so paraphrase them instead of quoting.

### The xml package

The [xml](xml/) package is a copy of Go's `encoding/xml` with namespace prefix support, and the `mpd`
package must be used with it rather than with `encoding/xml`. Keep it close to its upstream so that
Go fixes can be ported; the `go fmt` hook skips it. Record each change from upstream, and each fix
ported from Go, in [xml/README.md](xml/README.md), and port the Go tests with the fixes.

### Tests

Tests use [testify](https://github.com/stretchr/testify)'s `require` package. `TestDecodeEncodeMPDs`
in [mpd/mpd_test.go](mpd/mpd_test.go) reads every MPD in the directories it lists under
[mpd/testdata](mpd/testdata/), writes it again and checks that the result is the same XML. For a new
element or attribute, add an MPD that uses it to one of those directories, and note where it comes
from in that directory's README.md. A failing round trip writes the output MPD to `mpd/`, which git
ignores.

### Comments and changelog

Code comments describe the current behaviour. What was broken before and why it changed belongs
in the commit message and the pull request description.

For each change that users will notice, add a file to [changelog.d](changelog.d/) instead of editing
[CHANGELOG.md](CHANGELOG.md), as described in [changelog.d/README.md](changelog.d/README.md). Keep
each entry to one or two lines that say what changed and name the affected API, element or attribute.
The entries move into CHANGELOG.md when a version is released.

### Documentation

The guide to the library is the package documentation in [mpd/doc.go](mpd/doc.go), shown on
[pkg.go.dev](https://pkg.go.dev/github.com/Eyevinn/dash-mpd/mpd), and [README.md](README.md). Update
them when you change how the library is used.

## Releases

Maintainers prepare release vX.Y.Z in a pull request `docs: vX.Y.Z CHANGELOG update` from a branch
`release-vX.Y.Z`. It moves the changelog entries into CHANGELOG.md as described in
[changelog.d/README.md](changelog.d/README.md). Before 1.0, a new API or a breaking change gives a
minor version and fixes only a patch version.

After the merge, check `main` with `scripts/check-changelog.sh vX.Y.Z` and create the GitHub release
`vX.Y.Z` on it, with the version's CHANGELOG.md section as release notes, which also creates the tag.
A tag is permanent for Go modules, since the module proxy caches it, so never move or reuse one.
