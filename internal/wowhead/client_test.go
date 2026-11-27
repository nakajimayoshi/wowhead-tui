package wowhead

import "testing"

func TestIsWowheadURL(t *testing.T) {
	cases := map[string]bool{
		"https://www.wowhead.com/news/foo-123":      true,
		"https://nether.wowhead.com/tooltip/item/1": true,
		"https://wowhead.com/news":                  true,
		"http://www.wowhead.com/news":               false,
		"https://wowhead.com.evil.example/news":     false,
		"https://evilwowhead.com/news":              false,
		"https://user@www.wowhead.com/news":         false,
		"file:///etc/passwd":                        false,
		"-a Calculator":                             false,
		"C:\\Windows\\System32\\calc.exe":           false,
		"http://127.0.0.1:8080/":                    false,
	}
	for in, want := range cases {
		if got := IsWowheadURL(in); got != want {
			t.Errorf("IsWowheadURL(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestCleanStripsTerminalControls(t *testing.T) {
	in := "hi\x1b]52;c;ZXZpbA==\x07there\x1b[2J\u009b31m\u202eevil\nline\ttab\r"
	want := "hi]52;c;ZXZpbA==there[2J31mevil\nline\ttab"
	if got := clean(in); got != want {
		t.Errorf("clean() = %q, want %q", got, want)
	}
	if got := clean("plain ünïcode ✓"); got != "plain ünïcode ✓" {
		t.Errorf("clean() changed safe text: %q", got)
	}
}

func TestParseCommentsSanitizes(t *testing.T) {
	h := `var lv_newsComments = [{"id":1,"user":"bad\u001b[31m","body":"x\u001b]0;pwned\u0007y","date":"2026-11-25T17:20:45-06:00","rating":3,"deleted":0,"sticky":0,"replies":[{"id":2,"username":"r","body":"z","creationdate":"2026-11-25T18:00:00-06:00","rating":-1}]}];`
	cs := parseComments(h)
	if len(cs) != 1 || len(cs[0].Replies) != 1 {
		t.Fatalf("got %d comments", len(cs))
	}
	if cs[0].User != "bad[31m" || cs[0].Body != "x]0;pwnedy" {
		t.Errorf("unsanitized comment: %q %q", cs[0].User, cs[0].Body)
	}
	if cs[0].Replies[0].User != "r" || cs[0].Date.IsZero() {
		t.Errorf("reply user/date not parsed: %+v", cs[0])
	}
}

func TestCommentLabelWithThousands(t *testing.T) {
	m := reCommentLabel.FindStringSubmatch(`data-show-label="Show 1,234 Comments"`)
	if m == nil || m[1] != "1,234" {
		t.Fatalf("label not matched: %v", m)
	}
}

func TestUnquoteJS(t *testing.T) {
	got, ok := unquoteJS(`"a\"b\nc\u2019d\/e\ud83d\ude00\x41" trailing`)
	if !ok || got != "a\"b\nc\u2019d/e\U0001F600A" {
		t.Errorf("unquoteJS = %q, %v", got, ok)
	}
	if _, ok := unquoteJS(`"unterminated`); ok {
		t.Error("unterminated string should fail")
	}
}

func TestNewsURL(t *testing.T) {
	if got := NewsURL([]int{1, 2, 3}, 2); got != "https://www.wowhead.com/news?type=1,2,3&page=2" {
		t.Errorf("NewsURL = %q", got)
	}
	if got := NewsURL(nil, 1); got != "https://www.wowhead.com/news" {
		t.Errorf("NewsURL = %q", got)
	}
}
