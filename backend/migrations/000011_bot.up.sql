-- The outbox is the durable queue behind notifications. A business feature
-- writes an event into it inside the same transaction that commits the change
-- it describes; the bot process drains the queue and calls the Telegram API.
-- Committing the notification with its cause is what stops an order from being
-- created without the staff ever learning about it.
CREATE TABLE notification_outbox (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_type      text   NOT NULL
        CHECK (event_type IN ('new_order', 'order_status_changed')),
    -- Self-contained value describing the event as it happened. Rendering
    -- reads only this column, so a message never reflects later edits.
    payload         jsonb  NOT NULL,
    status          text   NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'sent', 'failed')),
    attempts        int    NOT NULL DEFAULT 0,
    -- Pending rows are claimed in this order, so a row that just failed with
    -- backoff does not jump the queue ahead of a fresh one.
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error      text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    processed_at    timestamptz
);

-- The bot wakes up as events land instead of waiting out a poll interval, so
-- an order appears in the admin chat within a second rather than only on the
-- next sweep.
CREATE FUNCTION notification_outbox_notify()
RETURNS TRIGGER AS $$
BEGIN
    PERFORM pg_notify('notification_outbox', '');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER notification_outbox_insert
    AFTER INSERT ON notification_outbox
    FOR EACH ROW EXECUTE FUNCTION notification_outbox_notify();

CREATE INDEX notification_outbox_pending_idx
    ON notification_outbox (next_attempt_at)
    WHERE status = 'pending';

-- Who may be contacted, and about what. A row is either a single admin
-- (kind = 'user', registered when they send /start to the bot) or a group
-- chat the bot was added to (kind = 'group', created from the admin panel).
-- events filters which notification types they receive.
CREATE TABLE bot_subscribers (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chat_id    text NOT NULL UNIQUE,
    name       text NOT NULL DEFAULT '',
    kind       text NOT NULL DEFAULT 'user' CHECK (kind IN ('user', 'group')),
    events     text[] NOT NULL DEFAULT ARRAY['new_order', 'order_status_changed'],
    active     boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER bot_subscribers_set_updated_at
    BEFORE UPDATE ON bot_subscribers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- The outbox replaces the per-order notified_flag: delivery state now lives
-- with the event, not on the order, and retry is the queue's job.
DROP INDEX orders_pending_notification_idx;
ALTER TABLE orders DROP COLUMN notified_at;