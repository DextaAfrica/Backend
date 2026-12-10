-- Full database schema for the Dexta Africa backend, applied as a single
-- atomic migration. Kept as one file deliberately: this project ships schema
-- changes as one reviewed, atomic script rather than a long chain of
-- incremental migrations, so the whole data model can be read top to bottom
-- in one place.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ── Admins & Team Members ──────────────────────────────────────────────────
-- Comprehensive administrator and employee identity store with role-based
-- routing, departmental tagging, and operational telemetry.
CREATE TABLE IF NOT EXISTS admins (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email             TEXT NOT NULL UNIQUE,
    password_hash     TEXT NOT NULL,
    full_name         TEXT NOT NULL DEFAULT '',
    role              TEXT NOT NULL DEFAULT 'ADMIN',
    department        TEXT NOT NULL DEFAULT 'OPERATIONS',
    job_title         TEXT NOT NULL DEFAULT '',
    phone             TEXT NOT NULL DEFAULT '',
    status            TEXT NOT NULL DEFAULT 'ACTIVE',
    assigned_modules  TEXT NOT NULL DEFAULT '["operations","approvals","personal"]',
    primary_workspace TEXT NOT NULL DEFAULT 'operations',
    position_tier     TEXT NOT NULL DEFAULT 'MANAGER',
    role_blueprint    TEXT NOT NULL DEFAULT '',
    permissions_json  JSONB NOT NULL DEFAULT '[]'::jsonb,
    activation_key    TEXT,
    signature_url     TEXT,
    failed_login_attempts INTEGER NOT NULL DEFAULT 0,
    locked_until      TIMESTAMPTZ,
    last_login_at     TIMESTAMPTZ,
    last_login_ip     TEXT NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE admins
    ADD COLUMN IF NOT EXISTS full_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS role TEXT NOT NULL DEFAULT 'ADMIN',
    ADD COLUMN IF NOT EXISTS department TEXT NOT NULL DEFAULT 'OPERATIONS',
    ADD COLUMN IF NOT EXISTS job_title TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS phone TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'ACTIVE',
    ADD COLUMN IF NOT EXISTS assigned_modules TEXT NOT NULL DEFAULT '["operations","approvals","personal"]',
    ADD COLUMN IF NOT EXISTS primary_workspace TEXT NOT NULL DEFAULT 'operations',
    ADD COLUMN IF NOT EXISTS position_tier TEXT NOT NULL DEFAULT 'MANAGER',
    ADD COLUMN IF NOT EXISTS role_blueprint TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS permissions_json JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS activation_key TEXT,
    ADD COLUMN IF NOT EXISTS signature_url TEXT,
    ADD COLUMN IF NOT EXISTS failed_login_attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS last_login_ip TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_admins_role ON admins (role);
CREATE INDEX IF NOT EXISTS idx_admins_department ON admins (department);
CREATE INDEX IF NOT EXISTS idx_admins_primary_workspace ON admins (primary_workspace);
CREATE INDEX IF NOT EXISTS idx_admins_position_tier ON admins (position_tier);
CREATE INDEX IF NOT EXISTS idx_admins_role_blueprint ON admins (role_blueprint);

-- ── Admin Session Vault (Dual Token & Token Reuse Detection) ─────────────
CREATE TABLE IF NOT EXISTS admin_sessions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id     UUID NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    token_hash   TEXT NOT NULL UNIQUE,
    ip_address   TEXT NOT NULL DEFAULT '',
    user_agent   TEXT NOT NULL DEFAULT '',
    revoked      BOOLEAN NOT NULL DEFAULT false,
    expires_at   TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_admin_sessions_token_hash ON admin_sessions (token_hash);
CREATE INDEX IF NOT EXISTS idx_admin_sessions_admin_id ON admin_sessions (admin_id);
CREATE INDEX IF NOT EXISTS idx_admin_sessions_expires_at ON admin_sessions (expires_at);

-- ── Idempotency Keys (Financial-Grade Replay Protection) ─────────────────
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key               TEXT PRIMARY KEY,
    request_path      TEXT NOT NULL,
    request_method    VARCHAR(16) NOT NULL,
    request_body_hash TEXT NOT NULL,
    status_code       INTEGER,
    response_body     BYTEA,
    locked_until      TIMESTAMPTZ NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_idempotency_keys_locked ON idempotency_keys (locked_until);

-- ── Pages ────────────────────────────────────────────────────────────────
-- Flexible, JSONB-bodied content for every singleton editorial page (home,
-- about, lifestyle, careers landing, contact, and the static legal pages).
CREATE TABLE IF NOT EXISTS pages (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key              TEXT NOT NULL UNIQUE,
    title            TEXT NOT NULL DEFAULT '',
    content          JSONB NOT NULL DEFAULT '{}'::jsonb,
    seo_title        TEXT NOT NULL DEFAULT '',
    seo_description  TEXT NOT NULL DEFAULT '',
    published        BOOLEAN NOT NULL DEFAULT true,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_pages_key ON pages (key);

-- ── Portfolio Developments ───────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS portfolio_developments (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug              TEXT NOT NULL UNIQUE,
    name              TEXT NOT NULL,
    summary           TEXT NOT NULL DEFAULT '',
    body              JSONB NOT NULL DEFAULT '{}'::jsonb,
    hero_image_url    TEXT NOT NULL DEFAULT '',
    gallery           JSONB NOT NULL DEFAULT '[]'::jsonb,
    location          TEXT NOT NULL DEFAULT '',
    status            TEXT NOT NULL DEFAULT 'planning',
    featured          BOOLEAN NOT NULL DEFAULT false,
    seo_title         TEXT NOT NULL DEFAULT '',
    seo_description   TEXT NOT NULL DEFAULT '',
    published         BOOLEAN NOT NULL DEFAULT false,
    published_at      TIMESTAMPTZ,
    display_order     INTEGER NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_portfolio_status CHECK (status IN ('planning', 'under_construction', 'completed'))
);

CREATE INDEX IF NOT EXISTS idx_portfolio_slug ON portfolio_developments (slug);
CREATE INDEX IF NOT EXISTS idx_portfolio_published ON portfolio_developments (published, display_order);

-- ── Journal Articles ─────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS journal_articles (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug              TEXT NOT NULL UNIQUE,
    title             TEXT NOT NULL,
    excerpt           TEXT NOT NULL DEFAULT '',
    body              JSONB NOT NULL DEFAULT '{}'::jsonb,
    cover_image_url   TEXT NOT NULL DEFAULT '',
    author            TEXT NOT NULL DEFAULT '',
    category          TEXT NOT NULL DEFAULT '',
    seo_title         TEXT NOT NULL DEFAULT '',
    seo_description   TEXT NOT NULL DEFAULT '',
    published         BOOLEAN NOT NULL DEFAULT false,
    published_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_journal_slug ON journal_articles (slug);
CREATE INDEX IF NOT EXISTS idx_journal_published ON journal_articles (published, published_at DESC);

-- ── Career Listings ──────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS career_listings (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                  TEXT NOT NULL UNIQUE,
    title                 TEXT NOT NULL,
    department            TEXT NOT NULL DEFAULT '',
    location              TEXT NOT NULL DEFAULT '',
    employment_type       TEXT NOT NULL DEFAULT 'full_time',
    description           JSONB NOT NULL DEFAULT '{}'::jsonb,
    status                TEXT NOT NULL DEFAULT 'open',
    applicant_click_count INTEGER NOT NULL DEFAULT 0,
    published             BOOLEAN NOT NULL DEFAULT false,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_career_listings_slug ON career_listings (slug);
CREATE INDEX IF NOT EXISTS idx_career_listings_published ON career_listings (published);
CREATE INDEX IF NOT EXISTS idx_career_listings_status ON career_listings (status);

-- ── Career Inquiries & Applications ──────────────────────────────────────
CREATE TABLE IF NOT EXISTS career_inquiries (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    career_listing_id  UUID NOT NULL REFERENCES career_listings(id) ON DELETE CASCADE,
    applicant_name     TEXT NOT NULL,
    applicant_email    TEXT NOT NULL,
    applicant_phone    TEXT NOT NULL DEFAULT '',
    resume_url         TEXT NOT NULL DEFAULT '',
    cover_letter       TEXT NOT NULL DEFAULT '',
    source             TEXT NOT NULL DEFAULT 'website',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_career_inquiries_listing_id ON career_inquiries (career_listing_id);
CREATE INDEX IF NOT EXISTS idx_career_inquiries_created_at ON career_inquiries (created_at DESC);

-- ── Enquiries & Pipeline Inquiries ───────────────────────────────────────
CREATE TABLE IF NOT EXISTS enquiries (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         TEXT NOT NULL,
    email        TEXT NOT NULL,
    phone        TEXT NOT NULL DEFAULT '',
    subject      TEXT NOT NULL DEFAULT '',
    message      TEXT NOT NULL,
    source_page  TEXT NOT NULL DEFAULT '',
    status       TEXT NOT NULL DEFAULT 'new',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_enquiry_status CHECK (status IN ('new', 'read', 'in_progress', 'resolved', 'archived'))
);

CREATE INDEX IF NOT EXISTS idx_enquiries_created_at ON enquiries (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_enquiries_status ON enquiries (status);

-- ── Newsletter & Audience Subscribers ────────────────────────────────────
CREATE TABLE IF NOT EXISTS newsletter_subscribers (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email            TEXT NOT NULL UNIQUE,
    first_name       TEXT NOT NULL DEFAULT '',
    last_name        TEXT NOT NULL DEFAULT '',
    phone            TEXT NOT NULL DEFAULT '',
    company          TEXT NOT NULL DEFAULT '',
    database_id      TEXT NOT NULL DEFAULT '',
    category         TEXT NOT NULL DEFAULT 'NEWSLETTER',
    notes            TEXT NOT NULL DEFAULT '',
    status           TEXT NOT NULL DEFAULT 'subscribed',
    subscribed_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    unsubscribed_at  TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_newsletter_status CHECK (status IN ('subscribed', 'unsubscribed'))
);

ALTER TABLE newsletter_subscribers
    ADD COLUMN IF NOT EXISTS first_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS last_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS phone TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS company TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS database_id TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS category TEXT NOT NULL DEFAULT 'NEWSLETTER',
    ADD COLUMN IF NOT EXISTS notes TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_newsletter_email ON newsletter_subscribers (email);
CREATE INDEX IF NOT EXISTS idx_newsletter_category ON newsletter_subscribers (category);
CREATE INDEX IF NOT EXISTS idx_newsletter_database_id ON newsletter_subscribers (database_id);

-- ── Custom Forms and Registration Portals ─────────────────────────────────
CREATE TABLE IF NOT EXISTS custom_forms (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug             TEXT NOT NULL UNIQUE,
    title            TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    form_type        TEXT NOT NULL DEFAULT 'event',
    status           TEXT NOT NULL DEFAULT 'active',
    cover_image_url  TEXT NOT NULL DEFAULT '',
    event_date       TIMESTAMPTZ,
    event_location   TEXT NOT NULL DEFAULT '',
    active_from      TIMESTAMPTZ,
    active_until     TIMESTAMPTZ,
    fields           JSONB NOT NULL DEFAULT '[]'::jsonb,
    metadata         JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_custom_forms_slug ON custom_forms (slug);
CREATE INDEX IF NOT EXISTS idx_custom_forms_type ON custom_forms (form_type);

CREATE TABLE IF NOT EXISTS form_submissions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    form_id          UUID NOT NULL REFERENCES custom_forms(id) ON DELETE CASCADE,
    full_name        TEXT NOT NULL,
    email            TEXT NOT NULL,
    phone            TEXT NOT NULL DEFAULT '',
    company          TEXT NOT NULL DEFAULT '',
    job_title        TEXT NOT NULL DEFAULT '',
    category         TEXT NOT NULL DEFAULT 'Attendee',
    attendance_mode  TEXT NOT NULL DEFAULT 'in-person',
    answers          JSONB NOT NULL DEFAULT '{}'::jsonb,
    notes            TEXT NOT NULL DEFAULT '',
    status           TEXT NOT NULL DEFAULT 'registered',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_form_submissions_form_id ON form_submissions (form_id);
CREATE INDEX IF NOT EXISTS idx_form_submissions_email ON form_submissions (email);
CREATE INDEX IF NOT EXISTS idx_form_submissions_category ON form_submissions (category);
CREATE INDEX IF NOT EXISTS idx_form_submissions_created_at ON form_submissions (created_at);

-- ── Transactional Outbox (Zero Data Loss) ──────────────────────────────────
CREATE TABLE IF NOT EXISTS outbox_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type     TEXT NOT NULL,
    aggregate_type TEXT NOT NULL,
    aggregate_id   TEXT NOT NULL,
    payload        JSONB NOT NULL DEFAULT '{}'::jsonb,
    status         TEXT NOT NULL DEFAULT 'PENDING',
    retry_count    INTEGER NOT NULL DEFAULT 0,
    max_retries    INTEGER NOT NULL DEFAULT 5,
    error_message  TEXT,
    processed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_outbox_status CHECK (status IN ('PENDING', 'PROCESSING', 'PROCESSED', 'FAILED'))
);

CREATE INDEX IF NOT EXISTS idx_outbox_status ON outbox_events (status, created_at);

-- ── Immutable Enterprise Audit Logs (Cryptographic HMAC Chained) ─────────
CREATE TABLE IF NOT EXISTS audit_logs (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id       TEXT,
    actor_email    TEXT,
    action         TEXT NOT NULL,
    entity         TEXT NOT NULL,
    entity_id      TEXT,
    ip_address     TEXT,
    user_agent     TEXT,
    metadata       JSONB NOT NULL DEFAULT '{}'::jsonb,
    prev_hash      TEXT NOT NULL DEFAULT '',
    record_hash    TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE audit_logs
    ADD COLUMN IF NOT EXISTS prev_hash TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS record_hash TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs (action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_id ON audit_logs (actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_record_hash ON audit_logs (record_hash);

-- ── Production Release Requests (2-Stage Approval Architecture) ───────────
CREATE TABLE IF NOT EXISTS production_release_requests (
    id                TEXT PRIMARY KEY,
    ticket_number     VARCHAR(64) NOT NULL UNIQUE,
    title             VARCHAR(255) NOT NULL,
    target_system     VARCHAR(128) NOT NULL,
    stage             INT NOT NULL DEFAULT 1,
    status            VARCHAR(64) NOT NULL DEFAULT 'PENDING_SUPER_ADMIN',
    admin_id          TEXT NOT NULL,
    admin_name        VARCHAR(255) NOT NULL,
    admin_email       VARCHAR(255) NOT NULL,
    risk_level        VARCHAR(32) NOT NULL DEFAULT 'MEDIUM',
    justification     TEXT NOT NULL,
    rollback_plan     TEXT NOT NULL,
    diff_summary      TEXT,
    super_admin_id    TEXT,
    super_admin_name  VARCHAR(255),
    super_admin_email VARCHAR(255),
    super_admin_notes TEXT,
    approved_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_prod_release_status ON production_release_requests (status);
CREATE INDEX IF NOT EXISTS idx_prod_release_created_at ON production_release_requests (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_prod_release_admin_id ON production_release_requests (admin_id);

-- ── Dashboard Access Requests ─────────────────────────────────────────────
-- IT governance and role-based access requests with verified digital signatures.
CREATE TABLE IF NOT EXISTS dashboard_access_requests (
    id                TEXT PRIMARY KEY,
    ticket_number     VARCHAR(64) NOT NULL UNIQUE,
    user_id           TEXT NOT NULL,
    requester_name    VARCHAR(255) NOT NULL,
    requester_email   VARCHAR(255) NOT NULL,
    department        VARCHAR(128) NOT NULL,
    job_title         VARCHAR(128) NOT NULL,
    requested_modules TEXT NOT NULL,
    justification     TEXT NOT NULL,
    signature_data    TEXT NOT NULL,
    signature_type    VARCHAR(32) NOT NULL DEFAULT 'DRAWN',
    signed_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    status            VARCHAR(64) NOT NULL DEFAULT 'PENDING_IT_APPROVAL',
    reviewed_by_id    TEXT,
    approved_at       TIMESTAMPTZ,
    approved_modules  TEXT,
    it_notes          TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_dash_req_status ON dashboard_access_requests (status);
CREATE INDEX IF NOT EXISTS idx_dash_req_user_id ON dashboard_access_requests (user_id);
CREATE INDEX IF NOT EXISTS idx_dash_req_created_at ON dashboard_access_requests (created_at DESC);

-- ── Visitor Management System ──────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS visitors (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pass_code         TEXT NOT NULL UNIQUE,
    full_name         TEXT NOT NULL,
    phone             TEXT NOT NULL,
    email             TEXT NOT NULL,
    company           TEXT NOT NULL DEFAULT '',
    position          TEXT NOT NULL DEFAULT '',
    purpose           TEXT NOT NULL,
    purpose_other     TEXT NOT NULL DEFAULT '',
    host_name         TEXT NOT NULL,
    department        TEXT NOT NULL,
    has_appointment   BOOLEAN NOT NULL DEFAULT false,
    invited_by        TEXT NOT NULL DEFAULT '',
    visit_description TEXT NOT NULL DEFAULT '',
    visit_date        DATE NOT NULL DEFAULT CURRENT_DATE,
    check_in_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    check_out_at      TIMESTAMPTZ,
    status            TEXT NOT NULL DEFAULT 'checked_in',
    agreed_guidelines BOOLEAN NOT NULL DEFAULT false,
    consented_data    BOOLEAN NOT NULL DEFAULT false,
    declared_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    ip_address        TEXT NOT NULL DEFAULT '',
    user_agent        TEXT NOT NULL DEFAULT '',
    checked_out_by    TEXT NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_visitors_status CHECK (status IN ('checked_in', 'checked_out'))
);

CREATE INDEX IF NOT EXISTS idx_visitors_pass_code ON visitors (pass_code);
CREATE INDEX IF NOT EXISTS idx_visitors_status ON visitors (status);
CREATE INDEX IF NOT EXISTS idx_visitors_visit_date ON visitors (visit_date);
CREATE INDEX IF NOT EXISTS idx_visitors_department ON visitors (department);
CREATE INDEX IF NOT EXISTS idx_visitors_email ON visitors (email);
CREATE INDEX IF NOT EXISTS idx_visitors_phone ON visitors (phone);
CREATE INDEX IF NOT EXISTS idx_visitors_check_in_at ON visitors (check_in_at DESC);

-- ── Automated Visitor Report Scheduling & Delivery Ledger ─────────────────
CREATE TABLE IF NOT EXISTS visitor_report_schedules (
    id                VARCHAR(64) PRIMARY KEY,
    title             VARCHAR(255) NOT NULL DEFAULT 'Visitor Check-in Digest',
    cadence           VARCHAR(32) NOT NULL DEFAULT 'WEEKLY', -- 'WEEKLY', 'MONTHLY'
    recipient_emails  TEXT[] NOT NULL,
    department        VARCHAR(128) NOT NULL DEFAULT 'ALL',
    include_all_depts BOOLEAN NOT NULL DEFAULT TRUE,
    is_active         BOOLEAN NOT NULL DEFAULT TRUE,
    last_run_at       TIMESTAMPTZ,
    next_run_at       TIMESTAMPTZ NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_visitor_report_schedules_next_run ON visitor_report_schedules (is_active, next_run_at);

CREATE TABLE IF NOT EXISTS visitor_report_deliveries (
    id               VARCHAR(64) PRIMARY KEY,
    schedule_id      VARCHAR(64) NOT NULL,
    title            VARCHAR(255) NOT NULL,
    cadence          VARCHAR(32) NOT NULL,
    recipient_emails TEXT[] NOT NULL,
    period_start     TIMESTAMPTZ NOT NULL,
    period_end       TIMESTAMPTZ NOT NULL,
    total_visitors   INT NOT NULL DEFAULT 0,
    status           VARCHAR(32) NOT NULL, -- 'SENT', 'FAILED'
    error_message    TEXT,
    sent_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_visitor_report_deliveries_sent_at ON visitor_report_deliveries (sent_at DESC);

-- ── Enterprise HR Operational Workflow System ─────────────────────────────
CREATE TABLE IF NOT EXISTS hr_employees (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_number      TEXT NOT NULL UNIQUE,
    full_name            TEXT NOT NULL,
    work_email           TEXT NOT NULL UNIQUE,
    personal_email       TEXT NOT NULL DEFAULT '',
    phone                TEXT NOT NULL DEFAULT '',
    department           TEXT NOT NULL,
    job_title            TEXT NOT NULL,
    employment_type      TEXT NOT NULL DEFAULT 'FULL_TIME',
    status               TEXT NOT NULL DEFAULT 'ACTIVE',
    start_date           TIMESTAMPTZ NOT NULL DEFAULT now(),
    probation_end_date   TIMESTAMPTZ,
    confirmation_status  TEXT NOT NULL DEFAULT 'PENDING',
    manager_name         TEXT NOT NULL DEFAULT '',
    location             TEXT NOT NULL DEFAULT 'Lagos, Nigeria',
    base_salary          DOUBLE PRECISION NOT NULL DEFAULT 0,
    allowances           DOUBLE PRECISION NOT NULL DEFAULT 0,
    annual_leave_balance INT NOT NULL DEFAULT 20,
    used_leave_days      INT NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_hr_employees_department ON hr_employees (department);
CREATE INDEX IF NOT EXISTS idx_hr_employees_status ON hr_employees (status);

CREATE TABLE IF NOT EXISTS hr_manpower_requisitions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reference        TEXT NOT NULL UNIQUE,
    department       TEXT NOT NULL,
    job_title        TEXT NOT NULL,
    headcount        INT NOT NULL DEFAULT 1,
    employment_type  TEXT NOT NULL DEFAULT 'FULL_TIME',
    justification    TEXT NOT NULL,
    requested_by     TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'PENDING_HR_REVIEW',
    hr_notes         TEXT NOT NULL DEFAULT '',
    management_notes TEXT NOT NULL DEFAULT '',
    approved_by      TEXT NOT NULL DEFAULT '',
    approved_at      TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_hr_manpower_requisitions_status ON hr_manpower_requisitions (status);

CREATE TABLE IF NOT EXISTS hr_job_candidates (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    requisition_id   UUID REFERENCES hr_manpower_requisitions(id) ON DELETE SET NULL,
    full_name        TEXT NOT NULL,
    email            TEXT NOT NULL,
    phone            TEXT NOT NULL DEFAULT '',
    department       TEXT NOT NULL,
    role_applied     TEXT NOT NULL,
    stage            TEXT NOT NULL DEFAULT 'APPLIED',
    offer_salary     DOUBLE PRECISION,
    offer_status     TEXT NOT NULL DEFAULT 'NONE',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_hr_job_candidates_stage ON hr_job_candidates (stage);

CREATE TABLE IF NOT EXISTS hr_employment_history (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id    UUID NOT NULL REFERENCES hr_employees(id) ON DELETE CASCADE,
    change_type    TEXT NOT NULL,
    previous_value TEXT NOT NULL DEFAULT '',
    new_value      TEXT NOT NULL DEFAULT '',
    approved_by    TEXT NOT NULL DEFAULT '',
    notes          TEXT NOT NULL DEFAULT '',
    effective_date TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr_attendance_records (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id       UUID NOT NULL REFERENCES hr_employees(id) ON DELETE CASCADE,
    date              TEXT NOT NULL,
    clock_in_at       TIMESTAMPTZ,
    clock_out_at      TIMESTAMPTZ,
    status            TEXT NOT NULL DEFAULT 'PRESENT',
    explanation       TEXT NOT NULL DEFAULT '',
    manager_confirmed BOOLEAN NOT NULL DEFAULT false,
    confirmed_by      TEXT NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (employee_id, date)
);

CREATE TABLE IF NOT EXISTS hr_leave_requests (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_email TEXT NOT NULL,
    employee_name  TEXT NOT NULL,
    department     TEXT NOT NULL,
    leave_type     TEXT NOT NULL,
    start_date     TIMESTAMPTZ NOT NULL,
    end_date       TIMESTAMPTZ NOT NULL,
    days_count     INT NOT NULL,
    reason         TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'PENDING_MANAGER',
    manager_status TEXT NOT NULL DEFAULT 'PENDING',
    reviewer_notes TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_hr_leave_requests_status ON hr_leave_requests (status);

CREATE TABLE IF NOT EXISTS hr_payroll_runs (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    period           TEXT NOT NULL UNIQUE,
    title            TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'DRAFT',
    total_gross      DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_deductions DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_net        DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_pension    DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_paye       DOUBLE PRECISION NOT NULL DEFAULT 0,
    total_nsitf      DOUBLE PRECISION NOT NULL DEFAULT 0,
    prepared_by      TEXT NOT NULL,
    approved_by      TEXT NOT NULL DEFAULT '',
    paid_by          TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr_payroll_items (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payroll_run_id   UUID NOT NULL REFERENCES hr_payroll_runs(id) ON DELETE CASCADE,
    employee_id      UUID NOT NULL REFERENCES hr_employees(id) ON DELETE CASCADE,
    employee_name    TEXT NOT NULL,
    department       TEXT NOT NULL,
    gross_pay        DOUBLE PRECISION NOT NULL,
    employee_pension DOUBLE PRECISION NOT NULL DEFAULT 0,
    paye_tax         DOUBLE PRECISION NOT NULL DEFAULT 0,
    nsitf            DOUBLE PRECISION NOT NULL DEFAULT 0,
    net_pay          DOUBLE PRECISION NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr_performance_kpis (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES hr_employees(id) ON DELETE CASCADE,
    title       TEXT NOT NULL,
    target      TEXT NOT NULL,
    cycle       TEXT NOT NULL,
    progress    INT NOT NULL DEFAULT 0,
    status      TEXT NOT NULL DEFAULT 'ACTIVE',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr_training_programs (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title          TEXT NOT NULL,
    department     TEXT NOT NULL DEFAULT 'ALL',
    facilitator    TEXT NOT NULL DEFAULT '',
    budget         DOUBLE PRECISION NOT NULL DEFAULT 0,
    status         TEXT NOT NULL DEFAULT 'PROPOSED',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr_disciplinary_cases (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    reference      TEXT NOT NULL UNIQUE,
    employee_id    UUID NOT NULL REFERENCES hr_employees(id) ON DELETE CASCADE,
    incident_title TEXT NOT NULL,
    description    TEXT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'REPORTED',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr_offboarding_records (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id      UUID NOT NULL UNIQUE REFERENCES hr_employees(id) ON DELETE CASCADE,
    exit_type        TEXT NOT NULL,
    last_working_day TIMESTAMPTZ NOT NULL,
    handover_done    BOOLEAN NOT NULL DEFAULT false,
    it_cleared       BOOLEAN NOT NULL DEFAULT false,
    admin_cleared    BOOLEAN NOT NULL DEFAULT false,
    finance_cleared  BOOLEAN NOT NULL DEFAULT false,
    status           TEXT NOT NULL DEFAULT 'CLEARANCE_IN_PROGRESS',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS hr_compliance_records (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title      TEXT NOT NULL,
    category   TEXT NOT NULL,
    due_date   TIMESTAMPTZ NOT NULL,
    amount     DOUBLE PRECISION NOT NULL DEFAULT 0,
    status     TEXT NOT NULL DEFAULT 'UPCOMING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ── Certificate Engine & Batch Dispatch ───────────────────────────────────
CREATE TABLE IF NOT EXISTS certificate_templates (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    background_url  TEXT NOT NULL,
    background_type TEXT NOT NULL DEFAULT 'IMAGE',
    canvas_width    INT NOT NULL DEFAULT 1200,
    canvas_height   INT NOT NULL DEFAULT 850,
    fields_json     JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by      TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS certificate_batches (
    id               TEXT PRIMARY KEY,
    template_id      TEXT NOT NULL REFERENCES certificate_templates(id) ON DELETE CASCADE,
    title            TEXT NOT NULL,
    program_name     TEXT NOT NULL DEFAULT '',
    email_subject    TEXT NOT NULL DEFAULT '',
    email_body       TEXT NOT NULL DEFAULT '',
    batch_size       INT NOT NULL DEFAULT 25,
    delay_seconds    INT NOT NULL DEFAULT 2,
    total_recipients INT NOT NULL DEFAULT 0,
    sent_count       INT NOT NULL DEFAULT 0,
    failed_count     INT NOT NULL DEFAULT 0,
    status           TEXT NOT NULL DEFAULT 'DRAFT',
    created_by       TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at     TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS certificate_recipients (
    id               TEXT PRIMARY KEY,
    batch_id         TEXT NOT NULL REFERENCES certificate_batches(id) ON DELETE CASCADE,
    full_name        TEXT NOT NULL,
    email            TEXT NOT NULL,
    certificate_code TEXT NOT NULL UNIQUE,
    metadata_json    JSONB NOT NULL DEFAULT '{}'::jsonb,
    status           TEXT NOT NULL DEFAULT 'QUEUED',
    error_message    TEXT NOT NULL DEFAULT '',
    sent_at          TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_cert_batches_template_id ON certificate_batches (template_id);
CREATE INDEX IF NOT EXISTS idx_cert_recipients_batch_id ON certificate_recipients (batch_id);
CREATE INDEX IF NOT EXISTS idx_cert_recipients_code ON certificate_recipients (certificate_code);

-- ── IT Governance & Security Monitoring ───────────────────────────────────
CREATE TABLE IF NOT EXISTS it_credential_requests (
    id                TEXT PRIMARY KEY,
    ticket_number     TEXT NOT NULL UNIQUE,
    user_id           TEXT,
    requester_name    TEXT NOT NULL DEFAULT '',
    requester_email   TEXT NOT NULL,
    department        TEXT NOT NULL DEFAULT 'OPERATIONS',
    request_type      TEXT NOT NULL DEFAULT 'PASSWORD_CHANGE',
    priority          TEXT NOT NULL DEFAULT 'HIGH',
    reason            TEXT NOT NULL DEFAULT '',
    status            TEXT NOT NULL DEFAULT 'PENDING_IT_APPROVAL',
    reviewed_by_email TEXT NOT NULL DEFAULT '',
    it_notes          TEXT NOT NULL DEFAULT '',
    resolved_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS it_security_alerts (
    id          TEXT PRIMARY KEY,
    user_id     TEXT,
    user_email  TEXT NOT NULL,
    user_name   TEXT NOT NULL DEFAULT '',
    department  TEXT NOT NULL DEFAULT 'OPERATIONS',
    alert_type  TEXT NOT NULL DEFAULT 'PASSWORD_CHANGE_REQUEST',
    severity    TEXT NOT NULL DEFAULT 'MEDIUM',
    title       TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'OPEN',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_it_cred_req_status ON it_credential_requests (status);
CREATE INDEX IF NOT EXISTS idx_it_sec_alerts_status ON it_security_alerts (status);

-- ── Enterprise Email Campaign Queue & Kill-Switch Ledger ──────────────────
CREATE TABLE IF NOT EXISTS email_campaigns (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title            TEXT NOT NULL,
    subject          TEXT NOT NULL,
    content_html     TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'SENDING',
    total_recipients INT NOT NULL DEFAULT 0,
    sent_count       INT NOT NULL DEFAULT 0,
    failed_count     INT NOT NULL DEFAULT 0,
    cancelled_count  INT NOT NULL DEFAULT 0,
    created_by       TEXT NOT NULL DEFAULT '',
    started_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_email_campaign_status CHECK (status IN ('DRAFT', 'SENDING', 'PAUSED', 'SENT', 'PARTIAL', 'CANCELLED', 'FAILED'))
);

CREATE TABLE IF NOT EXISTS email_campaign_recipients (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id   UUID NOT NULL REFERENCES email_campaigns(id) ON DELETE CASCADE,
    email         TEXT NOT NULL,
    full_name     TEXT NOT NULL DEFAULT '',
    status        TEXT NOT NULL DEFAULT 'PENDING',
    error_message TEXT NOT NULL DEFAULT '',
    attempts      INT NOT NULL DEFAULT 0,
    sent_at       TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_email_recipient_status CHECK (status IN ('PENDING', 'SENT', 'FAILED', 'CANCELLED'))
);

CREATE INDEX IF NOT EXISTS idx_email_campaigns_status ON email_campaigns (status, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_email_campaign_recipients_lookup ON email_campaign_recipients (campaign_id, status);

-- ── updated_at Maintenance ───────────────────────────────────────────────
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_admins_updated_at ON admins;
CREATE TRIGGER trg_admins_updated_at BEFORE UPDATE ON admins
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_admin_sessions_updated_at ON admin_sessions;
CREATE TRIGGER trg_admin_sessions_updated_at BEFORE UPDATE ON admin_sessions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_pages_updated_at ON pages;
CREATE TRIGGER trg_pages_updated_at BEFORE UPDATE ON pages
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_portfolio_updated_at ON portfolio_developments;
CREATE TRIGGER trg_portfolio_updated_at BEFORE UPDATE ON portfolio_developments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_journal_updated_at ON journal_articles;
CREATE TRIGGER trg_journal_updated_at BEFORE UPDATE ON journal_articles
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_career_listings_updated_at ON career_listings;
CREATE TRIGGER trg_career_listings_updated_at BEFORE UPDATE ON career_listings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_custom_forms_updated_at ON custom_forms;
CREATE TRIGGER trg_custom_forms_updated_at BEFORE UPDATE ON custom_forms
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_production_release_requests_updated_at ON production_release_requests;
CREATE TRIGGER trg_production_release_requests_updated_at BEFORE UPDATE ON production_release_requests
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_dashboard_access_requests_updated_at ON dashboard_access_requests;
CREATE TRIGGER trg_dashboard_access_requests_updated_at BEFORE UPDATE ON dashboard_access_requests
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_visitors_updated_at ON visitors;
CREATE TRIGGER trg_visitors_updated_at BEFORE UPDATE ON visitors
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_visitor_report_schedules_updated_at ON visitor_report_schedules;
CREATE TRIGGER trg_visitor_report_schedules_updated_at BEFORE UPDATE ON visitor_report_schedules
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_hr_employees_updated_at ON hr_employees;
CREATE TRIGGER trg_hr_employees_updated_at BEFORE UPDATE ON hr_employees
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_hr_manpower_requisitions_updated_at ON hr_manpower_requisitions;
CREATE TRIGGER trg_hr_manpower_requisitions_updated_at BEFORE UPDATE ON hr_manpower_requisitions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_hr_job_candidates_updated_at ON hr_job_candidates;
CREATE TRIGGER trg_hr_job_candidates_updated_at BEFORE UPDATE ON hr_job_candidates
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_hr_attendance_records_updated_at ON hr_attendance_records;
CREATE TRIGGER trg_hr_attendance_records_updated_at BEFORE UPDATE ON hr_attendance_records
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_hr_leave_requests_updated_at ON hr_leave_requests;
CREATE TRIGGER trg_hr_leave_requests_updated_at BEFORE UPDATE ON hr_leave_requests
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_hr_payroll_runs_updated_at ON hr_payroll_runs;
CREATE TRIGGER trg_hr_payroll_runs_updated_at BEFORE UPDATE ON hr_payroll_runs
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_certificate_templates_updated_at ON certificate_templates;
CREATE TRIGGER trg_certificate_templates_updated_at BEFORE UPDATE ON certificate_templates
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DROP TRIGGER IF EXISTS trg_email_campaigns_updated_at ON email_campaigns;
CREATE TRIGGER trg_email_campaigns_updated_at BEFORE UPDATE ON email_campaigns
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
