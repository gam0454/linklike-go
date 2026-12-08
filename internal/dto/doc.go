// Package dto contains the JSON request/response models (the Java dto
// package), one file per API group (account.go, archive.go, ...).
//
// NOTE on JSON fidelity with the Java/Jackson version:
//   - Fields Jackson serialised as `null` are pointers (nil => null).
//   - Fields Jackson serialised as `[]` are slices that callers MUST
//     initialise with a non-nil value (a nil slice would marshal to null).
//   - Enums are plain ints and marshal as numbers (@JsonValue).
package dto
