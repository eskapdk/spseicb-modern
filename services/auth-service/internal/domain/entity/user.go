// Package entity holds the pure domain objects of the auth service.
// Per the project constitution these structs must stay free of framework
// imports (no gorm, gin or grpc) so the domain layer has no outward dependency.
package entity

import "github.com/google/uuid"

// User is the authenticated principal resolved from an access token.
type User struct {
	ID    uuid.UUID
	Email string
	Roles []string
}
