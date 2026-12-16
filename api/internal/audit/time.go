package audit

import (
	"crypto/sha256"
	"encoding"
	"encoding/hex"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/models"
)

// timeKept is how finely an entry's time is written and hashed: what every
// database keeps (SQLite all of it, PostgreSQL microseconds, MySQL
// milliseconds), so the time read back is the time that was hashed.
const timeKept = time.Millisecond

// intact reports whether an entry's content still matches its hash.
//
// Until 0.17.2 the time was hashed to the nanosecond, and PostgreSQL dropped
// the last three digits: the entry read back never matched. They are found
// again by trying them all: the instant that gives the stored hash proves
// the entry is as it was written. An altered one matches at none.
func intact(e *models.AuditLog) bool {
	if chainHash(e.PrevHash, e) == e.Hash {
		return true
	}
	if e.CreatedAt.Nanosecond()%int(time.Microsecond) != 0 || e.CreatedAt.Year() < 1970 {
		return false // nothing was dropped
	}
	var want [sha256.Size]byte
	if n, err := hex.Decode(want[:], []byte(e.Hash)); err != nil || n != len(want) {
		return false
	}
	// Cut or rounded to the microsecond.
	at := e.CreatedAt.UnixNano()
	_, ok := searchTime(e.PrevHash+"\x1e"+chainFields(e), want, at-500, at+1000)
	return ok
}

// searchTime looks for the instant in [lo, hi) (Unix nanoseconds) whose hash,
// after prefix, is want. Only the last block or two change between instants:
// the hash of what comes before is computed once a second's worth.
func searchTime(prefix string, want [sha256.Size]byte, lo, hi int64) (time.Time, bool) {
	h := sha256.New()
	save, ok1 := h.(encoding.BinaryMarshaler)
	load, ok2 := h.(encoding.BinaryUnmarshaler)
	if !ok1 || !ok2 {
		return time.Time{}, false
	}
	var sum [sha256.Size]byte
	for n := lo; n < hi; {
		second := time.Unix(0, n).UTC().Truncate(time.Second)
		end := min(hi, second.Add(time.Second).UnixNano())
		start := []byte(prefix + second.Format("2006-01-02T15:04:05"))
		whole := len(start) / sha256.BlockSize * sha256.BlockSize
		h.Reset()
		h.Write(start[:whole])
		state, err := save.MarshalBinary()
		if err != nil {
			return time.Time{}, false
		}
		rest := start[whole:]
		for ; n < end; n++ {
			t := time.Unix(0, n).UTC()
			if load.UnmarshalBinary(state) != nil {
				return time.Time{}, false
			}
			// The end of time.RFC3339Nano, as chainContent has it.
			h.Write(t.AppendFormat(rest, ".999999999Z07:00"))
			if h.Sum(sum[:0]); sum == want {
				return t, true
			}
		}
	}
	return time.Time{}, false
}
