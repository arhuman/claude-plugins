package fixtures

import (
	"database/sql"
	"os"
	"os/exec"
	"testing"
	"time"
)

var endpoint = "prod"

// ruleid: go.test-no-assertion
func TestNoAssertion(t *testing.T) {
	_ = parse("x")
}

// ok: go.test-no-assertion
func TestAsserts(t *testing.T) {
	if parse("x") != 1 {
		t.Fatal("parse")
	}
}

func TestSleep(t *testing.T) {
	done := make(chan struct{})
	go func() { close(done) }()
	// ruleid: go.test-sleep-as-sync
	time.Sleep(100 * time.Millisecond)
	select {
	case <-done:
	// ok: go.test-sleep-as-sync
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestBareReceive(t *testing.T) {
	ch := make(chan int, 1)
	go func() { ch <- 1 }()
	// ruleid: go.test-bare-receive
	if <-ch != 1 {
		t.Fatal("value")
	}
}

func TestTx(t *testing.T, db *sql.DB) {
	// ruleid: go.test-tx-no-rollback
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	_ = tx.Commit()
}

func TestTxCleanup(t *testing.T, db *sql.DB) {
	// ok: go.test-tx-no-rollback
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
}

func TestParallelSwap(t *testing.T) {
	t.Parallel()
	// ruleid: go.test-parallel-global-swap
	os.Setenv("MODE", "test")
	if parse("x") != 1 {
		t.Fatal("parse")
	}
}

func TestCommit(t *testing.T) {
	// ruleid: go.test-git-commit-no-verify
	if err := exec.Command("git", "commit", "-m", "x").Run(); err != nil {
		t.Fatal(err)
	}
	// ok: go.test-git-commit-no-verify
	if err := exec.Command("git", "commit", "--no-verify", "-m", "x").Run(); err != nil {
		t.Fatal(err)
	}
}

func parse(s string) int { return len(s) }
