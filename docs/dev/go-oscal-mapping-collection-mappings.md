# `go-oscal` cannot decode a mapping collection whose `mappings` is an array

**Status: written, not filed** (as of 2026-12-02). This is a defect in a third-party library
([`defenseunicorns/go-oscal`](https://github.com/defenseunicorns/go-oscal)), not in this estate.
Filing it upstream is the repository owner's call, so it is recorded here with its evidence.
Everything below the line is written to be filed as-is.

Found by #127, while pulling SPARC's mapping documents: a test that a pulled mapping changes
nothing the mock serves failed, because the mock reported the mapping as a document that does
not decode. The mock now decodes only the models it reads (`internal/view/load.go`), so this
defect no longer reaches it. P2, which reads mappings for the KSI column axis, has to read them
without go-oscal's `MappingCollection` type until this is fixed.

---

## Summary

The OSCAL schema lets `mapping-collection.mappings` be either one `mapping` object or an array
of them. `go-oscal` types the field as one `Mapping`, so a schema-valid document that uses the
array form fails `json.Unmarshal` into the typed structs. `go-oscal`'s own validator accepts the
same document.

## Affected

| | |
|---|---|
| Released | **v0.7.2** and **v0.7.3**, measured 2026-12-02 |
| Type packages | `oscal-1-2-1`, `oscal-1-2-2` and `oscal-1-2-3`, the three that carry `MappingCollection` |
| Not a version-skew issue | The 1.2.1 and 1.2.3 schemas define `mappings` the same way |

## What OSCAL specifies

In `oscal_complete_schema-1-2-3.json`, `oscal-mapping:mapping-collection` defines:

```json
"mappings": {
  "anyOf": [
    { "$ref": "#/definitions/oscal-complete-oscal-mapping-common:mapping" },
    { "type": "array", "minItems": 1,
      "items": { "$ref": "#/definitions/oscal-complete-oscal-mapping-common:mapping" } }
  ]
}
```

That is the JSON form of a metaschema group whose `in-json` is singleton-or-array. Both forms are
valid OSCAL. A producer that writes a list writes the array form, and so does every collection
with more than one mapping.

## What `go-oscal` generates

```go
type MappingCollection struct {
	...
	Mappings   Mapping           `json:"mappings" yaml:"mappings"`
	...
}
```

Only the first `anyOf` branch is represented.

## Why

This is the only singleton-or-array property in the 1.2.3 complete schema. A query over every
definition's properties for an `anyOf` with an `array` branch returns exactly one:
`oscal-mapping:mapping-collection` → `mappings`. No other model exercises the generator's
handling of this shape, which explains why it went unnoticed. The neighbouring arrays,
`Mapping.Maps` and `Map.Sources` / `Map.Targets`, are plain arrays in the schema and are typed
correctly as slices.

## Impact

- A consumer that decodes OSCAL into `go-oscal`'s types cannot read a multi-mapping collection
  at all, and cannot read a single-mapping collection written in array form.
- The failure is loud, so no data is lost silently, but schema validation and typed decoding
  disagree about the same document.
- Marshalling from the typed structs can only produce the singleton form, so a collection with
  more than one mapping cannot be built with these types.

## Suggested fixes

1. Type the field as `[]Mapping`, with a custom `UnmarshalJSON` that accepts either a single
   object or an array, and marshal it as an array. This matches every other repeated field and
   keeps both valid inputs readable.
2. Alternatively, generate a small singleton-or-array wrapper type for any `anyOf` that
   combines a `$ref` with an array of the same `$ref`, so the next such property is handled too.

## Reproducer

The document is a mapping collection in the form
[SPARC](https://github.com/risk-sentinel/sparc) exports. It is
`internal/sparc/testdata/sparc-ksi-crosswalk.json` in this repository: one mapping with four
entries, with `mappings` as a one-element array.

```bash
mkdir repro && cd repro
cp <path-to>/sparc-ksi-crosswalk.json mapping.json
# save the program below as main.go
go mod init repro
go mod edit -require=github.com/defenseunicorns/go-oscal@v0.7.3
go mod tidy
go run .
```

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/defenseunicorns/go-oscal/src/pkg/validation"
	oscal "github.com/defenseunicorns/go-oscal/src/types/oscal-1-2-1"
)

func main() {
	b, err := os.ReadFile("mapping.json")
	if err != nil {
		panic(err)
	}
	v, err := validation.NewValidator(b)
	if err != nil {
		panic(err)
	}
	fmt.Println("schema validation:", v.Validate())

	var doc oscal.OscalCompleteSchema
	fmt.Println("typed decode:     ", json.Unmarshal(b, &doc))
}
```

Output, identical on v0.7.2 and v0.7.3:

```text
schema validation: <nil>
typed decode:      json: cannot unmarshal array into Go struct field OscalCompleteSchema.mapping-collection.mappings of type oscalTypes_1_2_1.Mapping
```

Importing `oscal-1-2-3` instead gives the same error against `oscalTypes_1_2_3.Mapping`.

## Environment

| | |
|---|---|
| Go | 1.27.4, darwin/arm64 |
| go-oscal | v0.7.2 and v0.7.3 |
| Measured | 2026-12-02 |
