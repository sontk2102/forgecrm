CREATE TABLE leads (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    company_name TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'website',
    status TEXT NOT NULL DEFAULT 'new'
        CHECK (status IN ('new','working','qualified','unqualified','converted')),
    score INT NOT NULL DEFAULT 0,
    territory TEXT NOT NULL DEFAULT '',
    assigned_to TEXT REFERENCES users(id) ON DELETE SET NULL,
    converted_contact_id TEXT REFERENCES contacts(id) ON DELETE SET NULL,
    converted_deal_id TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_leads_tenant_status ON leads (tenant_id, status, created_at DESC);
CREATE INDEX idx_leads_tenant_assignee ON leads (tenant_id, assigned_to, status);

CREATE TABLE deals (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    company_id TEXT REFERENCES companies(id) ON DELETE SET NULL,
    contact_id TEXT REFERENCES contacts(id) ON DELETE SET NULL,
    owner_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    title TEXT NOT NULL,
    stage TEXT NOT NULL DEFAULT 'new'
        CHECK (stage IN ('new','qualified','proposal','negotiation','won','lost')),
    value BIGINT NOT NULL DEFAULT 0,
    probability INT NOT NULL DEFAULT 10 CHECK (probability BETWEEN 0 AND 100),
    expected_close_date DATE,
    lost_reason TEXT NOT NULL DEFAULT '',
    closed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_deals_tenant_stage ON deals (tenant_id, stage, updated_at DESC);
CREATE INDEX idx_deals_tenant_owner ON deals (tenant_id, owner_id, stage);

ALTER TABLE leads ADD CONSTRAINT fk_leads_converted_deal
    FOREIGN KEY (converted_deal_id) REFERENCES deals(id) ON DELETE SET NULL;
