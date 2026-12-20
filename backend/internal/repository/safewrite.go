package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/Jellystics/Jellystics/internal/textutil"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type strictWritesKey struct{}

// StrictWrites returns a context under which writes report a data error
// instead of skipping the offending row. A sync can afford to drop one bad row
// and move on; a restore runs in one transaction and must fail as a whole so
// that nothing is half applied.
func StrictWrites(ctx context.Context) context.Context {
	return context.WithValue(ctx, strictWritesKey{}, true)
}

func strictWrites(ctx context.Context) bool {
	v, _ := ctx.Value(strictWritesKey{}).(bool)
	return v
}

// writeBatchSize is the multi-row INSERT size.
const writeBatchSize = 500

// writeRows inserts (or upserts, with oc) rows in a way a single bad row can
// never block a whole batch:
//
//  1. every text value is sanitised (NUL bytes, broken UTF-8: textutil);
//  2. rows sharing a key are collapsed, the LAST one winning (a duplicated key
//     in one INSERT ... ON CONFLICT DO UPDATE fails with SQLSTATE 21000);
//  3. the batch is written inside a (nested) transaction; when the database
//     rejects it for a data reason, rows are retried one by one, each in its
//     own savepoint, and the offending rows are skipped with a clear log line.
//     A connection / context failure is returned as is (nothing is skipped).
//
// table is "" for the model's own table. It returns the number of rows
// skipped as unwritable.
func writeRows[T any](ctx context.Context, db *gorm.DB, table string, rows []T, key func(*T) string, oc *clause.OnConflict) (skipped int, err error) {
	rows = prepareRows(rows, key)
	if len(rows) == 0 {
		return 0, nil
	}
	// Failures are reported by our own (value-free) log lines and by the
	// returned error: gorm would dump the whole multi-row INSERT.
	db = db.Session(&gorm.Session{Logger: db.Logger.LogMode(logger.Silent)})
	insert := func(batch []T) error {
		return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if table != "" {
				tx = tx.Table(table)
			}
			if oc != nil {
				tx = tx.Clauses(*oc)
			}
			return tx.CreateInBatches(batch, writeBatchSize).Error
		})
	}
	err = insert(rows)
	if err == nil || !isDataError(err) || strictWrites(ctx) {
		return 0, err
	}
	if len(rows) == 1 {
		log.Printf("[repository] skipping unwritable row %q (%s): %v", key(&rows[0]), tableLabel(table, rows[0]), err)
		return 1, nil
	}
	log.Printf("[repository] batch of %d row(s) rejected (%v): retrying row by row", len(rows), err)
	for i := range rows {
		if err := insert(rows[i : i+1]); err != nil {
			if !isDataError(err) {
				return skipped, err
			}
			skipped++
			log.Printf("[repository] skipping unwritable row %q (%s): %v", key(&rows[i]), tableLabel(table, rows[i]), err)
		}
	}
	return skipped, nil
}

func tableLabel[T any](table string, row T) string {
	if table != "" {
		return table
	}
	return fmt.Sprintf("%T", row)
}

// prepareRows sanitises a copy of rows and keeps one row per key (the last
// version, at the position of the first occurrence).
func prepareRows[T any](rows []T, key func(*T) string) []T {
	out := make([]T, 0, len(rows))
	pos := make(map[string]int, len(rows))
	for i := range rows {
		r := rows[i]
		textutil.Sanitize(&r)
		k := key(&r)
		if j, ok := pos[k]; ok {
			out[j] = r
			continue
		}
		pos[k] = len(out)
		out = append(out, r)
	}
	return out
}

// upsertRows is writeRows with ON CONFLICT (column) DO UPDATE of cols.
func upsertRows[T any](ctx context.Context, db *gorm.DB, rows []T, column string, key func(*T) string, cols []string) error {
	_, err := upsertRowsN(ctx, db, rows, column, key, cols)
	return err
}

// upsertRowsN is upsertRows that also reports the number of skipped rows.
func upsertRowsN[T any](ctx context.Context, db *gorm.DB, rows []T, column string, key func(*T) string, cols []string) (int, error) {
	return writeRows(ctx, db, "", rows, key, &clause.OnConflict{
		Columns:   []clause.Column{{Name: column}},
		DoUpdates: clause.AssignmentColumns(cols),
	})
}

// SkippedRowsError is returned by writes whose caller must know that some
// rows could not be stored (the others were). Most writes only log them.
type SkippedRowsError struct {
	Table string
	Count int
}

func (e *SkippedRowsError) Error() string {
	return fmt.Sprintf("%d row(s) of %s could not be written (skipped, see log)", e.Count, e.Table)
}

// isDataError reports an error raised by the database about the data itself
// (rather than the connection or the context).
func isDataError(err error) bool {
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code[:2] {
		case "08", "53", "57", "58", "XX", "40": // connection, resources, operator intervention, system, deadlock
			return false
		}
		return true
	}
	msg := err.Error()
	// The driver refuses a value before sending it (integer overflow for an
	// int4 column, unencodable text...): the data is at fault.
	if strings.Contains(msg, "failed to encode args") || strings.Contains(msg, "unable to encode") {
		return true
	}
	return strings.Contains(msg, "SQLSTATE") && !strings.Contains(msg, "SQLSTATE 08") &&
		!strings.Contains(msg, "SQLSTATE 40")
}
