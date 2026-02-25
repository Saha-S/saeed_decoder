// Package repository contains infrastructure interfaces and implementations.
package repository

// ArtRepository defines encode/decode operations used by the service layer.
type ArtRepository interface {
	Decode(input string) (string, error)
	Encode(input string) (string, error)
}
