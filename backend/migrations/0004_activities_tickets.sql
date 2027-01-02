CREATE TABLE activities (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN ('task','call','meeting','note','email')),
    subject TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    related_type TEXT NOT NULL DEFAULT 'none'
        CHECK (related_type IN ('contact','company','lead','deal','ticket','none')),
    related_id TEXT NOT NULL DEFAULT '',
    owner_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    due_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','done')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_activities_tenant_related ON activities (tenant_id, related_type, related_id, created_at DESC);
CREATE INDEX idx_activities_tenant_owner_due ON activities (tenant_id, owner_id, status, due_at);

CREATE TABLE tickets (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    contact_id TEXT REFERENCES contacts(id) ON DELETE SET NULL,
    company_id TEXT REFERENCES companies(id) ON DELETE SET NULL,
    subject TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    priority TEXT NOT NULL DEFAULT 'medium' CHECK (priority IN ('low','medium','high','urgent')),
    status TEXT NOT NULL DEFAULT 'new'
        CHECK (status IN ('new','open','pending','resolved','closed')),
    assignee_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    sla_due_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_tickets_tenant_status ON tickets (tenant_id, status, sla_due_at);
CREATE INDEX idx_tickets_tenant_assignee ON tickets (tenant_id, assignee_id, status);
