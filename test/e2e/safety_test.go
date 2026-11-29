package e2e

import "testing"

func TestGuardsBlock(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  deploy:\n    run: echo deployed\n    require:\n      files: [release-notes.md]\n")
	r := e.run("deploy")
	if r.code != 1 {
		t.Fatal("should be blocked")
	}
	expect(t, r.err, "Blocked: deploy", "release-notes.md: missing")
	e.write("release-notes.md", "x")
	expect(t, e.ok("deploy").out, "deployed")
}

func TestConfirmationAndProfiles(t *testing.T) {
	e := newEnv(t)
	e.config(`aliases:
  ship:
    run: echo shipping to $API_URL
    confirm: Ship it?
  url: echo url=$API_URL
envs:
  staging: {vars: {API_URL: https://staging.test}}
  prod: {vars: {API_URL: https://prod.test}}
`)
	if r := e.run("ship"); r.code != 1 {
		t.Fatal("needs --yes without a terminal")
	}
	expect(t, e.ok("ship", "--yes", "--env", "staging").out, "shipping to https://staging.test")
	expect(t, e.ok("url", "--env", "staging").out, "url=https://staging.test")
	if r := e.run("url", "--env", "prod"); r.code != 1 {
		t.Fatal("prod always asks first")
	}
	e.set("BOOST_YES=1")
	expect(t, e.ok("url", "--env", "prod").out, "url=https://prod.test")
}

func TestDangerousCommandWarns(t *testing.T) {
	e := newEnv(t)
	e.config("aliases:\n  wipe: rm -rf ./nothing-here\n")
	expect(t, e.ok("wipe").err, "deletes files and folders")
}
