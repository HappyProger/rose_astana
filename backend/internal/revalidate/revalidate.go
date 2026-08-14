// Package revalidate tells the Next.js panel to drop its storefront data
// cache after an admin edit.
//
// The storefront caches catalog responses on a timer, so a freshly edited
// price would stay invisible to visitors for up to a minute. Admin writes are
// rare relative to reads, so the cost of always purging after one is nothing;
// the benefit is that a change is visible on the site the moment it is saved.
//
// The call is deliberately decoupled from the handler that triggered it: it
// runs in a goroutine with its own deadline, and a slow or unreachable panel
// must not make an admin edit fail. If the panel is down the storefront
// simply recovers on its own once the next TTL rolls over.
package revalidate

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/Madoha/gulder.kz/backend/internal/common/config"
)

// secretHeader keys the request the same way the panel expects it.
const secretHeader = "X-Revalidate-Secret"

var writeMethods = map[string]bool{
	http.MethodPost:   true,
	http.MethodPatch:  true,
	http.MethodPut:    true,
	http.MethodDelete: true,
}

// Client posts to the panel's revalidate webhook.
type Client struct {
	config config.Revalidate
	log    *slog.Logger
	http   *http.Client
}

func New(cfg config.Revalidate, log *slog.Logger) *Client {
	return &Client{
		config: cfg,
		log:    log,
		http:   &http.Client{Timeout: cfg.Timeout},
	}
}

// Enabled reports whether an admin write should notify the panel.
func (c *Client) Enabled() bool { return c.config.Enabled }

// Purge requests a full storefront cache drop. It is best-effort: a failure
// is logged and forgotten, because the cache expires on its own and retrying
// after the admin already has their answer helps nothing.
func (c *Client) Purge(ctx context.Context) {
	if !c.Enabled() {
		return
	}

	// Go's http.Client already timeouts the wire part; the deadline also caps
	// the connection stall. Called from a goroutine, so it never borrows the
	// request's context, which would already be cancelled by the time the
	// admin edit returned.
	requestCtx, cancel := context.WithTimeout(ctx, c.config.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(
		requestCtx, http.MethodPost, c.config.URL, nil)
	if err != nil {
		c.log.Error("revalidate: failed to build request",
			slog.String("error", err.Error()))
		return
	}
	req.Header.Set(secretHeader, c.config.Secret)

	resp, err := c.http.Do(req)
	if err != nil {
		c.log.Warn("revalidate: could not reach panel",
			slog.String("error", err.Error()))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.log.Warn("revalidate: panel rejected purge",
			slog.Int("status", resp.StatusCode))
	}
}

// PurgeAfterWrite is middleware that watches the /admin subtree and triggers
// a purge whenever a write request succeeds. Reads and failed writes change
// nothing on the storefront, so only those pass the response writer through.
//
// Placement matters: it must wrap the handlers it wants to observe, so it sits
// inside the admin mount alongside RequireAdmin, not on the public tree where
// it would also fire on successful checkouts and cart mutations.
func (c *Client) PurgeAfterWrite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !c.Enabled() || !writeMethods[r.Method] {
			next.ServeHTTP(w, r)
			return
		}

		// WrapResponseWriter records the status so the purge only fires on a
		// real change, not on the validation error the admin just submitted.
		wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(wrapped, r)

		if wrapped.Status() >= 200 && wrapped.Status() < 300 {
			// context.WithoutCancel keeps any request-scoped values but drops
			// the cancellation: by the time the goroutine runs, the admin
			// edit's context is already dead.
			go c.Purge(context.WithoutCancel(r.Context()))
		}
	})
}
