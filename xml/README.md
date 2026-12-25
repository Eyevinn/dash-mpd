# Patched XML

The handling of XML name spaces in the Go standard library `encoding/xml` is incomplete,
and has a number of quirks and limitations which makes it impossible to generate
namespaces and namespace prefixes in the standard way we see in many places including
XML schemas and DASH MPDs.

There are a number of pull requests to improve the situation, and in particular
[PR #48641 - encoding/xml: support xmlns prefixes](https://github.com/golang/go/pull/48641)
includes an extension to the XML struct tags that make it possible to specify name
space prefixes.

This package is a copy of PR#48641. More specifically, commit
`a79fce7705e3102ca642bb981bb3829b3fa0824f` from the branch `xmlns-fixes` in
[ydnar/go](https://github.com/ydnar/go), which is rebased on Go master
as of 2024-10-28.

Hopefully, this code will be merged into the Go standard library at some point.

Escaping tab and newline in `CharData` byte content led to problems with some
DASHSchema test content, so this is disabled: `EscapeText` passes
`escapeNewline=false`, and the `'\t'` case is removed from `escapeText`. Tab and
newline are still escaped in `(*printer).EscapeString`, which is used for
attribute values.

`Decoder.text` no longer stops at a `>`. That check, commented as handling unquoted
attribute names, only ever ran on character data (`attrval` reads unquoted values
itself), and it left the `>` unread, so the decoder returned empty `CharData` forever.

Two fixes made in Go master after 2024-10-28 are ported by hand:

- CVE-2026-56859 (Go commit `ccb0514cb`): the unmarshal depth limit follows the
  decoder's element stack, so `DecodeElement` called from an `UnmarshalXML` method
  no longer restarts the count.
- Go commit `a6351c94f`: `EncodeToken` rejects a `Comment` containing `--`, and writes
  a space before `-->` when the comment ends in `-`.

An error from unmarshaling an attribute value is wrapped in an `UnmarshalAttrError`, which is
not in `encoding/xml`. It names the element and attribute, and has the value and line.
