# Conformance vectors

Language-neutral interop vectors shared by every `aolib-*` binding. Each vector
pins one packet's canonical wire bytes in both formats:

```
{ "id", "header", "receiver", "fanta": "HEADER#...#%", "json": { "$header": ..., ... } }
```

Each binding has a test (`go/conformance_test.go`,
`ts/tests/conformance.test.ts`, `rust/tests/conformance.rs`) that, per vector,
decodes both wire forms, asserts they yield the same packet, and re-encodes to
each form checking it matches the pinned bytes exactly (JSON in the spec's key
order). Because every binding validates against the
same vectors, passing them means the bindings emit and accept identical wire
data: they interoperate.

A packet marked `x-json-only` has `"fanta": null`: a binding checks only its JSON
form, and that encoding it in FantaCode is an error.

The vectors are the reviewed oracle, not a dump of one binding's output; keep
them spec-correct.

## Coverage

Every packet schema, in each direction, has at least one vector. Strings carry
`#`/`&`/`%`/`$` wherever a field allows them, so escaping is checked
everywhere.

## Extended vectors

`extended.json` has the same form as `vectors.json` and pins spec rules the Go,
C++ and Qt bindings implement before the others: free-text positions
(`x-known-values`), optional properties (`BN` without a position, the MS blip
name and slide) and the custom shout name (`4&name`).

## Lenient decoding

`lenient.json` holds malformed packets real servers send (a missing trailing
field, blank numbers). They can't round-trip, so each binding only checks that
the fanta form decodes to the same packet as the JSON form.

`lenient-extended.json` holds the same kind of vectors for rules only the Go, C++
and Qt bindings implement before the others: an MS with an unknown number in an
enum field, odd yes/no and number slots (`x-fanta-unknown`) and the escaped or bare forms of a custom shout.
A frame that an MS to the client is refused for (`x-fanta-min-slots`) cannot be a
vector, so each binding tests that itself.
