package mcp

import (
	"context"
	"errors"

	"github.com/google/uuid"
	domainuser "github.com/pl3lee/chipin/api/internal/domain/user"
)

var errNoPrincipal = errors.New("this tool must be called over an authenticated MCP connection")

type principalContextKey struct{}

// WithPrincipal stores the person an MCP request authenticated as. The HTTP
// layer that mounts this server calls it once per request, so every tool call
// made by that request acts as that person.
func WithPrincipal(ctx context.Context, user domainuser.User) context.Context {
	return context.WithValue(ctx, principalContextKey{}, user)
}

// PrincipalFromContext returns the person an MCP tool call authenticated as.
func PrincipalFromContext(ctx context.Context) (domainuser.User, error) {
	return principalFromContext(ctx)
}

// principalFromContext returns the authenticated caller of the current tool
// call.
func principalFromContext(ctx context.Context) (domainuser.User, error) {
	user, ok := ctx.Value(principalContextKey{}).(domainuser.User)
	if !ok || user.ID == uuid.Nil {
		return domainuser.User{}, errNoPrincipal
	}

	return user, nil
}
