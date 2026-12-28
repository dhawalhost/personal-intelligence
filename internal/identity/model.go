// Package identity defines MARLOW's identity and tenancy domain types.
package identity

import (
	"errors"
	"strings"
)

var (
	ErrInvalidEmail       = errors.New("email is required")
	ErrInvalidDisplayName = errors.New("display name is required")
	ErrInvalidRole        = errors.New("invalid membership role")
	ErrInvalidWorkspace   = errors.New("invalid workspace kind")
)

type TenantID string
type UserID string
type WorkspaceID string
type ServicePrincipalID string

type TenantStatus string

const (
	TenantActive    TenantStatus = "active"
	TenantSuspended TenantStatus = "suspended"
	TenantClosed    TenantStatus = "closed"
)

type MembershipRole string

const (
	RoleOwner  MembershipRole = "owner"
	RoleAdmin  MembershipRole = "admin"
	RoleMember MembershipRole = "member"
	RoleViewer MembershipRole = "viewer"
)

type WorkspaceRole string

const (
	WorkspaceOwner  WorkspaceRole = "owner"
	WorkspaceAdmin  WorkspaceRole = "admin"
	WorkspaceEditor WorkspaceRole = "editor"
	WorkspaceViewer WorkspaceRole = "viewer"
)

type WorkspaceKind string

const (
	WorkspacePersonal WorkspaceKind = "personal"
	WorkspaceShared   WorkspaceKind = "shared"
)

type User struct {
	ID          UserID
	Email       string
	DisplayName string
}

type Tenant struct {
	ID     TenantID
	Name   string
	Slug   string
	Status TenantStatus
}

type Membership struct {
	TenantID TenantID
	UserID   UserID
	Role     MembershipRole
}

type Workspace struct {
	ID        WorkspaceID
	TenantID  TenantID
	Name      string
	Slug      string
	Kind      WorkspaceKind
	CreatedBy UserID
}

// NormalizeEmail applies conservative syntax checks and canonical casing.
// Full deliverability and ownership verification belong to the auth workflow.
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 320 || strings.ContainsAny(email, " \t\r\n") || strings.Count(email, "@") != 1 {
		return "", ErrInvalidEmail
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at == len(email)-1 || strings.HasPrefix(email[at+1:], ".") || strings.HasSuffix(email, ".") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func ValidateDisplayName(name string) error {
	if strings.TrimSpace(name) == "" || len(strings.TrimSpace(name)) > 160 {
		return ErrInvalidDisplayName
	}
	return nil
}

func ValidateMembershipRole(role MembershipRole) error {
	switch role {
	case RoleOwner, RoleAdmin, RoleMember, RoleViewer:
		return nil
	default:
		return ErrInvalidRole
	}
}

func ValidateWorkspaceKind(kind WorkspaceKind) error {
	switch kind {
	case WorkspacePersonal, WorkspaceShared:
		return nil
	default:
		return ErrInvalidWorkspace
	}
}
