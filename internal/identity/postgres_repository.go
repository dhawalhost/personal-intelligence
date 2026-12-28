package identity

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"strings"
)

// PostgresRepository implements identity persistence using database/sql.
// The supplied DB must use a non-owner runtime role without BYPASSRLS.
type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateTenantBootstrap(ctx context.Context, ownerID UserID, name, slug string) (TenantBootstrap, error) {
	if r == nil || r.db == nil {
		return TenantBootstrap{}, fmt.Errorf("identity database is not configured")
	}

	tenantID, err := newUUID()
	if err != nil {
		return TenantBootstrap{}, fmt.Errorf("generate tenant id: %w", err)
	}
	workspaceID, err := newUUID()
	if err != nil {
		return TenantBootstrap{}, fmt.Errorf("generate workspace id: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return TenantBootstrap{}, fmt.Errorf("begin tenant bootstrap: %w", err)
	}
	defer tx.Rollback()

	if err := setRLSContext(ctx, tx, TenantID(tenantID), ownerID); err != nil {
		return TenantBootstrap{}, err
	}

	tenant := Tenant{ID: TenantID(tenantID), Name: name, Slug: slug, Status: TenantActive}
	membership := Membership{TenantID: tenant.ID, UserID: ownerID, Role: RoleOwner}
	workspace := Workspace{
		ID: WorkspaceID(workspaceID), TenantID: tenant.ID,
		Name: name + " Personal", Slug: "personal",
		Kind: WorkspacePersonal, CreatedBy: ownerID,
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tenants (id, name, slug, status) VALUES ($1, $2, $3, $4)`,
		tenant.ID, tenant.Name, tenant.Slug, tenant.Status); err != nil {
		return TenantBootstrap{}, fmt.Errorf("insert tenant: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO tenant_members (tenant_id, user_id, role, status, joined_at) VALUES ($1, $2, $3, 'active', now())`,
		membership.TenantID, membership.UserID, membership.Role); err != nil {
		return TenantBootstrap{}, fmt.Errorf("insert tenant owner membership: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO workspaces (id, tenant_id, name, slug, kind, created_by) VALUES ($1, $2, $3, $4, $5, $6)`,
		workspace.ID, workspace.TenantID, workspace.Name, workspace.Slug, workspace.Kind, workspace.CreatedBy); err != nil {
		return TenantBootstrap{}, fmt.Errorf("insert personal workspace: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO workspace_members (tenant_id, workspace_id, user_id, role, status) VALUES ($1, $2, $3, $4, 'active')`,
		workspace.TenantID, workspace.ID, ownerID, WorkspaceOwner); err != nil {
		return TenantBootstrap{}, fmt.Errorf("insert personal workspace owner: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return TenantBootstrap{}, fmt.Errorf("commit tenant bootstrap: %w", err)
	}

	return TenantBootstrap{Tenant: tenant, Membership: membership, Workspace: workspace}, nil
}

func (r *PostgresRepository) FindActiveMembership(ctx context.Context, tenantID TenantID, userID UserID) (Membership, error) {
	if r == nil || r.db == nil {
		return Membership{}, fmt.Errorf("identity database is not configured")
	}
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return Membership{}, fmt.Errorf("begin membership lookup: %w", err)
	}
	defer tx.Rollback()

	if err := setRLSContext(ctx, tx, tenantID, userID); err != nil {
		return Membership{}, err
	}
	var membership Membership
	err = tx.QueryRowContext(ctx,
		`SELECT tenant_id, user_id, role FROM tenant_members WHERE tenant_id = $1 AND user_id = $2 AND status = 'active'`,
		tenantID, userID).Scan(&membership.TenantID, &membership.UserID, &membership.Role)
	if err != nil {
		if err == sql.ErrNoRows {
			return Membership{}, ErrNotFound
		}
		return Membership{}, fmt.Errorf("query active membership: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Membership{}, fmt.Errorf("commit membership lookup: %w", err)
	}
	return membership, nil
}

func (r *PostgresRepository) CreateSharedWorkspace(ctx context.Context, tenantID TenantID, actorID UserID, name, slug string) (Workspace, error) {
	if r == nil || r.db == nil {
		return Workspace{}, fmt.Errorf("identity database is not configured")
	}
	workspaceID, err := newUUID()
	if err != nil {
		return Workspace{}, fmt.Errorf("generate workspace id: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Workspace{}, fmt.Errorf("begin shared workspace creation: %w", err)
	}
	defer tx.Rollback()

	if err := setRLSContext(ctx, tx, tenantID, actorID); err != nil {
		return Workspace{}, err
	}

	var role MembershipRole
	err = tx.QueryRowContext(ctx,
		`SELECT role FROM tenant_members WHERE tenant_id = $1 AND user_id = $2 AND status = 'active' FOR SHARE`,
		tenantID, actorID).Scan(&role)
	if err != nil {
		if err == sql.ErrNoRows {
			return Workspace{}, ErrNotFound
		}
		return Workspace{}, fmt.Errorf("recheck workspace authorization: %w", err)
	}
	if role != RoleOwner && role != RoleAdmin {
		return Workspace{}, ErrForbidden
	}

	workspace := Workspace{
		ID: WorkspaceID(workspaceID), TenantID: tenantID, Name: name,
		Slug: slug, Kind: WorkspaceShared, CreatedBy: actorID,
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO workspaces (id, tenant_id, name, slug, kind, created_by) VALUES ($1, $2, $3, $4, $5, $6)`,
		workspace.ID, workspace.TenantID, workspace.Name, workspace.Slug, workspace.Kind, workspace.CreatedBy); err != nil {
		return Workspace{}, fmt.Errorf("insert shared workspace: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO workspace_members (tenant_id, workspace_id, user_id, role, status) VALUES ($1, $2, $3, $4, 'active')`,
		workspace.TenantID, workspace.ID, actorID, WorkspaceOwner); err != nil {
		return Workspace{}, fmt.Errorf("insert shared workspace owner: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Workspace{}, fmt.Errorf("commit shared workspace creation: %w", err)
	}
	return workspace, nil
}

type rlsExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func setRLSContext(ctx context.Context, tx rlsExecer, tenantID TenantID, userID UserID) error {
	if _, err := tx.ExecContext(ctx, `SELECT set_config('marlow.tenant_id', $1, true)`, string(tenantID)); err != nil {
		return fmt.Errorf("set transaction tenant context: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT set_config('marlow.user_id', $1, true)`, string(userID)); err != nil {
		return fmt.Errorf("set transaction user context: %w", err)
	}
	return nil
}

func newUUID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	hex := fmt.Sprintf("%x", id)
	return strings.Join([]string{hex[0:8], hex[8:12], hex[12:16], hex[16:20], hex[20:32]}, "-"), nil
}
