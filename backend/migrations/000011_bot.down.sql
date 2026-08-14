ALTER TABLE orders ADD COLUMN notified_at timestamptz;
CREATE INDEX orders_pending_notification_idx
    ON orders (created_at) WHERE notified_at IS NULL;

DROP TRIGGER IF EXISTS bot_subscribers_set_updated_at ON bot_subscribers;
DROP TABLE IF EXISTS bot_subscribers;

DROP TRIGGER IF EXISTS notification_outbox_insert ON notification_outbox;
DROP FUNCTION IF EXISTS notification_outbox_notify();
DROP TABLE IF EXISTS notification_outbox;