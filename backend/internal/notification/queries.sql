-- The outbox is the durable queue behind outbound notifications. It is written
-- transactionally by business features (order checkout, status changes) and
-- drained by the bot process, which renders each payload and sends it to every
-- subscriber subscribed to that event type.

-- name: InsertNotificationOutbox :one
INSERT INTO notification_outbox (event_type, payload)
VALUES ($1, $2)
RETURNING *;

-- The layer of the queue the bot's worker claims: pending events whose retry
-- time has come, oldest first. FOR UPDATE SKIP LOCKED lets several worker
-- replicas divide the backlog between them without delivering a message twice.
-- name: ClaimPendingOutbox :many
SELECT * FROM notification_outbox
WHERE status = 'pending' AND next_attempt_at <= now()
ORDER BY next_attempt_at, id
LIMIT sqlc.arg('lim')
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxSent :exec
UPDATE notification_outbox
SET status = 'sent', attempts = attempts + 1, processed_at = now()
WHERE id = $1;

-- Records a failure and either schedules a retry or gives up for good once the
-- attempts budget is spent. The backoff is computed by the caller so the retry
-- cadence lives with the scheduling code, not in SQL.
-- name: FailOutbox :exec
UPDATE notification_outbox
SET attempts = attempts + 1,
    last_error    = $2,
    status        = CASE WHEN attempts + 1 >= sqlc.arg('max_attempts')::int
                         THEN 'failed' ELSE 'pending' END,
    next_attempt_at = now() + make_interval(secs => sqlc.arg('backoff')::int)
WHERE id = $1;

-- name: ListActiveSubscribers :many
SELECT * FROM bot_subscribers
WHERE active
ORDER BY kind, id;

-- name: ListSubscribers :many
SELECT * FROM bot_subscribers ORDER BY id;

-- name: GetSubscriberByChatID :one
SELECT * FROM bot_subscribers WHERE chat_id = $1;

-- /start onboarding and the admin panel converge on this: the same chat can
-- never be registered twice, and re-registering reactivates a silenced one.
-- name: UpsertSubscriber :one
INSERT INTO bot_subscribers (chat_id, name, kind, events)
VALUES ($1, $2, $3, $4)
ON CONFLICT (chat_id) DO UPDATE SET
    name   = EXCLUDED.name,
    active = true
RETURNING *;

-- /start no longer subscribes outright. The chat is recorded as a pending
-- request (active = false) and is only notified once the admin approves it in
-- the panel or the chat proves itself with the admin password (/approve).
-- active is written explicitly: the column defaults to true, and a pending
-- request that slipped through as active would tell the admin "approved" while
-- the bot was still asking them to wait.
-- Re-sending /start must not auto-activate, so a conflict leaves the row —
-- and its active flag — untouched.
-- name: InsertSubscriberPending :one
INSERT INTO bot_subscribers (chat_id, name, kind, events, active)
VALUES ($1, $2, $3, $4, false)
ON CONFLICT (chat_id) DO NOTHING
RETURNING *;

-- name: UpdateSubscriber :one
UPDATE bot_subscribers
SET name = $2, kind = $3, events = $4, active = $5
WHERE id = $1
RETURNING *;

-- name: DeleteSubscriber :execrows
DELETE FROM bot_subscribers WHERE id = $1;