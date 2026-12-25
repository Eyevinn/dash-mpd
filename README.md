<img src="images/dash-mpd-logo.svg" alt="dash-mpd – a complete MPEG-DASH MPD parser and writer in Go" width="480">

![Test](https://github.com/Eyevinn/dash-mpd/workflows/Go/badge.svg)
[![golangci-lint](https://github.com/Eyevinn/dash-mpd/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/Eyevinn/dash-mpd/actions/workflows/golangci-lint.yml)
[![GoDoc](https://godoc.org/github.com/Eyevinn/dash-mpd?status.svg)](http://godoc.org/github.com/Eyevinn/dash-mpd)
[![license](https://img.shields.io/github/license/Eyevinn/dash-mpd.svg)](https://github.com/Eyevinn/dash-mpd/blob/master/LICENSE)

This MPEG-DASH MPD implementation is meant to include all elements from
the MPEG DASH specification (ISO/IEC 23009-1 6'th edition) by starting from the
MPD XML schema and auto-generating all data structures.
It should also handle namespaces and schemaLocation properly.

It has been enhanced with extra structures from the Common Encryption specification
ISO/IEC 23001-7 and proprietary structures and name spaces for some DRM systems.

## XML Schemas

The XML Schema for MPEG DASH MPD being used is the 6'th edition fetched from the
[DASHSchema repo](https://github.com/MPEGGroup/DASHSchema) `6th-Ed` branch at
commit `cc941bd`.

It was fed to a forked modified version of [xgen](https://github.com/xuri/xgen).
The fork modified `xgen` so that it could deal with DOCTYPE,
and also removed the suffix `Attr` from all attribute names. The fork can be found at
[tobbee xgen](https://github.com/tobbee/xgen/tree/shorten-attr).

The process of generating this start MPD structures is done in the Github repo
[tobbee/mpdgen](https://github.com/tobbee/mpdgen). The output provided the starting
point for the MPD type of this project.

## Adjustments of the MPD structures

Mapping of the full MPD Schema to Go structures provides a good start, but it has some
limitations and issues. Therefore, all structures have been scrutinized, and modified where
needed. The main modifications made were:

* Change of top-level MPD type
* Add xlink name space
* Change some attributes to remove `omitempty` or become pointers.
  An example is `availabilityTimeComplete`. It is boolean, but it should either have the
  value `false` or be absent
* Add type comments and document enum values for certain types
* Change names to plural for all subelement slices, e.g. Periods instead of Period
* Add ContentProtection elements and corresponding name spaces

## SCTE-35

DASH events carrying SCTE-35 splice information sections are supported with
types defined in `mpd/scte35.go`, mapped from
[`scte_35_20230713.xsd`](https://schemas.scte.org/35/) (ANSI/SCTE 35 2023r2).
The `<Signal>` wrapper element specified by SCTE 214-1 is exposed as
`EventType.Signal` and the alternative direct form (SCTE-35
`SpliceInfoSection` placed straight under `Event`, as emitted by AWS
MediaTailor and others) is exposed as `EventType.SpliceInfoSection`. Use the
`(*EventType).SpliceInfo` helper to read either form uniformly.

Two SCTE-35 namespace URIs are seen in the wild for the same schema:

* `http://www.scte.org/schemas/35` — the canonical URI, declared as
  `targetNamespace` by every XSD since 2020 (constant `mpd.SCTE35Namespace`).
* `http://www.scte.org/schemas/35/2016` — a legacy URI still produced by a
  large fraction of packagers (constant `mpd.SCTE35Namespace2016`).

Each SCTE-35 type embeds an unnamed `XMLName xml.Name` field. On unmarshal the
namespace URI is captured from the input document; on marshal it is replayed
verbatim. An unmarshal/marshal round trip therefore preserves whichever URI
the source manifest used — including the legacy 2016 variant. This is a
deliberate exception to the "output names are fixed, and may differ from the
input names" limitation listed below: SCTE-35 namespaces are passed through.

A fresh value should be built via the `New*` constructors (`mpd.NewSignal`,
`mpd.NewSpliceInfoSection`, `mpd.NewTimeSignal`, …) so that `XMLName` is set
to the canonical URI by default. Bypassing them with a struct literal is
legal but the resulting element will fall back to the Go type name when
marshaled.

```go
sig := mpd.NewSignal()
sis := mpd.NewSpliceInfoSection()
tier := uint16(4095)
sis.Tier = &tier
sis.TimeSignal = mpd.NewTimeSignal()
ptsTime := uint64(7835775000)
sis.TimeSignal.SpliceTime = mpd.NewSpliceTime()
sis.TimeSignal.SpliceTime.PtsTime = &ptsTime
sig.SpliceInfoSection = sis
event.Signal = sig
```

A representative set of round-trip fixtures lives in `mpd/testdata/scte35/`.

## SCTE-214

The MPD extensions defined by ANSI/SCTE 214-1 2024 (MPEG DASH for IP-Based
Cable Services Part 1: MPD Constraints and Extensions) are supported with
types and constants in `mpd/scte214.go`:

* `supplementalProfiles` and `supplementalCodecs` attributes
  (`SCTE214SupplementalProfiles`, `SCTE214SupplementalCodecs`) on
  `RepresentationBaseType`, and thereby on AdaptationSet, Representation and
  SubRepresentation. Both are space-separated lists, used e.g. for
  backwards-compatible Dolby Vision and HDR10+ signalling.
* `ContentIdentifier` elements (`SCTE214ContentIdentifiers`) on
  `DescriptorType` for UPID-based asset identification inside
  `AssetIdentifier` and `SupplementalProperty` descriptors with the
  `urn:scte:dash:asset-id:upid:2015` scheme.
* The descriptor scheme URIs defined by the specification as
  `SCTE214SchemeId*` constants.

All extension elements and attributes belong to the
`urn:scte:dash:scte214-extensions` namespace (`mpd.SCTE214Namespace`). The
`scte214` prefix is emitted on marshal, declared on the carrying element; on
unmarshal any prefix bound to the namespace URI is matched.

```go
rep := mpd.NewRepresentation()
rep.Codecs = "hvc1.2.4.L120.b0"
rep.SCTE214SupplementalCodecs = "dvh1.08.03"
rep.SCTE214SupplementalProfiles = "db1p"

asset := mpd.NewDescriptor(mpd.SCTE214SchemeIdAssetIdUpid, "", "")
asset.SCTE214ContentIdentifiers = []*mpd.SCTE214ContentIdentifierType{
    mpd.NewSCTE214ContentIdentifier("EIDR", "10.5240/EA73-79D7-1B2B-B378-3A73-M"),
}
period.AssetIdentifier = asset
```

A representative set of round-trip fixtures lives in `mpd/testdata/scte214/`.

## XML handling

The handling of XML name spaces in the Go standard library `encoding/xml` is incomplete,
and has a number of quirks and limitations which makes it impossible to generate
namespaces and namespace prefixes in the standard way used in many places including
XML schemas and DASH MPDs.

There are a number of pull requests to improve the situation, and in particular
[PR #48641 - encoding/xml: support xmlns prefixes](https://github.com/golang/go/pull/48641)
includes an extension to the XML struct tags that make it possible to specify name
space prefixes.

Since this functionality has not yet made its way into the standard library, after more
than four years, the full patched version of the `encoding/xml` package is included here
in the `xml` directory. The vendored copy tracks the current head of PR #48641 rebased on
Go master, and therefore includes stdlib fixes made since Go 1.17 (notably CVE-2022-30633
and several panic fixes). See `xml/README.md` for the exact commit.
Therefore, the `github.com/Eyevinn/dash-mpd/xml` package should
be used together with the XML structure in the package, rather than the standard library version.
The package functions `mpd.ReadFromFile()`, `mpd.ReadFromString()`, and `mpd.Write()` do use
that XML library.

## Limitations to MPD manipulations

Since the MPD is mapped to Go structures, there are some limitations to what can be processed
and how the output looks:

1. Only elements and attributes specified in the data structures are kept. Unknown elements and
   attributes are silently discarded.
2. All XML comments are removed
3. The output order of XML attributes is given by the order in the structure, which is in turn
   comes from the XML schema. The order is therefore often different from the input document.
4. Mapping to float numbers may not preserve the exact value of the input.
5. Addition of extra name spaces, such as specific DRM systems must be done explicitly.
6. In the output, the name-spaces are added to the level where they are used and not at the top MPD level.
   The output names are also fixed, and may differ from the input names.
7. Durations are mapped to nanoseconds and back. This may change the duration slightly. All trailing zeros
   are also removed, as are the minutes and seconds counts if they are zero and a bigger unit is present.
   Days, months (30 days) and years (12 months) are written as hours.

## Tests

The MPD marshaling/unmarshaling is tested by by using many MPDs in the `testdata/schema-mpds`,
`testdata/go-dash-fixtures`, and `testdata/livesim` directories.
See the README.md files in these directories for their
origins and the small tweaks needed to make durations and some other values consistent after a
unmarshaling/marshaling process.

## Performance

Including all elements, including rarely used ones, has some performance penalty.
One such contribution comes from matching attributes which is done in a linear fashion.
Some benchmark tests are included in the `mpd/mpd_test.go` file.

## Contributing

This project follows Semantic Versioning and
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/). Changes are listed in
[CHANGELOG.md](CHANGELOG.md), and pull requests add their entries to [changelog.d](changelog.d/).
See [CONTRIBUTING.md](CONTRIBUTING.md) for how to set up the [pre-commit hooks][precmt], the code
conventions and how releases are made.

## License

MIT, see [LICENSE](LICENSE).

The gopher in the logo is adapted from the Go gopher, created by
[Renée French](https://reneefrench.blogspot.com/) and licensed under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

## Support

Join our [community on Slack](http://slack.streamingtech.se) where you can post any questions regarding any of our open source projects. Eyevinn's consulting business can also offer you:

* Further development of this component
* Customization and integration of this component into your platform
* Support and maintenance agreement

Contact [sales@eyevinn.se](mailto:sales@eyevinn.se) if you are interested.

## About Eyevinn Technology

[Eyevinn Technology](https://www.eyevinntechnology.se) is an independent consultant firm specialized in video and streaming. Independent in a way that we are not commercially tied to any platform or technology vendor. As our way to innovate and push the industry forward we develop proof-of-concepts and tools. The things we learn and the code we write we share with the industry in [blogs](https://dev.to/video) and by open sourcing the code we have written.

Want to know more about Eyevinn and how it is to work here. Contact us at work@eyevinn.se!

[precmt]: https://pre-commit.com