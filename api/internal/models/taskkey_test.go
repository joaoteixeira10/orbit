package models

import "testing"

func TestTaskKeys(t *testing.T) {
	for name, want := range map[string]string{
		"Web Site Launch": "WSL", "Orçamento": "ORC", "Casa": "CAS", "My big long project name": "MBLP",
		"🎉": "T", "Q4 2027 planning": "QP", "école": "ECO", "AB": "AB",
	} {
		if got := TaskKeyFrom(name); got != want {
			t.Errorf("TaskKeyFrom(%q) = %q, want %q", name, got, want)
		}
		if !ValidTaskKey(TaskKeyFrom(name)) {
			t.Errorf("TaskKeyFrom(%q) isn't a valid key", name)
		}
	}
	if k, n, ok := ParseTaskRef(" web-12 "); !ok || k != "WEB" || n != 12 {
		t.Fatalf("ParseTaskRef: %q %d %v", k, n, ok)
	}
	for _, bad := range []string{"WEB", "WEB-", "-12", "WEB-0", "1AB-3", "TOOLONG-1", "WEB 12"} {
		if _, _, ok := ParseTaskRef(bad); ok {
			t.Errorf("ParseTaskRef(%q) took it", bad)
		}
	}
	if got := FreeTaskKey("ABCDEF", map[string]bool{"ABCDEF": true, "ABCDE2": true}); got != "ABCDE3" {
		t.Fatalf("FreeTaskKey: %q", got)
	}
	if TaskRef("WEB", 0) != "" || TaskRef("WEB", 7) != "WEB-7" {
		t.Fatal("TaskRef")
	}
}
