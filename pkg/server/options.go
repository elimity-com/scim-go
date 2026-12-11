package server

import (
	"net/http"

	"github.com/supabase-community/scim-go/pkg/core"
)

type Option[T any] func(T)

func ErrorHandler(fn func(*http.Request, error)) Option[*Server] {
	return func(s *Server) { s.errorHandler = fn }
}

// DefaultCount sets the page size used when a client omits "count", per RFC 7644, Section 3.4.2.4.
func DefaultCount(n int) Option[*Server] {
	return func(s *Server) { s.limits.DefaultCount = n }
}

// MaxPatchOperations caps the operations of one PATCH request; larger requests get 413, and zero lifts the cap.
func MaxPatchOperations(n int) Option[*Server] {
	return func(s *Server) { s.limits.MaxOperations = n }
}

// MaxPatchFilterEvaluations caps the value filter clause checks of one PATCH request; costlier requests get 413, and zero lifts the cap.
func MaxPatchFilterEvaluations(n int) Option[*Server] {
	return func(s *Server) { s.limits.MaxFilterEvaluations = n }
}

// MaxPatchWriteBytes caps the bytes a PATCH request's add and replace operations may write; costlier requests get 413, and zero lifts the cap.
func MaxPatchWriteBytes(n int) Option[*Server] {
	return func(s *Server) { s.limits.MaxWriteBytes = n }
}

// AcceptStringBooleans lets PATCH operations set a boolean attribute to "true" or "false", in any case, as Microsoft
// Entra ID sends them; RFC 7643 requires a JSON boolean, so it is off by default.
func AcceptStringBooleans() Option[*Server] {
	return func(s *Server) { s.limits.AcceptStringBooleans = true }
}

// AcceptStringValues lets PATCH add and replace operations set a single-valued complex attribute with a "value"
// sub-attribute to a string, which they store as that sub-attribute, as Microsoft Entra ID sends the enterprise
// extension's manager; RFC 7643 requires a JSON object, so it is off by default.
func AcceptStringValues() Option[*Server] {
	return func(s *Server) { s.limits.AcceptStringValues = true }
}

// CreateFilteredValues lets add and replace operations whose path filters a multi-valued attribute create the value the
// filter describes when no value matches it, as Microsoft Entra ID expects when it sets a new phone number or address.
// It only applies to a filter that compares sub-attributes with "eq", joined by "and". RFC 7644, Section 3.5.2.3
// requires a replace that matches no value to fail with "noTarget", so it is off by default.
func CreateFilteredValues() Option[*Server] {
	return func(s *Server) { s.limits.CreateFilteredValues = true }
}

// MaxBodySize caps the request body; larger bodies get 413, per RFC 7644, Section 3.12.
func MaxBodySize(n int64) Option[*Server] {
	return func(s *Server) { s.maxBodySize = n }
}

// WithBaseURL sets the public base URL that each generated meta.location starts with, per RFC 7643, Section 3.1.
func WithBaseURL(baseURL string) Option[*Server] {
	return func(s *Server) { s.baseURL = baseURL }
}

func WithResource(resource Registration) Option[*Server] {
	return func(s *Server) { s.registrations = append(s.registrations, resource) }
}

// WithAuthentication advertises scheme and enforces it on every endpoint but /ServiceProviderConfig, per RFC 7643, Section 5.
func WithAuthentication(scheme *core.AuthenticationScheme, middleware func(http.Handler) http.Handler) Option[*Server] {
	return func(s *Server) {
		s.config.Authentication(scheme)
		previous := s.authenticate
		s.authenticate = func(next http.Handler) http.Handler { return middleware(previous(next)) }
	}
}
