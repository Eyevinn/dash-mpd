### Fixed

- `ParseDuration`, and thereby reading an MPD, rejects days after the `T`, such as `PT1D`,
  which is not a valid `xs:duration`.
