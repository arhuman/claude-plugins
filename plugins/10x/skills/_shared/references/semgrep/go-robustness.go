package fixtures

import (
	"bufio"
	"database/sql"
	"io"
	"net/http"
	"os"
)

func txBad(db *sql.DB) error {
	// ruleid: go.tx-no-deferred-rollback
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	return tx.Commit()
}

func txOK(db *sql.DB) error {
	// ok: go.tx-no-deferred-rollback
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	return tx.Commit()
}

func scanBad(f *os.File) {
	s := bufio.NewScanner(f)
	// ruleid: go.scanner-err-unchecked
	for s.Scan() {
		_ = s.Text()
	}
}

func scanOK(f *os.File) error {
	s := bufio.NewScanner(f)
	// ok: go.scanner-err-unchecked
	for s.Scan() {
		_ = s.Text()
	}
	return s.Err()
}

func loopBad(db *sql.DB, ids []int) {
	for _, id := range ids {
		// ruleid: go.query-in-loop
		db.QueryRow("select 1 where id = ?", id)
	}
}

func loopOK(db *sql.DB, ids []int) {
	// ok: go.query-in-loop
	db.Query("select 1 where id in (?)", ids)
}

func readBad(r *http.Request) {
	// ruleid: go.readall-unbounded
	_, _ = io.ReadAll(r.Body)
}

func readOK(r *http.Request) {
	// ok: go.readall-unbounded
	_, _ = io.ReadAll(io.LimitReader(r.Body, 1<<20))
}
