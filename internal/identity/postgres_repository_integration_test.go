package identity

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
)

func TestPostgresRepositoryIntegration(t *testing.T) {
	adminDSN := os.Getenv("MARLOW_TEST_ADMIN_DATABASE_URL")
	runtimeDSN := os.Getenv("MARLOW_TEST_DATABASE_URL")
	if adminDSN == "" || runtimeDSN == "" {
		t.Skip("set MARLOW_TEST_ADMIN_DATABASE_URL and MARLOW_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adminDB := openIntegrationDB(t, ctx, adminDSN)
	runtimeDB := openIntegrationDB(t, ctx, runtimeDSN)
	repository := NewPostgresRepository(runtimeDB)
	service := NewService(repository)

	t.Run("runtime role is non-owner and cannot bypass RLS", func(t *testing.T) {
		var role string
		var isSuperuser, bypassRLS bool
		err := runtimeDB.QueryRowContext(ctx, "SELECT current_user, r.rolsuper, r.rolbypassrls FROM pg_roles r WHERE r.rolname = current_user").Scan(&role, &isSuperuser, &bypassRLS)
		if err != nil {
			t.Fatalf("inspect runtime role: %v", err)
		}
		if role != "marlow_runtime" || isSuperuser || bypassRLS {
			t.Fatalf("unsafe runtime role: name=%q superuser=%t bypassrls=%t", role, isSuperuser, bypassRLS)
		}

		var ownedProtectedTables int
		err = runtimeDB.QueryRowContext(ctx, `
			SELECT count(*)
			FROM pg_class c
			JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = current_schema()
			  AND c.relkind IN ('r', 'p')
			  AND c.relname = ANY($1)
			  AND pg_get_userbyid(c.relowner) = current_user
		`, pq.Array([]string{
			"tenants", "tenant_members", "workspaces", "workspace_members",
			"sessions", "service_principals",
		})).Scan(&ownedProtectedTables)
		if err != nil {
			t.Fatalf("inspect protected table ownership: %v", err)
		}
		if ownedProtectedTables != 0 {
			t.Fatalf("runtime role owns %d protected tables; want 0", ownedProtectedTables)
		}
	})

	t.Run("tenant bootstrap creates owner and personal workspace atomically", func(t *testing.T) {
		userID := seedIntegrationUser(t, ctx, adminDB)
		bootstrap := createIntegrationTenant(t, ctx, service, adminDB, userID)

		if bootstrap.Tenant.ID == "" || bootstrap.Membership.Role != RoleOwner {
			t.Fatalf("unexpected tenant bootstrap: %+v", bootstrap)
		}
		if bootstrap.Workspace.Kind != WorkspacePersonal || bootstrap.Workspace.Slug != "personal" {
			t.Fatalf("unexpected initial workspace: %+v", bootstrap.Workspace)
		}

		membership, err := repository.FindActiveMembership(ctx, bootstrap.Tenant.ID, userID)
		if err != nil {
			t.Fatalf("find owner membership: %v", err)
		}
		if membership.Role != RoleOwner {
			t.Fatalf("membership role = %q, want %q", membership.Role, RoleOwner)
		}

		var workspaceCount int
		var workspaceOwnerCount int
		if err := queryWithRLS(ctx, runtimeDB, bootstrap.Tenant.ID, userID, func(tx *sql.Tx) error {
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM workspaces WHERE tenant_id = $1 AND kind = 'personal'", bootstrap.Tenant.ID).Scan(&workspaceCount); err != nil {
				return err
			}
			return tx.QueryRowContext(ctx,
				"SELECT count(*) FROM workspace_members WHERE tenant_id = $1 AND workspace_id = $2 AND user_id = $3 AND role = 'owner' AND status = 'active'",
				bootstrap.Tenant.ID, bootstrap.Workspace.ID, userID,
			).Scan(&workspaceOwnerCount)
		}); err != nil {
			t.Fatalf("query initial workspace and owner membership: %v", err)
		}
		if workspaceCount != 1 {
			t.Fatalf("personal workspace count = %d, want 1", workspaceCount)
		}
		if workspaceOwnerCount != 1 {
			t.Fatalf("personal workspace owner membership count = %d, want 1", workspaceOwnerCount)
		}
	})

	t.Run("shared workspace requires owner or admin and rolls back on conflict", func(t *testing.T) {
		ownerID := seedIntegrationUser(t, ctx, adminDB)
		bootstrap := createIntegrationTenant(t, ctx, service, adminDB, ownerID)

		shared, err := service.CreateSharedWorkspace(ctx, bootstrap.Tenant.ID, ownerID, "Engineering", "engineering")
		if err != nil {
			t.Fatalf("owner create shared workspace: %v", err)
		}
		if shared.Kind != WorkspaceShared || shared.CreatedBy != ownerID {
			t.Fatalf("unexpected shared workspace: %+v", shared)
		}

		memberID := seedIntegrationUser(t, ctx, adminDB)
		if _, err := adminDB.ExecContext(ctx, "INSERT INTO tenant_members (tenant_id, user_id, role, status, joined_at) VALUES ($1, $2, 'member', 'active', now())", bootstrap.Tenant.ID, memberID); err != nil {
			t.Fatalf("seed member: %v", err)
		}
		if _, err := service.CreateSharedWorkspace(ctx, bootstrap.Tenant.ID, memberID, "Forbidden", "forbidden"); !errors.Is(err, ErrForbidden) {
			t.Fatalf("member create error = %v, want ErrForbidden", err)
		}

		if _, err := repository.CreateSharedWorkspace(ctx, bootstrap.Tenant.ID, memberID, "Forbidden", "forbidden"); !errors.Is(err, ErrForbidden) {
			t.Fatalf("repository member create error = %v, want ErrForbidden", err)
		}

		// The initial personal workspace already owns this slug. The failed
		// insert must not leave a partially-created workspace membership.
		if _, err := repository.CreateSharedWorkspace(ctx, bootstrap.Tenant.ID, ownerID, "Duplicate", "personal"); err == nil {
			t.Fatal("duplicate workspace slug unexpectedly succeeded")
		}

		var total int
		if err := queryWithRLS(ctx, runtimeDB, bootstrap.Tenant.ID, ownerID, func(tx *sql.Tx) error {
			return tx.QueryRowContext(ctx, "SELECT count(*) FROM workspaces WHERE tenant_id = $1", bootstrap.Tenant.ID).Scan(&total)
		}); err != nil {
			t.Fatalf("count workspaces after failed insert: %v", err)
		}
		if total != 2 {
			t.Fatalf("workspace count after rollback = %d, want 2", total)
		}
	})

	t.Run("tenant reads and writes remain isolated", func(t *testing.T) {
		userOne := seedIntegrationUser(t, ctx, adminDB)
		tenantOne := createIntegrationTenant(t, ctx, service, adminDB, userOne)
		userTwo := seedIntegrationUser(t, ctx, adminDB)
		tenantTwo := createIntegrationTenant(t, ctx, service, adminDB, userTwo)

		var tenantCount, workspaceCount, membershipCount int
		if err := queryWithRLS(ctx, runtimeDB, tenantOne.Tenant.ID, userOne, func(tx *sql.Tx) error {
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM tenants").Scan(&tenantCount); err != nil {
				return err
			}
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM workspaces").Scan(&workspaceCount); err != nil {
				return err
			}
			return tx.QueryRowContext(ctx, "SELECT count(*) FROM tenant_members").Scan(&membershipCount)
		}); err != nil {
			t.Fatalf("query tenant-one view: %v", err)
		}
		if tenantCount != 1 || workspaceCount != 1 || membershipCount != 1 {
			t.Fatalf("tenant-one visibility: tenants=%d workspaces=%d memberships=%d; want 1 each", tenantCount, workspaceCount, membershipCount)
		}

		tx, err := runtimeDB.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("begin cross-tenant write: %v", err)
		}
		defer tx.Rollback()
		if err := setRLSContext(ctx, tx, tenantOne.Tenant.ID, userOne); err != nil {
			t.Fatalf("set tenant-one context: %v", err)
		}
		crossTenantSlug := "cross-" + strings.ReplaceAll(string(tenantTwo.Tenant.ID), "-", "")[:12]
		_, err = tx.ExecContext(ctx,
			"INSERT INTO workspaces (tenant_id, name, slug, kind, created_by) VALUES ($1, 'Cross Tenant', $2, 'shared', $3)",
			tenantTwo.Tenant.ID, crossTenantSlug, userTwo,
		)
		if err == nil {
			t.Fatal("cross-tenant workspace insert unexpectedly succeeded")
		}
		var pgErr *pq.Error
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Fatalf("cross-tenant insert error = %v, want PostgreSQL insufficient_privilege (42501)", err)
		}
	})
}

