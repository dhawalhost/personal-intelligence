package identity

import (
	"errors"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	got, err := NormalizeEmail("  User.Name+tag@Example.COM ")
	if err != nil {
		t.Fatalf("NormalizeEmail() error = %v", err)
	}
	if got != "user.name+tag@example.com" {
		t.Fatalf("NormalizeEmail() = %q", got)
	}
}

func TestNormalizeEmailRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "  ", "not-an-email", "@example.com", "user@", "a@@b.com", "a b@example.com"} {
		t.Run(input, func(t *testing.T) {
			if _, err := NormalizeEmail(input); !errors.Is(err, ErrInvalidEmail) {
				t.Fatalf("NormalizeEmail(%q) error = %v, want ErrInvalidEmail", input, err)
			}
		})
	}
}

func TestValidateMembershipRole(t *testing.T) {
	for _, role := range []MembershipRole{RoleOwner, RoleAdmin, RoleMember, RoleViewer} {
		if err := ValidateMembershipRole(role); err != nil {
			t.Errorf("role %q rejected: %v", role, err)
		}
	}
	if err := ValidateMembershipRole("superuser"); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateWorkspaceKind(t *testing.T) {
	for _, kind := range []WorkspaceKind{WorkspacePersonal, WorkspaceShared} {
		if err := ValidateWorkspaceKind(kind); err != nil {
			t.Errorf("kind %q rejected: %v", kind, err)
		}
	}
	if err := ValidateWorkspaceKind("global"); !errors.Is(err, ErrInvalidWorkspace) {
		t.Fatalf("unexpected error: %v", err)
	}
}
