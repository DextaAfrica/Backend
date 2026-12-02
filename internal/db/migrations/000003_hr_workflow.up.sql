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
