CREATE TABLE automation_rules (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    trigger TEXT NOT NULL CHECK (trigger IN ('lead_created','contact_created','deal_stage_changed','ticket_created')),
    condition_field TEXT NOT NULL DEFAULT '',
    condition_operator TEXT NOT NULL DEFAULT 'eq' CHECK (condition_operator IN ('eq','contains','gte')),
    condition_value TEXT NOT NULL DEFAULT '',
    action_type TEXT NOT NULL CHECK (action_type IN ('create_task','send_email','add_tag','assign_owner')),
    action_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_rules_tenant_trigger ON automation_rules (tenant_id, trigger) WHERE enabled;

CREATE TABLE automation_executions (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    rule_id TEXT NOT NULL REFERENCES automation_rules(id) ON DELETE CASCADE,
    event_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('success','skipped','failed')),
    detail TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Idempotency: the same event can never execute the same rule twice.
    UNIQUE (rule_id, event_id)
);
CREATE INDEX idx_executions_tenant_created ON automation_executions (tenant_id, created_at DESC);

-- Simulated email outbox: no real mail is sent in this MVP.
CREATE TABLE simulated_emails (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    to_address TEXT NOT NULL,
    subject TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'simulated_sent',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE import_jobs (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    filename TEXT NOT NULL DEFAULT 'contacts.csv',
    csv_content TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending','processing','completed','failed')),
    total_rows INT NOT NULL DEFAULT 0,
    success_rows INT NOT NULL DEFAULT 0,
    duplicate_rows INT NOT NULL DEFAULT 0,
    error_rows INT NOT NULL DEFAULT 0,
    attempts INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ
);
CREATE INDEX idx_import_jobs_status ON import_jobs (status, created_at);

CREATE TABLE import_rows (
    id TEXT PRIMARY KEY,
    job_id TEXT NOT NULL REFERENCES import_jobs(id) ON DELETE CASCADE,
    row_number INT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('success','duplicate','error')),
    message TEXT NOT NULL DEFAULT '',
    UNIQUE (job_id, row_number)
);
