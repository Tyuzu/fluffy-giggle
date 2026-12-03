ALTER TABLE merchandise
  ADD COLUMN IF NOT EXISTS entity_type TEXT,
  ADD COLUMN IF NOT EXISTS entity_id TEXT;

UPDATE merchandise
SET entity_type = 'event', entity_id = event_id
WHERE event_id IS NOT NULL
  AND entity_type IS NULL;

UPDATE merchandise
SET entity_type = 'standalone', entity_id = NULL
WHERE entity_type IS NULL;

ALTER TABLE merchandise
  ALTER COLUMN entity_type SET NOT NULL,
  ALTER COLUMN entity_type SET DEFAULT 'standalone';

ALTER TABLE purchases
  DROP CONSTRAINT IF EXISTS purchases_item_type_check;

ALTER TABLE purchases
  ADD CONSTRAINT purchases_item_type_check
  CHECK (item_type IN ('merchandise', 'ticket', 'product'));

ALTER TABLE purchases
  ADD COLUMN IF NOT EXISTS stripe_payment_intent_id TEXT,
  ADD COLUMN IF NOT EXISTS stripe_payment_status TEXT;

CREATE INDEX IF NOT EXISTS idx_merchandise_entity
  ON merchandise(entity_type, entity_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_purchases_stripe_payment_intent
  ON purchases(stripe_payment_intent_id);
