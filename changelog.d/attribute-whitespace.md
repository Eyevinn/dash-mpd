### Fixed

- Durations and `FloatInf64` attributes such as `@availabilityTimeOffset` can have whitespace around
  the value, such as `" PT4S "`, which the MPD schema allows, instead of giving an error.