func openIntegrationDB(t *testing.T, ctx context.Context, dsn string) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open PostgreSQL connection: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	return db
}

func seedIntegrationUser(t *testing.T, ctx context.Context, adminDB *sql.DB) UserID {
	t.Helper()
	id, err := newUUID()
	if err != nil {
		t.Fatalf("generate integration user id: %v", err)
	}
	email := fmt.Sprintf("marlow-it-%s@example.test", strings.ReplaceAll(id, "-", ""))
	if _, err := adminDB.ExecContext(ctx, "INSERT INTO users (id, email, display_name) VALUES ($1, $2, 'MARLOW Integration Test')", id, email); err != nil {
		t.Fatalf("seed integration user: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx := context.Background()
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM workspace_members WHERE user_id = $1", id)
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM tenant_members WHERE user_id = $1", id)
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM sessions WHERE user_id = $1", id)
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM users WHERE id = $1", id)
	})
	return UserID(id)
}

func createIntegrationTenant(t *testing.T, ctx context.Context, service *Service, adminDB *sql.DB, ownerID UserID) TenantBootstrap {
	t.Helper()
	suffix, err := newUUID()
	if err != nil {
		t.Fatalf("generate integration tenant suffix: %v", err)
	}
	slug := "it-" + strings.ReplaceAll(suffix, "-", "")[:16]
	bootstrap, err := service.CreateTenant(ctx, ownerID, "MARLOW Integration Test", slug)
	if err != nil {
		t.Fatalf("create integration tenant: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx := context.Background()
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM workspace_members WHERE tenant_id = $1", bootstrap.Tenant.ID)
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM workspaces WHERE tenant_id = $1", bootstrap.Tenant.ID)
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM tenant_members WHERE tenant_id = $1", bootstrap.Tenant.ID)
		_, _ = adminDB.ExecContext(cleanupCtx, "DELETE FROM tenants WHERE id = $1", bootstrap.Tenant.ID)
	})
	return bootstrap
}

func queryWithRLS(ctx context.Context, db *sql.DB, tenantID TenantID, userID UserID, query func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := setRLSContext(ctx, tx, tenantID, userID); err != nil {
		return err
	}
	if err := query(tx); err != nil {
		return err
	}
	return tx.Commit()
}
