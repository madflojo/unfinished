package registry

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/madflojo/unfinished/pkg/source"
)

const observationSchema = `CREATE TABLE observations (
 item TEXT PRIMARY KEY REFERENCES registrations(id), revision INTEGER NOT NULL,
 resource TEXT NOT NULL, baseline BLOB, partial BLOB
) STRICT`

const failureSchema = `CREATE TABLE failures (
 id TEXT PRIMARY KEY, item TEXT NOT NULL REFERENCES registrations(id),
 execution BLOB NOT NULL, evidence BLOB NOT NULL, resolution BLOB,
 UNIQUE(item,execution)
) STRICT`

var errStaleRefresh = errors.New("registration or evidence changed")
var errInvalidRefresh = errors.New("invalid refresh")

// refresh carries an already validated comparison for the first check workflow.
// Failures are new occurrences in candidate order. A resolution can target a failure
// in the same observation, before the registry has assigned it an ID.
type refresh struct {
	item        string
	revision    int64
	result      source.Result
	failures    []source.Build
	resolutions map[source.BuildKey]source.Build
}

// saveRefresh runs inside the caller's immediate transaction after tracking
// evaluates the locked state. Roll back on any error. IDs are provisional
// until commit. Every saved attempt advances the revision so a delayed read
// cannot replace a committed diagnostic. Only complete reads set the baseline.
func saveRefresh(ctx context.Context, tx *sql.Tx, r refresh) ([]string, error) {
	var revision int64
	var ref source.Ref
	var resource string
	err := tx.QueryRowContext(ctx, `SELECT r.provider,r.host,r.kind,r.key,
 coalesce(o.revision,0),coalesce(o.resource,'') FROM registrations r
 LEFT JOIN observations o ON o.item=r.id WHERE r.id=?`, r.item).Scan(&ref.Provider, &ref.Host, &ref.Kind, &ref.Key, &revision, &resource)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errStaleRefresh
	}
	if err != nil {
		return nil, err
	}
	if revision != r.revision {
		return nil, errStaleRefresh
	}
	if ref != r.result.Ref {
		return nil, source.ErrInvalidRef
	}

	partial := len(r.result.Gaps) > 0
	hasChanges := len(r.failures) > 0 || len(r.resolutions) > 0
	if (partial && hasChanges) || (!partial && r.result.Item == nil) {
		return nil, errInvalidRefresh
	}
	if item := r.result.Item; item != nil {
		if item.ID == "" {
			return nil, errInvalidRefresh
		}
		if resource != "" && resource != item.ID {
			return nil, source.ErrInvalidRef
		}
		resource = item.ID
	}

	data, err := json.Marshal(r.result)
	if err != nil {
		return nil, err
	}

	var baseline, attempt []byte
	if partial {
		attempt = data
	} else {
		baseline = data
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO observations(item,revision,resource,baseline,partial) VALUES(?,?,?,?,?)
 ON CONFLICT(item) DO UPDATE SET revision=excluded.revision,resource=excluded.resource,
 baseline=coalesce(excluded.baseline,observations.baseline),partial=excluded.partial`, r.item, revision+1, resource, baseline, attempt)
	if err != nil {
		return nil, err
	}
	return r.saveChanges(ctx, tx)
}

// saveChanges keeps the original failure evidence when a later run resolves it.
func (r refresh) saveChanges(ctx context.Context, tx *sql.Tx) ([]string, error) {
	var ids []string
	for _, build := range r.failures {
		id, err := newID()
		if err != nil {
			return nil, err
		}
		key, err := json.Marshal(build.Key)
		if err != nil {
			return nil, err
		}
		evidence, err := json.Marshal(build)
		if err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO failures(id,item,execution,evidence) VALUES(?,?,?,?)", id, r.item, key, evidence); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	for failed, build := range r.resolutions {
		key, err := json.Marshal(failed)
		if err != nil {
			return nil, err
		}
		evidence, err := json.Marshal(build)
		if err != nil {
			return nil, err
		}
		var updated string
		err = tx.QueryRowContext(ctx, "UPDATE failures SET resolution=? WHERE item=? AND execution=? AND resolution IS NULL RETURNING id", evidence, r.item, key).Scan(&updated)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errStaleRefresh
		}
		if err != nil {
			return nil, err
		}
	}
	return ids, nil
}
