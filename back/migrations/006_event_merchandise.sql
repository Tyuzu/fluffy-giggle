ALTER TABLE merchandise
  ADD COLUMN IF NOT EXISTS event_id TEXT;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'fk_merchandise_event'
  ) THEN
    ALTER TABLE merchandise
      ADD CONSTRAINT fk_merchandise_event
      FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_merchandise_event ON merchandise(event_id, status, created_at DESC);
