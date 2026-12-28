package identity

import (
	"context"
	"errors"
	"testing"
)

type fakeRepository struct {
	bootstrap      TenantBootstrap
	membership     Membership
	bootstrapCalls int
	workspaceCalls int
	bootstrapErr   error
	membershipErr  error
	workspaceErr   error
}

func (f *fakeRepository) CreateTenantBootstrap(_ context.Context, _ UserID, _, _ string) (TenantBootstrap, error) {
	f.bootstrapCalls++
	if f.bootstrapErr != nil {
		return TenantBootstrap{}, f.bootstrapErr
	}
	return f.bootstrap, nil
}

func (f *fakeRepository) FindActiveMembership(_ context.Context, _ TenantID, _ UserID) (Membership, error) {
	if f.membershipErr != nil {
		return Membership{}, f.membershipErr
	}
	return f.membership, nil
}

func (f *fakeRepository) CreateSharedWorkspace(_ context.Context, tenantID TenantID, actorID UserID, name, slug string) (Workspace, error) {
	f.workspaceCalls++
	if f.workspaceErr != nil {
		return Workspace{}, f.workspaceErr
	}
	return Workspace{TenantID: tenantID, CreatedBy: actorID, Name: name, Slug: slug, Kind: WorkspaceShared}, nil
}

func TestCreateTenantValidatesAndDelegates(t *testing.T) {
	repo := &fakeRepository{bootstrap: TenantBootstrap{Tenant: Tenant{ID: "tenant-1", Name: "Acme", Slug: "acme"}}}
	service := NewService(repo)
	got, err := service.CreateTenant(context.Background(), "user-1", " Acme ", "acme")
	if err != nil {
		t.Fatalf("CreateTenant() error = %v", err)
	}
	if got.Tenant.ID != "tenant-1" || repo.bootstrapCalls != 1 {
		t.Fatalf("unexpected result/calls: %+v, %d", got, repo.bootstrapCalls)
	}
}

func TestCreateTenantRejectsInvalidInput(t *testing.T) {
	repo := &fakeRepository{}
	service := NewService(repo)
	cases := []struct {
		name                 string
		owner                UserID
		tenantName, slug     string
		want                 error
	}{
		{"missing owner", "", "Acme", "acme", ErrForbidden},
		{"missing name", "user-1", " ", "acme", ErrInvalidTenantName},
		{"invalid slug", "user-1", "Acme", "Acme Inc", ErrInvalidSlug},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := service.CreateTenant(context.Background(), tc.owner, tc.tenantName, tc.slug)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
	if repo.bootstrapCalls != 0 {
		t.Fatalf("invalid requests reached repository %d times", repo.bootstrapCalls)
	}
}

func TestCreateSharedWorkspaceRequiresOwnerOrAdmin(t *testing.T) {
	for _, role := range []MembershipRole{RoleOwner, RoleAdmin} {
		repo := &fakeRepository{membership: Membership{TenantID: "tenant-1", UserID: "user-1", Role: role}}
		service := NewService(repo)
		got, err := service.CreateSharedWorkspace(context.Background(), "tenant-1", "user-1", "Engineering", "engineering")
		if err != nil {
			t.Fatalf("role %q: %v", role, err)
		}
		if got.Kind != WorkspaceShared || repo.workspaceCalls != 1 {
			t.Fatalf("role %q: unexpected result %+v", role, got)
		}
	}
}

func TestCreateSharedWorkspaceRejectsMemberAndViewer(t *testing.T) {
	for _, role := range []MembershipRole{RoleMember, RoleViewer} {
		repo := &fakeRepository{membership: Membership{TenantID: "tenant-1", UserID: "user-1", Role: role}}
		service := NewService(repo)
		_, err := service.CreateSharedWorkspace(context.Background(), "tenant-1", "user-1", "Engineering", "engineering")
		if !errors.Is(err, ErrForbidden) {
			t.Fatalf("role %q: error = %v, want ErrForbidden", role, err)
		}
		if repo.workspaceCalls != 0 {
			t.Fatalf("role %q reached workspace repository", role)
		}
	}
}

func TestCreateSharedWorkspacePropagatesMembershipError(t *testing.T) {
	repo := &fakeRepository{membershipErr: ErrNotFound}
	service := NewService(repo)
	_, err := service.CreateSharedWorkspace(context.Background(), "tenant-1", "user-1", "Engineering", "engineering")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error = %v, want %v", err, ErrNotFound)
	}
}

func TestValidSlug(t *testing.T) {
	for _, slug := range []string{"a", "team-1", "personal-workspace", "123"} {
		if !validSlug(slug) {
			t.Errorf("validSlug(%q) = false", slug)
		}
	}
	for _, slug := range []string{"", "-team", "team-", "team--one", "Team", "team_one", "team one"} {
		if validSlug(slug) {
			t.Errorf("validSlug(%q) = true", slug)
		}
	}
}
