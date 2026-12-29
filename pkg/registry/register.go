package registry

import (
	"context"
	"database/sql"
	"errors"

	"github.com/madflojo/unfinished/pkg/source"
)

const registrationSchema = `CREATE TABLE registrations (
 id TEXT PRIMARY KEY, provider TEXT NOT NULL, host TEXT NOT NULL,
 kind TEXT NOT NULL, key TEXT NOT NULL, session TEXT NOT NULL REFERENCES sessions(id),
 UNIQUE(provider, host, kind, key)
) STRICT`

var errAssociation = errors.New("invalid or conflicting session association")

type registration struct {
	ref                       source.Ref
	session, platform, native string
}

type registrationResult struct {
	item, session string
	created       bool
}

// register accepts a canonical reference from the provider adapter. A conflict
// returns the existing IDs. A commit error requires verification by reference
// before retrying. Never start a network read until creation is confirmed.
func (s *Store) register(ctx context.Context, r registration) (registrationResult, error) {
	ref := r.ref
	if ref.Provider == "" || ref.Host == "" || ref.Kind == "" || ref.Key == "" {
		return registrationResult{}, source.ErrInvalidRef
	}
	if r.native != "" && r.platform == "" {
		return registrationResult{}, errMissingPlatform
	}
	if r.session != "" && r.platform != "" {
		return registrationResult{}, errAssociation
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return registrationResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var saved registrationResult
	var platform, native string
	err = tx.QueryRowContext(ctx, `SELECT r.id,r.session,s.platform,coalesce(s.native,'')
 FROM registrations r JOIN sessions s ON r.session=s.id
 WHERE r.provider=? AND r.host=? AND r.kind=? AND r.key=?`,
		ref.Provider, ref.Host, ref.Kind, ref.Key).Scan(&saved.item, &saved.session, &platform, &native)
	if err == nil {
		// Platform alone describes a new session. Only a complete pair identifies one.
		if r.session != "" && r.session != saved.session || r.native != "" && (r.platform != platform || r.native != native) {
			return saved, errAssociation
		}
		return saved, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return registrationResult{}, err
	}

	if r.session == "" {
		r.session, err = sessionID(ctx, tx, r.platform, r.native)
	} else {
		err = tx.QueryRowContext(ctx, "SELECT id FROM sessions WHERE id=?", r.session).Scan(&r.session)
		if errors.Is(err, sql.ErrNoRows) {
			return registrationResult{}, errAssociation
		}
	}
	if err != nil {
		return registrationResult{}, err
	}

	item, err := newID()
	if err != nil {
		return registrationResult{}, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO registrations (id,provider,host,kind,key,session) VALUES (?,?,?,?,?,?)`,
		item, ref.Provider, ref.Host, ref.Kind, ref.Key, r.session)
	if err != nil {
		return registrationResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return registrationResult{}, err
	}
	return registrationResult{item: item, session: r.session, created: true}, nil
}
