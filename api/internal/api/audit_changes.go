package api

import (
	"encoding/json"
	"reflect"
	"strings"
)

// changedMark stands for a field that changed but isn't shown in the audit
// log (an image, a long text, a secret).
const changedMark = "…"

// secretField is a field whose value never goes into the audit log, whatever
// its length: a password, a token, a key, a webhook or other URL with a
// secret in it.
func secretField(k string) bool {
	k = strings.ToLower(k)
	for _, s := range []string{"password", "secret", "token", "key", "url", "webhook"} {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// changes is what a "change these fields" request changed, for the audit
// log's details (as NTE's): each field sent (JSON name), with its new value
// when it's short — a switch on or off, a name, a colour — or changedMark
// for an image, a long text or a secret. Fields not sent (null) aren't there.
func changes(req any) map[string]any {
	b, err := json.Marshal(req)
	if err != nil {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	out := map[string]any{}
	for k, v := range m {
		switch x := v.(type) {
		case nil:
		case bool, float64:
			out[k] = x
		case string:
			if secretField(k) || len(x) > 60 || strings.HasPrefix(x, "data:") {
				out[k] = changedMark
			} else {
				out[k] = x
			}
		case []any:
			parts := make([]string, 0, len(x))
			for _, e := range x {
				if s, ok := e.(string); ok {
					parts = append(parts, s)
				}
			}
			out[k] = strings.Join(parts, ", ")
		default:
			out[k] = changedMark
		}
	}
	return out
}

// changedSections names the top-level fields that differ between two saves
// of a whole settings document (one sent in full each time, like the
// notification channels): each as changedMark, never its value.
func changedSections(before, after any) map[string]any {
	var a, b map[string]any
	if x, err := json.Marshal(before); err == nil {
		_ = json.Unmarshal(x, &a)
	}
	if x, err := json.Marshal(after); err == nil {
		_ = json.Unmarshal(x, &b)
	}
	out := map[string]any{}
	for k, v := range b {
		if !reflect.DeepEqual(a[k], v) {
			out[k] = changedMark
		}
	}
	for k := range a {
		if _, ok := b[k]; !ok {
			out[k] = changedMark
		}
	}
	return out
}
