// Package service holds the business logic (the Java service package), one
// file per API group (account.go, archive.go, ...).
//
// The static fromDto()/toRows() helpers that lived on the Java response
// classes are placed next to the service that uses them, not in package dto,
// so that dto does not depend on gamedata.
package service
