package notify

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/models"
)

// How each channel did last: a test or a real delivery, working or failed
// (and why). Changing a channel's settings forgets it ("not tested yet").
// Kept as one small setting; nothing secret is in it.

const statusKey = "notification_status"

// Status is a channel's last result.
type Status struct {
	OK    bool      `json:"ok"`
	At    time.Time `json:"at"`
	Error string    `json:"error,omitempty"`
}

var statusMu sync.Mutex

// Statuses returns each channel's last result (absent: not tried since its
// settings last changed).
func (s *Service) Statuses() map[string]Status {
	statusMu.Lock()
	defer statusMu.Unlock()
	return s.readStatuses()
}

func (s *Service) readStatuses() map[string]Status {
	out := map[string]Status{}
	var row models.Setting
	if s.db.Where(&models.Setting{Key: statusKey}).First(&row).Error == nil {
		_ = json.Unmarshal([]byte(row.Value), &out)
	}
	return out
}

func (s *Service) writeStatuses(m map[string]Status) {
	b, _ := json.Marshal(m)
	if err := s.db.Save(&models.Setting{Key: statusKey, Value: string(b), UpdatedAt: time.Now()}).Error; err != nil && s.log != nil {
		s.log.Warn("notification status not kept")
	}
}

// record notes how a channel just did.
func (s *Service) record(channel string, err error) {
	statusMu.Lock()
	defer statusMu.Unlock()
	m := s.readStatuses()
	st := Status{OK: err == nil, At: time.Now().UTC()}
	if err != nil {
		st.Error = err.Error()
		if len(st.Error) > 300 {
			st.Error = st.Error[:300]
		}
	}
	m[channel] = st
	s.writeStatuses(m)
}

// ForgetStatus drops what's known of these channels (their settings changed).
func (s *Service) ForgetStatus(channels ...string) {
	statusMu.Lock()
	defer statusMu.Unlock()
	m := s.readStatuses()
	n := len(m)
	for _, c := range channels {
		delete(m, c)
	}
	if len(m) != n {
		s.writeStatuses(m)
	}
}
