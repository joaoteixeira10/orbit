package notify

import "testing"

func TestGuardOutboundURL(t *testing.T) {
	blocked := []string{
		"http://127.0.0.1/x",
		"http://localhost/x",
		"http://169.254.169.254/latest/meta-data", // cloud metadata (link-local)
		"http://[::1]/x",
		"http://0.0.0.0/x",
		"ftp://example.com/x", // wrong scheme
		"not a url",
	}
	for _, u := range blocked {
		if err := guardOutboundURL(u); err == nil {
			t.Errorf("expected %q to be blocked", u)
		}
	}
	// Private LAN + public hosts are allowed (self-hosted ntfy/Gotify live on the LAN).
	for _, u := range []string{"https://discord.com/api/webhooks/1/abc", "http://192.168.1.50:8080/x", "http://10.0.0.5/x"} {
		if err := guardOutboundURL(u); err != nil {
			t.Errorf("expected %q to be allowed, got %v", u, err)
		}
	}
}

func TestRedactAndMerge(t *testing.T) {
	cur := Config{}
	cur.Email.Password = "smtp-secret"
	cur.Gotify.Token = "gotify-secret"
	cur.Ntfy.ServerURL = "https://ntfy.lan" // not a secret

	red := Redact(cur)
	if red.Email.Password != redactedSecret || red.Gotify.Token != redactedSecret {
		t.Fatal("secrets should be redacted on read")
	}
	if red.Ntfy.ServerURL != "https://ntfy.lan" {
		t.Fatal("non-secret fields must not be redacted")
	}

	// UI re-saves the redacted form but changes the gotify token.
	incoming := red
	incoming.Gotify.Token = "new-gotify-secret"
	merged, err := Merge(cur, incoming)
	if err != nil {
		t.Fatal(err)
	}
	if merged.Email.Password != "smtp-secret" {
		t.Errorf("unchanged (redacted) secret should be preserved, got %q", merged.Email.Password)
	}
	if merged.Gotify.Token != "new-gotify-secret" {
		t.Errorf("changed secret should be applied, got %q", merged.Gotify.Token)
	}
}

// TestMergeSecretStaysWithItsServer: a saved secret isn't kept for another
// server: not at once, not through an empty address; entered again (or
// cleared) it's fine, and so is another path or topic on the same server.
func TestMergeSecretStaysWithItsServer(t *testing.T) {
	cur := Config{
		Email:   EmailConfig{Host: "smtp.lan", Port: 587, Password: "smtp-secret"},
		Ntfy:    NtfyConfig{ServerURL: "https://ntfy.lan", Topic: "a", Token: "ntfy-secret"},
		Gotify:  GotifyConfig{ServerURL: "https://gotify.lan", Token: "gotify-secret"},
		Webhook: WebhookConfig{URL: "https://hooks.lan/a", Secret: "signing-key"},
	}
	for name, change := range map[string]func(*Config){
		"smtp host":      func(c *Config) { c.Email.Host = "smtp.evil.test" },
		"smtp port":      func(c *Config) { c.Email.Port = 2525 },
		"ntfy":           func(c *Config) { c.Ntfy.ServerURL = "https://evil.test" },
		"ntfy, emptied":  func(c *Config) { c.Ntfy.ServerURL = "" },
		"ntfy, user@":    func(c *Config) { c.Ntfy.ServerURL = "https://ntfy.lan@evil.test" },
		"ntfy, no https": func(c *Config) { c.Ntfy.ServerURL = "http://ntfy.lan" },
		"gotify":         func(c *Config) { c.Gotify.ServerURL = "https://gotify.lan:8443" },
	} {
		in := Redact(cur)
		change(&in)
		if got, err := Merge(cur, in); err == nil {
			t.Errorf("%s: kept for another server: %+v", name, got)
		}
	}

	in := Redact(cur)
	in.Email.Host, in.Email.Password = "smtp2.lan", "new-secret"
	in.Ntfy.ServerURL, in.Ntfy.Token = "https://ntfy.sh", ""
	in.Gotify.ServerURL = "https://GOTIFY.lan/push/"
	in.Webhook.URL = "https://elsewhere.lan/b"
	got, err := Merge(cur, in)
	if err != nil {
		t.Fatal(err)
	}
	if got.Email.Password != "new-secret" || got.Ntfy.Token != "" || got.Gotify.Token != "gotify-secret" || got.Webhook.Secret != "signing-key" {
		t.Errorf("merged: %+v", got)
	}
}
