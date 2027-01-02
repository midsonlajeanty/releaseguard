package redact

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStringMasksKnownSecretShapes(t *testing.T) {
	cases := []string{
		"key=AKIA" + strings.Repeat("Q", 16),
		"token: ghp_" + strings.Repeat("a", 36),
		"-----BEGIN RSA PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----",
		`password = "hunter22"`,
		`"api_key": "abcd1234efgh"`,
		"postgres://user:s3cr3t@db:5432/app",
	}
	for _, c := range cases {
		got := String(c)
		if !strings.Contains(got, Mask) {
			t.Errorf("not redacted: %q -> %q", c, got)
		}
	}
}

func TestSecretsInsideEncodedJSONAreMaskedAndStayValid(t *testing.T) {
	in, _ := json.Marshal(map[string]string{"code": `password = "hunter2secret"`, "nested": `{"api_key":"hunter2secret"}`})
	in, _ = json.Marshal(string(in))
	got := String(string(in))
	if strings.Contains(got, "hunter2secret") || !json.Valid([]byte(got)) {
		t.Fatalf("got %s", got)
	}
}

func TestStringKeepsOrdinaryCode(t *testing.T) {
	in := `user = get_user(id)  # password check below`
	if got := String(in); got != in {
		t.Fatalf("ordinary code altered: %q", got)
	}
}

func TestURLCredentialKeepsHost(t *testing.T) {
	got := String("postgres://user:s3cr3t@db:5432/app")
	if got != "postgres://user:"+Mask+"@db:5432/app" {
		t.Fatalf("unexpected: %q", got)
	}
}

func TestUnquotedEnvAndYAMLSecretsAreMasked(t *testing.T) {
	for _, c := range []string{"ENV DB_PASSWORD=hunter22secret", "export API_KEY=abcd1234efgh", "  password: hunter22secret"} {
		if got := String(c); strings.Contains(got, "hunter22secret") || strings.Contains(got, "abcd1234efgh") {
			t.Errorf("unquoted secret not redacted: %q -> %q", c, got)
		}
	}
	for _, c := range []string{"password = get_user(id)", "TOKEN=$GITHUB_TOKEN", "token: ${{ secrets.TOKEN }}"} {
		if got := String(c); got != c {
			t.Errorf("a reference, not a secret, was altered: %q -> %q", c, got)
		}
	}
}
