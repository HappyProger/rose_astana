// Command migrate applies and rolls back database migrations.
//
// It replaces the golang-migrate CLI, which registers its database drivers
// behind build tags: installed as a Go tool dependency it builds without any
// of them and fails at runtime with "unknown driver postgres". Build tags
// cannot be passed through `go tool`, so the runner lives here instead.
//
// Doing it this way also keeps pgx as the only PostgreSQL driver in the
// module — the golang-migrate "postgres" driver would drag in lib/pq purely
// for migrations.
//
// Usage:
//
//	go run ./cmd/migrate up            apply every pending migration
//	go run ./cmd/migrate down [n]      roll back n migrations (default 1)
//	go run ./cmd/migrate down all      roll everything back
//	go run ./cmd/migrate version       print the current schema version
//	go run ./cmd/migrate force <v>     clear a dirty state, see below
//	go run ./cmd/migrate drop          drop everything in the schema
//	go run ./cmd/migrate create <name> scaffold the next migration pair
package main

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	// Registers the "pgx5" database driver.
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/joho/godotenv"

	"github.com/Madoha/gulder.kz/backend/migrations"
)

func main() {
	databaseURL := flag.String("database", "",
		"PostgreSQL connection URL (defaults to DATABASE_URL)")
	flag.Parse()

	if err := run(*databaseURL, flag.Args()); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
}

func run(databaseURL string, args []string) error {
	if len(args) == 0 {
		flag.Usage()
		return errors.New("a command is required: up, down, version, force, drop or create")
	}

	// Scaffolding a migration touches the filesystem, not the database, so it
	// runs before any connection is attempted — creating a migration must
	// work without a database to hand.
	if args[0] == "create" {
		return createMigration(args[1:])
	}

	// Migrations deliberately do not load the full application config: they
	// must run in a deploy step or a CI job that has a database URL and
	// nothing else, without also demanding a JWT secret.
	_ = godotenv.Load()

	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		return errors.New("no database URL: pass -database or set DATABASE_URL")
	}

	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}

	target, err := migrateURL(databaseURL)
	if err != nil {
		return err
	}

	migrator, err := migrate.NewWithSourceInstance("iofs", source, target)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	// Only the source error matters to a caller; the database error is a
	// close failure on a connection that is being discarded anyway.
	defer func() {
		sourceErr, _ := migrator.Close()
		if sourceErr != nil {
			fmt.Fprintf(os.Stderr, "migrate: closing source: %v\n", sourceErr)
		}
	}()

	return execute(migrator, args)
}

func execute(migrator *migrate.Migrate, args []string) error {
	switch command := args[0]; command {
	case "up":
		return report(migrator, migrator.Up())

	case "down":
		// Rolling everything back is destructive enough that it must be
		// spelled out rather than being what a bare "down" happens to do.
		if len(args) > 1 && args[1] == "all" {
			return report(migrator, migrator.Down())
		}

		steps := 1
		if len(args) > 1 {
			parsed, err := strconv.Atoi(args[1])
			if err != nil || parsed < 1 {
				return fmt.Errorf("down expects a positive number of steps or \"all\", got %q", args[1])
			}
			steps = parsed
		}
		return report(migrator, migrator.Steps(-steps))

	case "version":
		version, dirty, err := migrator.Version()
		if errors.Is(err, migrate.ErrNilVersion) {
			fmt.Println("no migrations applied yet")
			return nil
		}
		if err != nil {
			return fmt.Errorf("read version: %w", err)
		}

		if dirty {
			// A dirty version blocks every later run, and the message is the
			// only place a reader learns how to get out of it.
			fmt.Printf("version %d (DIRTY — a migration failed part-way; "+
				"fix the SQL, then: go run ./cmd/migrate force %d)\n", version, version-1)
			return nil
		}
		fmt.Printf("version %d\n", version)
		return nil

	case "force":
		if len(args) < 2 {
			return errors.New("force requires a version number")
		}
		version, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("force expects a version number, got %q", args[1])
		}
		if err := migrator.Force(version); err != nil {
			return fmt.Errorf("force version: %w", err)
		}
		fmt.Printf("forced version %d\n", version)
		return nil

	case "drop":
		if err := migrator.Drop(); err != nil {
			return fmt.Errorf("drop schema: %w", err)
		}
		fmt.Println("dropped everything")
		return nil

	default:
		return fmt.Errorf(
			"unknown command %q: expected up, down, version, force, drop or create", command)
	}
}

// createMigration scaffolds the next numbered up/down pair.
//
// The sequence number is derived from the files already present rather than
// from a timestamp, which keeps the directory readable and makes the order
// obvious. Both files are created: a migration without a working down file is
// the thing that turns a bad deploy into an outage.
func createMigration(args []string) error {
	if len(args) == 0 {
		return errors.New("create requires a name, e.g. create add_gift_cards")
	}

	name := strings.ToLower(strings.TrimSpace(args[0]))
	if !migrationNamePattern.MatchString(name) {
		return fmt.Errorf(
			"name %q must contain only lowercase letters, digits and underscores", name)
	}

	const dir = "./migrations"

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read %s: %w", dir, err)
	}

	next := 1
	for _, entry := range entries {
		matches := migrationSeqPattern.FindStringSubmatch(entry.Name())
		if matches == nil {
			continue
		}
		if seq, convErr := strconv.Atoi(matches[1]); convErr == nil && seq >= next {
			next = seq + 1
		}
	}

	for suffix, template := range map[string]string{
		"up":   "-- %s\n\n",
		"down": "-- Reverses %s.\n--\n-- Every migration needs a working down file: it is what makes a bad\n-- deploy recoverable rather than an incident.\n\n",
	} {
		path := filepath.Join(dir, fmt.Sprintf("%06d_%s.%s.sql", next, name, suffix))

		// O_EXCL so a name collision is reported instead of silently
		// overwriting a migration someone else just wrote.
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("create %s: %w", path, err)
		}

		_, writeErr := fmt.Fprintf(file, template, name)
		closeErr := file.Close()

		if writeErr != nil {
			return fmt.Errorf("write %s: %w", path, writeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close %s: %w", path, closeErr)
		}

		fmt.Println(path)
	}
	return nil
}

var (
	migrationNamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)
	migrationSeqPattern  = regexp.MustCompile(`^(\d+)_`)
)

// report turns "nothing to do" into a success. A deploy step that runs
// migrations on every release must not fail simply because the schema was
// already current.
func report(migrator *migrate.Migrate, err error) error {
	if errors.Is(err, migrate.ErrNoChange) {
		fmt.Println("no change: schema is already up to date")
		return nil
	}
	if err != nil {
		return err
	}

	version, dirty, versionErr := migrator.Version()
	if versionErr == nil {
		fmt.Printf("done: version %d", version)
		if dirty {
			fmt.Print(" (dirty)")
		}
		fmt.Println()
		return nil
	}

	fmt.Println("done")
	return nil
}

// migrateURL rewrites the connection scheme for golang-migrate.
//
// The application's DATABASE_URL uses postgres://, which is what pgxpool
// expects. golang-migrate picks its driver from the scheme, and the pgx/v5
// driver registers itself as "pgx5" — so the scheme is translated here rather
// than making every environment carry a second, migration-only URL.
func migrateURL(databaseURL string) (string, error) {
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return "", fmt.Errorf("parse database url: %w", err)
	}

	switch parsed.Scheme {
	case "postgres", "postgresql", "pgx", "pgx5":
		parsed.Scheme = "pgx5"
	default:
		return "", fmt.Errorf("unsupported database scheme %q: expected postgres://", parsed.Scheme)
	}
	return parsed.String(), nil
}
