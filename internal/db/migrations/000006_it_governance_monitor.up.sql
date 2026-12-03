CREATE TABLE IF NOT EXISTS it_credential_requests (
  id TEXT PRIMARY KEY,
  ticket_number TEXT NOT NULL UNIQUE,
  user_id TEXT,
  requester_name TEXT NOT NULL DEFAULT '',
  requester_email TEXT NOT NULL,
  department TEXT NOT NULL DEFAULT 'OPERATIONS',
  request_type TEXT NOT NULL DEFAULT 'PASSWORD_CHANGE',
  priority TEXT NOT NULL DEFAULT 'HIGH',
  reason TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'PENDING_IT_APPROVAL',
  reviewed_by_email TEXT NOT NULL DEFAULT '',
  it_notes TEXT NOT NULL DEFAULT '',
  resolved_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS it_security_alerts (
  id TEXT PRIMARY KEY,
  user_id TEXT,
  user_email TEXT NOT NULL,
  user_name TEXT NOT NULL DEFAULT '',
  department TEXT NOT NULL DEFAULT 'OPERATIONS',
  alert_type TEXT NOT NULL DEFAULT 'PASSWORD_CHANGE_REQUEST',
  severity TEXT NOT NULL DEFAULT 'MEDIUM',
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'OPEN',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_it_cred_req_status ON it_credential_requests(status);
CREATE INDEX IF NOT EXISTS idx_it_sec_alerts_status ON it_security_alerts(status);
