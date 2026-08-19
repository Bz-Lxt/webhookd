package wal_test

import (
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/webhookd/wal"
)

// TestAppendReplay round-trips records through the journal and asserts
// replay returns them in order with the assigned sequence numbers.
func TestAppendReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer j.Close()
	recs := []wal.Record{
		{Op: wal.OpRegister, Body: []byte(`{"id":"e1"}`), Stamp: "t1"},
		{Op: wal.OpEmit, Body: []byte(`{"id":"d1"}`), Stamp: "t2"},
		{Op: wal.OpEmit, Body: []byte(`{"id":"d2"}`), Stamp: "t3"},
	}
	for _, rec := range recs {
		if err := j.Append(rec); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
	got, err := wal.ReplayFile(path)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if len(got) != len(recs) {
		t.Fatalf("len = %d want %d", len(got), len(recs))
	}
	for i, rec := range got {
		if rec.Seq != uint64(i+1) {
			t.Fatalf("seq[%d] = %d want %d", i, rec.Seq, i+1)
		}
		if rec.Op != recs[i].Op {
			t.Fatalf("op[%d] = %q want %q", i, rec.Op, recs[i].Op)
		}
	}
}

// TestReopenPreservesSeq asserts the sequence counter is seeded from the
// last replayed record so ids stay monotonic across a restart.
func TestReopenPreservesSeq(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Append(wal.Record{Op: wal.OpEmit, Body: []byte(`"x"`)}); err != nil {
		t.Fatal(err)
	}
	if err := j.Close(); err != nil {
		t.Fatal(err)
	}
	j2, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j2.Close()
	if got := j2.NextSeq(); got != 2 {
		t.Fatalf("next seq = %d want 2", got)
	}
}

// TestFilterAndDump covers the analysis helpers.
func TestFilterAndDump(t *testing.T) {
	recs := []wal.Record{
		{Op: wal.OpRegister, Seq: 1},
		{Op: wal.OpEmit, Seq: 2},
		{Op: wal.OpEmit, Seq: 3},
	}
	if got := len(wal.FilterOp(recs, wal.OpEmit)); got != 2 {
		t.Fatalf("filter emit = %d want 2", got)
	}
	if got := wal.LastSeq(recs); got != 3 {
		t.Fatalf("last seq = %d want 3", got)
	}
	counts := wal.CountByOp(recs)
	if counts[wal.OpEmit] != 2 || counts[wal.OpRegister] != 1 {
		t.Fatalf("counts = %v", counts)
	}
	if _, err := wal.DumpJSON(recs); err != nil {
		t.Fatalf("dump: %v", err)
	}
}

// TestTruncatePrefix asserts compaction keeps records from keepFrom on.
func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, _ := wal.Open(path)
	defer j.Close()
	for i := 0; i < 4; i++ {
		if err := j.Append(wal.Record{Op: wal.OpEmit, Body: []byte(`"b"`)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.TruncatePrefix(3); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	got, _ := wal.ReplayFile(path)
	if len(got) != 2 {
		t.Fatalf("after truncate len = %d want 2", len(got))
	}
}
