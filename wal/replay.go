package wal

import "encoding/json"

// DumpJSON renders recs as a JSON array, used by the ops page's
// journal inspector.
func DumpJSON(recs []Record) ([]byte, error) {
	return json.Marshal(recs)
}

// LoadJSON is the inverse of DumpJSON for round-trip tests.
func LoadJSON(b []byte) ([]Record, error) {
	var out []Record
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Bodies returns the raw JSON bodies of recs in order, so a caller can
// unmarshal them into the right domain type without re-decoding frames.
func Bodies(recs []Record) []json.RawMessage {
	out := make([]json.RawMessage, 0, len(recs))
	for _, rec := range recs {
		out = append(out, rec.Body)
	}
	return out
}

// Stamps returns the Stamp field of each record in order.
func Stamps(recs []Record) []string {
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		out = append(out, rec.Stamp)
	}
	return out
}
