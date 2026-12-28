package registry

import (
	"context"
	"database/sql"
	"encoding/base32"
	"errors"

	"github.com/google/uuid"
)

var errMissingPlatform = errors.New("native session ID requires a platform")

// sessionID finds or creates a session for a new PR. The caller must acquire
// the SQLite write lock before looking up the PR and hold it through registration.
// Upgrading a read transaction can fail with SQLITE_BUSY despite a busy timeout.
//
// Only complete pairs identify a session. SQLite permits repeated NULLs in
// the unique key, so platform-only and anonymous sessions stay distinct.
func sessionID(ctx context.Context, tx *sql.Tx, platform, native string) (string, error) {
	if native != "" && platform == "" {
		return "", errMissingPlatform
	}
	if native != "" {
		var existing string
		err := tx.QueryRowContext(ctx, "SELECT id FROM sessions WHERE platform=? AND native=?", platform, native).Scan(&existing)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	}

	id, err := newID()
	if err != nil {
		return "", err
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO sessions (id, platform, native) VALUES (?, ?, nullif(?, ''))", id, platform, native); err != nil {
		return "", err
	}
	return id, nil
}

func newID() (string, error) {
	u, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(u[:]), nil
}
