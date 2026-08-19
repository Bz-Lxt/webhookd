package wal

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Journal is an append-only, fsync-on-append file holding durable
// intents. It is the source of recovery: any record successfully
// appended here survives a process kill, and replay reconciles it into
// the SQLite store on the next Open.
type Journal struct {
	mu   sync.Mutex
	path string
	file *os.File
	seq  uint64
}

// Open creates or opens the journal at path, then replays it to seed the
// in-memory sequence counter. A missing file is not an error: a fresh
// journal simply starts at sequence zero.
func Open(path string) (*Journal, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	j := &Journal{path: path, file: f}
	recs, err := ReplayFile(path)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if n := len(recs); n > 0 {
		j.seq = recs[n-1].Seq
	}
	return j, nil
}

// Path returns the on-disk journal location.
func (j *Journal) Path() string { return j.path }

// NextSeq returns the next sequence number without appending. It is
// used to pre-assign a sequence for an idempotent re-append during
// replay.
func (j *Journal) NextSeq() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.seq++
	return j.seq
}

// Append encodes rec, writes it, and fsyncs before returning. A record
// whose Seq is zero is assigned the next sequence; a record whose Seq is
// already set updates the high-water mark so replay stays monotonic.
func (j *Journal) Append(rec Record) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if rec.Seq == 0 {
		j.seq++
		rec.Seq = j.seq
	} else if rec.Seq > j.seq {
		j.seq = rec.Seq
	}
	frame, err := Encode(rec)
	if err != nil {
		return err
	}
	if _, err := j.file.Write(frame); err != nil {
		return err
	}
	return j.file.Sync()
}

// AppendAll appends recs in order under a single held lock, fsyncing
// once at the end. It is the batched path used by replay so a recovery
// does not pay one fsync per record.
func (j *Journal) AppendAll(recs []Record) error {
	if len(recs) == 0 {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	for i := range recs {
		if recs[i].Seq == 0 {
			j.seq++
			recs[i].Seq = j.seq
		} else if recs[i].Seq > j.seq {
			j.seq = recs[i].Seq
		}
		frame, err := Encode(recs[i])
		if err != nil {
			return err
		}
		if _, err := j.file.Write(frame); err != nil {
			return err
		}
	}
	return j.file.Sync()
}

// Close flushes and closes the underlying file. Double-close is a no-op.
func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return nil
	}
	err := j.file.Close()
	j.file = nil
	return err
}

// TruncatePrefix rewrites the journal to drop every record whose Seq is
// less than keepFrom. It writes a temporary file, fsyncs it, then renames
// over the live journal so a crash during compaction never leaves a
// half-written journal.
func (j *Journal) TruncatePrefix(keepFrom uint64) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	recs, err := ReplayFile(j.path)
	if err != nil {
		return err
	}
	keep := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq >= keepFrom {
			keep = append(keep, rec)
		}
	}
	tmp := j.path + ".tmp"
	tf, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	for _, rec := range keep {
		frame, err := Encode(rec)
		if err != nil {
			_ = tf.Close()
			return err
		}
		if _, err := tf.Write(frame); err != nil {
			_ = tf.Close()
			return err
		}
	}
	if err := tf.Sync(); err != nil {
		_ = tf.Close()
		return err
	}
	if err := tf.Close(); err != nil {
		return err
	}
	if err := j.file.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, j.path); err != nil {
		return err
	}
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Seek(0, 2); err != nil {
		return err
	}
	j.file = f
	return nil
}

// ReplayFile reads the whole journal and returns the records in order.
// It stops at the first frame that fails to decode, treating the tail as
// a torn write from a crash. A missing file yields nil and no error.
func ReplayFile(path string) ([]Record, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Record
	i := 0
	for i+HeaderLen <= len(raw) {
		n := int(binaryLen(raw[i+4 : i+8]))
		end := i + HeaderLen + n
		if n < 0 || end > len(raw) {
			break
		}
		rec, err := Decode(raw[i:end])
		if err != nil {
			return nil, fmt.Errorf("replay offset %d: %w", i, err)
		}
		out = append(out, rec)
		i = end
	}
	return out, nil
}

// binaryLen reads a big-endian uint32 from a 4-byte slice without
// pulling encoding/binary into this helper.
func binaryLen(b []byte) uint32 {
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}
