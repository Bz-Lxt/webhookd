package wal

// FilterOp returns the subset of recs whose Op matches op.
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq returns the highest Seq among recs, or zero if empty. It lets
// replayed code know how far the journal has advanced.
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// CountByOp tallies records by Op.
func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// GroupByOp buckets records by Op preserving order within each bucket.
func GroupByOp(recs []Record) map[string][]Record {
	out := map[string][]Record{}
	for _, rec := range recs {
		out[rec.Op] = append(out[rec.Op], rec)
	}
	return out
}
