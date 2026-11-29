package e2e

import "testing"

func TestPlaceholders(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  greet: echo \"Hello {{name=world}} from {{place}}\"\n")
	expect(t, e.ok("greet", "place=Paris").out, "Hello world from Paris")
	expect(t, e.ok("greet", "name=Sam", "place=Rome").out, "Hello Sam from Rome")
	r := e.run("greet")
	if r.code != 1 {
		t.Fatal("missing value should fail without a terminal")
	}
	expect(t, r.err, "place=...")
	expect(t, e.ok("greet", "place=X", "--dry-run").out, "Would run: echo \"Hello world from X\"")
}

func TestSecretsFromEnvironment(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  call: echo token={{secret:CI_TOKEN}}\n")
	e.set("CI_TOKEN=from-ci")
	r := e.ok("call")
	expect(t, r.out, "token=from-ci")
	expect(t, r.err, "token=••••")
}
