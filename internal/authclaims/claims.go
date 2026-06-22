// Package authclaims defines the identity contract between auth-service and
// api-service.
//
// IMPORTANT: this file is DUPLICATED by hand in both repositories (there is no
// shared module). The copy in aircase-auth-service must stay byte-for-byte
// identical to this one. Any change here is a breaking change to both services.
package authclaims

// UserIDClaim is the JWT claim (and gin.Context key) that carries the owning
// user's hex-encoded Mongo ObjectID.
const UserIDClaim = "user_id"

// IntrospectRequest is the body of POST /api/v1/auth/introspect.
type IntrospectRequest struct {
	Token string `json:"token"`
}

// IntrospectResponse is the reply from POST /api/v1/auth/introspect
// (RFC 7662-style). When Active is false the other fields are omitted.
type IntrospectResponse struct {
	Active bool   `json:"active"`
	UserID string `json:"user_id,omitempty"` // hex-encoded Mongo ObjectID
	Exp    int64  `json:"exp,omitempty"`     // token expiry, Unix seconds
}
