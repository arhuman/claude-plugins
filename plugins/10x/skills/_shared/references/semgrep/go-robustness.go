package fixtures

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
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

func readOK(r *http.Request) error {
	// ok: go.readall-unbounded
	b, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return err
	}
	if len(b) > maxBody {
		return errTooLarge
	}
	return nil
}

const maxBody = 1 << 20

var errTooLarge = errors.New("too large")

var slugRE = regexp.MustCompile(`^[a-z0-9-]+$`)

func clientBad() *http.Client {
	// ruleid: go.http-client-no-timeout
	return &http.Client{}
}

func clientOK() *http.Client {
	// ok: go.http-client-no-timeout
	return &http.Client{Timeout: 10 * time.Second}
}

func retryBad(do func() error) {
	// ruleid: go.retry-unbounded
	for {
		err := do()
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		return
	}
}

func retryOK(ctx context.Context, do func() error) error {
	for i := 0; i < 5; i++ {
		if err := do(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		// ok: go.retry-fixed-delay
		case <-time.After(time.Duration(1<<i) * 100 * time.Millisecond):
		}
	}
	return errTooLarge
}

func retryFixedBad(do func() error) {
	for i := 0; i < 5; i++ {
		if do() == nil {
			return
		}
		// ruleid: go.retry-fixed-delay
		time.Sleep(time.Second)
	}
}

func listenBad(h http.Handler) error {
	// ruleid: go.listen-without-shutdown
	return http.ListenAndServe(":8080", h)
}

func shutdownNotAwaited(ctx context.Context, h http.Handler) error {
	srv := &http.Server{Addr: ":8080", Handler: h, ReadHeaderTimeout: time.Second, IdleTimeout: time.Minute}
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()
	// ruleid: go.shutdown-not-awaited
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func shutdownAwaited(ctx context.Context, h http.Handler) error {
	srv := &http.Server{Addr: ":8080", Handler: h, ReadHeaderTimeout: time.Second, IdleTimeout: time.Minute}
	done := make(chan error, 1)
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		done <- srv.Shutdown(sctx)
	}()
	// ok: go.shutdown-not-awaited, go.listen-without-shutdown
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-done
}

func serverBad(h http.Handler) *http.Server {
	// ruleid: go.server-timeouts
	return &http.Server{Addr: ":8080", Handler: h}
}

func errLeakBad(w http.ResponseWriter, err error) {
	// ruleid: go.err-to-client
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func errLeakOK(w http.ResponseWriter, err error) {
	slog.Error("handler failed", "err", err)
	// ok: go.err-to-client
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func ctxBad(ctx context.Context, db *sql.DB) {
	// ruleid: go.context-background-with-ctx
	_, _ = db.ExecContext(context.Background(), "delete from t")
}

func regexBad(s string) bool {
	// ruleid: go.regexp-in-func
	return regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(s)
}

func regexOK(s string) bool {
	// ok: go.regexp-in-func
	return slugRE.MatchString(s)
}

func decodeBad(w http.ResponseWriter, r *http.Request) {
	var v map[string]any
	// ruleid: go.body-without-maxbytesreader
	_ = json.NewDecoder(r.Body).Decode(&v)
}

func decodeOK(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	var v map[string]any
	// ok: go.body-without-maxbytesreader
	_ = json.NewDecoder(r.Body).Decode(&v)
}

func cookieBad(w http.ResponseWriter) {
	// ruleid: go.cookie-not-secure
	http.SetCookie(w, &http.Cookie{Name: "s", Value: "v", HttpOnly: true})
}

func cookieOK(w http.ResponseWriter) {
	// ok: go.cookie-not-secure
	http.SetCookie(w, &http.Cookie{Name: "s", Value: "v", HttpOnly: true, Secure: true})
}

func replaceBad(ctx context.Context, db *sql.DB, id int, tags []string) error {
	if _, err := db.ExecContext(ctx, "delete from tags where id = $1", id); err != nil {
		return err
	}
	// ruleid: go.multi-write-no-tx
	_, err := db.ExecContext(ctx, "insert into tags select $1, unnest($2::text[])", id, tags)
	return err
}

func replaceOK(ctx context.Context, db *sql.DB, id int, tags []string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "delete from tags where id = $1", id); err != nil {
		return err
	}
	// ok: go.multi-write-no-tx
	if _, err := tx.ExecContext(ctx, "insert into tags select $1, unnest($2::text[])", id, tags); err != nil {
		return err
	}
	return tx.Commit()
}

func tempBad(path string, data []byte) error {
	// ruleid: go.fixed-temp-name
	if err := os.WriteFile(path+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func tempOK(path string, data []byte) error {
	// ok: go.fixed-temp-name
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func truncBad(resp *http.Response) ([]byte, error) {
	// ruleid: go.limitreader-truncation
	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}

func truncExcerpt(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		// ok: go.limitreader-truncation
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return errors.New(string(msg))
	}
	return nil
}

func sendBad(ctx context.Context, urls []string, fetch func(string) string) string {
	out := make(chan string)
	for _, u := range urls {
		go func(u string) {
			// ruleid: go.goroutine-send-no-ctx
			out <- fetch(u)
		}(u)
	}
	return <-out
}

func sendOK(ctx context.Context, urls []string, fetch func(string) string) string {
	out := make(chan string)
	for _, u := range urls {
		go func(u string) {
			select {
			// ok: go.goroutine-send-no-ctx
			case out <- fetch(u):
			case <-ctx.Done():
			}
		}(u)
	}
	return <-out
}
