package identity

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrNotFound             = errors.New("identity resource not found")
	ErrForbidden            = errors.New("operation is not permitted")
	ErrInvalidTenantName    = errors.New("tenant name is required")
	ErrInvalidSlug          = errors.New("slug must contain lowercase letters, numbers, and single hyphens")
	ErrInvalidWorkspaceName = errors.New("workspace name is required")
)

// TenantBootstrap is the atomic result of creating a tenant for an existing user.
// The repository must create the tenant, owner membership, personal workspace,
// and workspace-owner membership in one database transaction.
type TenantBootstrap struct {
	Tenant     Tenant
	Membership Membership
	Workspace  Workspace
}

// Repository is the persistence boundary for identity application use cases.
// Implementations must apply transaction-local RLS context on the same
// transaction used for each tenant-scoped operation.
type Repository interface {
	CreateTenantBootstrap(ctx context.Context, ownerID UserID, name, slug string) (TenantBootstrap, error)
	FindActiveMembership(ctx context.Context, tenantID TenantID, userID UserID) (Membership, error)
	CreateSharedWorkspace(ctx context.Context, tenantID TenantID, actorID UserID, name, slug string) (Workspace, error)
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// CreateTenant creates a tenant for an already authenticated user. User
// registration and authentication are deliberately handled by a separate flow.
func (s *Service) CreateTenant(ctx context.Context, ownerID UserID, name, slug string) (TenantBootstrap, error) {
	if s == nil || s.repository == nil {
		return TenantBootstrap{}, errors.New("identity repository is not configured")
	}
	if strings.TrimSpace(string(ownerID)) == "" {
		return TenantBootstrap{}, ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 160 {
		return TenantBootstrap{}, ErrInvalidTenantName
	}
	slug = strings.TrimSpace(slug)
	if !validSlug(slug) {
		return TenantBootstrap{}, ErrInvalidSlug
	}
	return s.repository.CreateTenantBootstrap(ctx, ownerID, name, slug)
}

// CreateSharedWorkspace creates a shared workspace. Only tenant owners and
// admins may create shared workspaces. The repository must repeat this check
// inside the transaction to avoid a time-of-check/time-of-use race.
func (s *Service) CreateSharedWorkspace(ctx context.Context, tenantID TenantID, actorID UserID, name, slug string) (Workspace, error) {
	if s == nil || s.repository == nil {
		return Workspace{}, errors.New("identity repository is not configured")
	}
	if strings.TrimSpace(string(tenantID)) == "" || strings.TrimSpace(string(actorID)) == "" {
		return Workspace{}, ErrForbidden
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 160 {
		return Workspace{}, ErrInvalidWorkspaceName
	}
	slug = strings.TrimSpace(slug)
	if !validSlug(slug) {
		return Workspace{}, ErrInvalidSlug
	}
	membership, err := s.repository.FindActiveMembership(ctx, tenantID, actorID)
	if err != nil {
		return Workspace{}, err
	}
	if membership.TenantID != tenantID || membership.UserID != actorID {
		return Workspace{}, ErrForbidden
	}
	if membership.Role != RoleOwner && membership.Role != RoleAdmin {
		return Workspace{}, ErrForbidden
	}
	return s.repository.CreateSharedWorkspace(ctx, tenantID, actorID, name, slug)
}

func validSlug(slug string) bool {
	if slug == "" || strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") || strings.Contains(slug, "--") {
		return false
	}
	for _, r := range slug {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			continue
		}
		return false
	}
	return true
}
