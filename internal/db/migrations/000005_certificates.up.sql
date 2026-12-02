CREATE TABLE IF NOT EXISTS certificate_templates (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  background_url TEXT NOT NULL,
  background_type TEXT NOT NULL DEFAULT 'IMAGE',
  canvas_width INT NOT NULL DEFAULT 1200,
  canvas_height INT NOT NULL DEFAULT 850,
  fields_json JSONB NOT NULL DEFAULT '[]'::jsonb,
  created_by TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS certificate_batches (
  id TEXT PRIMARY KEY,
  template_id TEXT NOT NULL REFERENCES certificate_templates(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  program_name TEXT NOT NULL DEFAULT '',
  email_subject TEXT NOT NULL DEFAULT '',
  email_body TEXT NOT NULL DEFAULT '',
  batch_size INT NOT NULL DEFAULT 25,
  delay_seconds INT NOT NULL DEFAULT 2,
  total_recipients INT NOT NULL DEFAULT 0,
  sent_count INT NOT NULL DEFAULT 0,
  failed_count INT NOT NULL DEFAULT 0,
  status TEXT NOT NULL DEFAULT 'DRAFT',
  created_by TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS certificate_recipients (
  id TEXT PRIMARY KEY,
  batch_id TEXT NOT NULL REFERENCES certificate_batches(id) ON DELETE CASCADE,
  full_name TEXT NOT NULL,
  email TEXT NOT NULL,
  certificate_code TEXT NOT NULL UNIQUE,
  metadata_json JSONB NOT NULL DEFAULT '{}'::jsonb,
  status TEXT NOT NULL DEFAULT 'QUEUED',
  error_message TEXT NOT NULL DEFAULT '',
  sent_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_cert_batches_template_id ON certificate_batches(template_id);
CREATE INDEX IF NOT EXISTS idx_cert_recipients_batch_id ON certificate_recipients(batch_id);
CREATE INDEX IF NOT EXISTS idx_cert_recipients_code ON certificate_recipients(certificate_code);
