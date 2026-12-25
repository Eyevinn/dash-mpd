### Changed

- Errors for attribute values name the element and attribute, as in `Period@start="-PT4S": duration cannot be negative`.
  They are of the new type `*xml.UnmarshalAttrError`, so use `errors.As` to get a `ParseDurationError`.
