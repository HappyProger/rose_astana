package bot

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// listenRetry is how long to pause before reconnecting after the listen
// channel hiccups. Long enough not to storm the database, short enough that a
// redeployed API starts delivering again within the next drain.
const listenRetry = time.Second

// Listen wakes the outbox worker the moment a new event lands. The API's
// NOTIFY trigger makes this near-instant; without it an order notification
// would wait out the worker's poll interval on the busiest moments of the day.
//
// A dedicated connection is held for the lifetime of the process. Postgres
// LISTEN has no server-side timeout, so when the connection dies underneath
// us the wait returns and the loop reconnects and re-subscribes before
// sleeping again.
func Listen(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, wake chan<- struct{}) {
	for {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			if !retryOrDone(ctx) {
				return
			}
			log.Error("listen: acquire failed", slog.String("error", err.Error()))
			continue
		}

		// LISTEN is connection-scoped: it is issued on the dedicated
		// connection and survives as long as that connection does.
		if _, err := conn.Exec(ctx, "LISTEN notification_outbox"); err != nil {
			conn.Release()
			if !retryOrDone(ctx) {
				return
			}
			log.Error("listen: failed to LISTEN", slog.String("error", err.Error()))
			continue
		}

		waiting := true
		for waiting {
			notification, err := conn.Conn().WaitForNotification(ctx)
			if err != nil {
				if ctx.Err() != nil {
					conn.Release()
					return
				}
				conn.Release()
				log.Error("listen: channel dropped", slog.String("error", err.Error()))
				waiting = false
				break
			}

			if notification != nil && notification.Channel == "notification_outbox" {
				// Non-blocking send: if the worker is already awake, the
				// pending drain covers whatever just landed.
				select {
				case wake <- struct{}{}:
				default:
				}
			}
		}

		if ctx.Err() != nil {
			return
		}
		time.Sleep(listenRetry)
	}
}

// retryOrDone sleeps a moment and reports whether the caller should retry.
// It returns false only when the context is done, so shutdown is never
// delayed awaiting a reconnect.
func retryOrDone(ctx context.Context) bool {
	timer := time.NewTimer(listenRetry)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
