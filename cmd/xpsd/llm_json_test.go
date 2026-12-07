// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Yukihiro Nakamura

package main

import "testing"

// A reviewer reply with one extra closing brace after a valid object must
// still parse. Shape taken from a real gpt-oss-120b reply.
func TestParseChallengeTrailingBrace(t *testing.T) {
	raw := `{"agrees":true,"reachable":"no","confidence":"high","finding":"fixed path",` +
		`"evidence":[{"file":"/src/app.py","line":10,"note":"yaml.load on CONFIG_PATH"}],"call_path":[]}}`
	c := parseChallenge(raw)
	if c == nil {
		t.Fatal("reply with a trailing brace did not parse")
	}
	if !c.Agrees || c.Reachable != "no" || len(c.Evidence) != 1 || c.Evidence[0].Line != 10 {
		t.Fatalf("unexpected result: %+v", c)
	}
}

// Clean JSON, JSON with prose around it and fenced JSON keep parsing as before.
func TestParseChallengeStillAcceptsUsualForms(t *testing.T) {
	body := `{"agrees":false,"reachable":"yes","confidence":"medium","finding":"x",` +
		`"evidence":[{"file":"/src/a.py","line":3,"note":"n"}],"call_path":["a","b"]}`
	cases := map[string]string{
		"clean":          body,
		"trailing prose": body + "\nThat is my verdict.",
		"leading prose":  "Here is the JSON:\n" + body,
		"fenced":         "```json\n" + body + "\n```",
	}
	for name, raw := range cases {
		c := parseChallenge(raw)
		if c == nil || c.Reachable != "yes" || len(c.CallPath) != 2 {
			t.Errorf("%s: did not parse or wrong result: %+v", name, c)
		}
	}
}

// The primary verdict goes through the same extraction, so a trailing brace
// must not drop it either.
func TestExtractVerdictJSONTrailingBrace(t *testing.T) {
	raw := `{"cve":"CVE-2020-14343","reachable":"no","confidence":"medium"}}`
	if v := parseVerdict(extractVerdictJSON(raw)); v == nil || v.Reachable != "no" {
		t.Fatalf("verdict did not parse: %+v", v)
	}
}

// A raw newline or tab inside a string value must be accepted, while the
// newlines and indentation between tokens stay as they are.
func TestParseChallengeRawControlCharsInString(t *testing.T) {
	raw := "{\n  \"agrees\": true,\n  \"reachable\": \"no\",\n  \"confidence\": \"high\",\n" +
		"  \"finding\": \"line one\nline two\twith tab\",\n" +
		"  \"evidence\": [ { \"file\": \"/src/app.py\", \"line\": 10, \"note\": \"a\\\"quoted\\\" note\" } ],\n" +
		"  \"call_path\": []\n}}"
	c := parseChallenge(raw)
	if c == nil {
		t.Fatal("reply with raw control characters in a string did not parse")
	}
	if c.Finding != "line one\nline two\twith tab" || c.Evidence[0].Note != `a"quoted" note` {
		t.Fatalf("string content changed: finding=%q note=%q", c.Finding, c.Evidence[0].Note)
	}
}

// Escapes that are already valid (\" and \\) must not be escaped twice.
func TestEscapeControlCharsKeepsValidEscapes(t *testing.T) {
	in := `{"a":"x\"y\\z","b":"p` + "\n" + `q"}`
	want := `{"a":"x\"y\\z","b":"p\nq"}`
	if got := escapeControlCharsInStrings(in); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// A stray ")" before the closing brace must be dropped, while parentheses
// inside strings are kept. Shape taken from a real gpt-oss-120b reply.
func TestParseChallengeStrayParen(t *testing.T) {
	raw := `{"agrees":true,"reachable":"yes","confidence":"high","finding":"calls parse_config (app.py:9)",` +
		`"evidence":[{"file":"/src/app.py","line":9,"note":"__main__ reads stdin (attacker input)"}],"call_path":[])}`
	c := parseChallenge(raw)
	if c == nil {
		t.Fatal("reply with a stray parenthesis did not parse")
	}
	if c.Finding != "calls parse_config (app.py:9)" || c.Evidence[0].Note != "__main__ reads stdin (attacker input)" {
		t.Fatalf("parentheses inside strings changed: finding=%q note=%q", c.Finding, c.Evidence[0].Note)
	}
}

// A stray ")" and a raw newline in the same reply are both handled.
func TestParseChallengeStrayParenAndControlChar(t *testing.T) {
	raw := "{\"agrees\":false,\"reachable\":\"no\",\"confidence\":\"low\",\"finding\":\"a\nb (c)\"," +
		"\"evidence\":[{\"file\":\"/src/x.py\",\"line\":1,\"note\":\"n\"}],\"call_path\":[]})"
	c := parseChallenge(raw)
	if c == nil || c.Reachable != "no" || c.Finding != "a\nb (c)" {
		t.Fatalf("did not parse or wrong result: %+v", c)
	}
}
