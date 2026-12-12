package audit

import (
	"encoding/json"
	"io"

	"github.com/joaoteixeira10/orbit/api/internal/models"

	"go.uber.org/zap"
)

// forwardQueue bounds the entries waiting to be forwarded. Forwarding never
// blocks the action being audited: when the queue is full the entry is dropped
// from the forward (it is always in the database) and a warning is logged.
const forwardQueue = 256

// ForwardTo also sends every committed entry, as one JSON line, to sink (e.g.
// a SIEM via syslog). Call once at startup.
func (r *Recorder) ForwardTo(sink io.Writer) {
	r.forward = make(chan models.AuditLog, forwardQueue)
	go func() {
		for e := range r.forward {
			line, err := json.Marshal(forwardView(e))
			if err != nil {
				continue
			}
			if _, err := sink.Write(append([]byte("orbit audit "), line...)); err != nil {
				r.log.Warn("audit forward failed", zap.Error(err))
			}
		}
	}()
}

// ForwardToSyslog sends every entry to the syslog SyslogOptions.Addr names
// (syslog.go: a socket, UDP, TCP or TLS), tagged orbit. It returns the address
// as used, for the start's log line.
func (r *Recorder) ForwardToSyslog(o SyslogOptions) (string, error) {
	o.Tag = "orbit"
	w, where, err := DialSyslog(o)
	if err != nil {
		return "", err
	}
	r.ForwardTo(w)
	return where, nil
}

func (r *Recorder) enqueueForward(e models.AuditLog) {
	if r.forward == nil {
		return
	}
	select {
	case r.forward <- e:
	default:
		r.log.Warn("audit forward queue full; entry kept in the database only", zap.String("action", e.Action))
	}
}

// forwardView is the forwarded shape: the entry plus its chain hash (so a SIEM
// copy can be matched against /audit/verify).
func forwardView(e models.AuditLog) map[string]any {
	return map[string]any{
		"id": e.ID, "time": e.CreatedAt.UTC(), "user_id": e.UserID, "impersonator_id": e.ImpersonatorID,
		"action": e.Action, "target_type": e.TargetType, "target_id": e.TargetID, "ip": e.IP,
		"detail": json.RawMessage(orNull(e.Detail)), "hash": e.Hash,
	}
}

func orNull(s string) string {
	if s == "" {
		return "null"
	}
	return s
}
