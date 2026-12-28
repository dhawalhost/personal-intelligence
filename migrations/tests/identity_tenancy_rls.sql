-- Run after migrations as the database owner/superuser.
\set ON_ERROR_STOP on

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'marlow_runtime') THEN
        CREATE ROLE marlow_runtime LOGIN PASSWORD 'ci-only-password';
    END IF;
END $$;

GRANT USAGE ON SCHEMA public TO marlow_runtime;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO marlow_runtime;

INSERT INTO tenants (id, name, slug) VALUES
('10000000-0000-4000-8000-000000000001', 'Tenant One', 'tenant-one'),
('20000000-0000-4000-8000-000000000002', 'Tenant Two', 'tenant-two');

INSERT INTO users (id, email, display_name) VALUES
('10000000-0000-4000-8000-000000000011', 'one@example.test', 'User One'),
('20000000-0000-4000-8000-000000000022', 'two@example.test', 'User Two');

INSERT INTO tenant_members (tenant_id, user_id, role, status) VALUES
('10000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000011', 'owner', 'active'),
('20000000-0000-4000-8000-000000000002', '20000000-0000-4000-8000-000000000022', 'owner', 'active');

INSERT INTO workspaces (id, tenant_id, name, slug, kind, created_by) VALUES
('10000000-0000-4000-8000-000000000101', '10000000-0000-4000-8000-000000000001', 'One Personal', 'one-personal', 'personal', '10000000-0000-4000-8000-000000000011'),
('20000000-0000-4000-8000-000000000202', '20000000-0000-4000-8000-000000000002', 'Two Personal', 'two-personal', 'personal', '20000000-0000-4000-8000-000000000022');

BEGIN;
SET LOCAL ROLE marlow_runtime;
SELECT set_config('marlow.tenant_id', '10000000-0000-4000-8000-000000000001', true);
SELECT set_config('marlow.user_id', '10000000-0000-4000-8000-000000000011', true);

DO $$
DECLARE
    tenant_count INTEGER;
    workspace_count INTEGER;
    member_count INTEGER;
BEGIN
    SELECT count(*) INTO tenant_count FROM tenants;
    IF tenant_count <> 1 THEN
        RAISE EXCEPTION 'tenant isolation failed: expected 1 visible tenant, got %', tenant_count;
    END IF;

    SELECT count(*) INTO workspace_count FROM workspaces;
    IF workspace_count <> 1 THEN
        RAISE EXCEPTION 'workspace isolation failed: expected 1 visible workspace, got %', workspace_count;
    END IF;

    SELECT count(*) INTO member_count FROM tenant_members;
    IF member_count <> 1 THEN
        RAISE EXCEPTION 'membership isolation failed: expected 1 visible membership, got %', member_count;
    END IF;

    BEGIN
        INSERT INTO workspaces (tenant_id, name, slug, kind, created_by)
        VALUES (
            '20000000-0000-4000-8000-000000000002',
            'Cross tenant attempt',
            'cross-tenant-attempt',
            'personal',
            '20000000-0000-4000-8000-000000000022'
        );
        RAISE EXCEPTION 'cross-tenant write unexpectedly succeeded';
    EXCEPTION
        WHEN insufficient_privilege THEN
            NULL; -- Expected RLS WITH CHECK rejection.
    END;
END $$;
ROLLBACK;

