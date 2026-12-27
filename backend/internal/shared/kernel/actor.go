// Package kernel holds only concepts genuinely shared by every module:
// the authenticated actor, identifiers, pagination and the clock port.
package kernel

import "context"

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleSales   Role = "sales"
	RoleSupport Role = "support"
)

func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleManager, RoleSales, RoleSupport:
		return true
	}
	return false
}

// Actor is the authenticated principal. Every business query is scoped by
// TenantID; data-scope rules additionally depend on Role and UserID.
type Actor struct {
	UserID    string
	TenantID  string
	Email     string
	FullName  string
	Role      Role
	Territory string
}

// SeesWholeTenant reports whether the actor may read every record in the
// tenant. Sales and support are restricted to records they own/handle.
func (a Actor) SeesWholeTenant() bool {
	return a.Role == RoleAdmin || a.Role == RoleManager
}

func (a Actor) IsAdmin() bool { return a.Role == RoleAdmin }

type actorContextKey struct{}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorContextKey{}, actor)
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorContextKey{}).(Actor)
	return actor, ok
}
