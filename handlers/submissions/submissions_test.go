package submissions

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseCurlSplitsQuotedArguments(t *testing.T) {
	command := `curl --url 'https://rentry.co/' \
  -H 'content-type: application/x-www-form-urlencoded' \
  --data-raw 'csrfmiddlewaretoken=$URL&text=url&metadata='`

	got := parseCurl(command)
	want := []string{
		"--url", "https://rentry.co/",
		"-H", "content-type: application/x-www-form-urlencoded",
		"--data-raw", "csrfmiddlewaretoken=$URL&text=url&metadata=",
	}

	if !slices.Equal(got, want) {
		t.Fatalf("parseCurl() = %#v, want %#v", got, want)
	}
}

func TestParseCurlHandlesDoubleQuotesAndBacktickContinuation(t *testing.T) {
	command := "curl \"https://rentry.co/\" `\n  -H \"x: y\" -b 'a=1'"

	got := parseCurl(command)
	want := []string{"https://rentry.co/", "-H", "x: y", "-b", "a=1"}

	if !slices.Equal(got, want) {
		t.Fatalf("parseCurl() = %#v, want %#v", got, want)
	}
}

func TestParseCurlDropsTheCurlProgram(t *testing.T) {
	if got := parseCurl(`curl.exe --url https://example.com`); !slices.Equal(got, []string{"--url", "https://example.com"}) {
		t.Fatalf("parseCurl() = %#v", got)
	}
}

func TestRunCurlRejectsFileOptions(t *testing.T) {
	for _, command := range []string{
		`curl -o /tmp/out.txt --url https://example.com`,
		`curl --output dev/null --url https://example.com`,
		`curl -T secret.txt https://example.com`,
	} {
		if _, _, err := runCurl(t.Context(), command, "https://example.com"); err == nil {
			t.Fatalf("runCurl(%q) allowed a file option", command)
		}
	}
}

func TestIsErrorPageDetectsRentryErrorPage(t *testing.T) {
	body := `<!DOCTYPE html><html class="dark-mode"><head><meta charset="utf-8"><title>Error</title>`

	if !isErrorPage(body) {
		t.Fatal("isErrorPage() missed an error page")
	}
	if isErrorPage(`<html><head><title>Rentry.co - Markdown Paste</title><body>ok`) {
		t.Fatal("isErrorPage() flagged a successful page")
	}
}

func TestPlainTextExtractsTheTitle(t *testing.T) {
	got := plainText(`<html><head><title>Error</title></head><body>ignored</body></html>`)

	if got != "Error" {
		t.Fatalf("plainText() = %q, want %q", got, "Error")
	}
}

func TestIsErrorPageIgnoresCSRFWordingOnSuccess(t *testing.T) {
	body := `<html><head><title>Rentry.co - Markdown Paste</title></head><body><form><input name="csrfmiddlewaretoken" value="abc"></form></body></html>`

	if isErrorPage(body) {
		t.Fatal("isErrorPage() flagged a successful page that mentions csrf")
	}
}

func TestUpsertFormParamReplacesAndAdds(t *testing.T) {
	got := upsertFormParam("text=$URL&metadata=", "text", "https://example.com")
	want := "text=https://example.com&metadata="

	if got != want {
		t.Fatalf("upsertFormParam() = %q, want %q", got, want)
	}

	got = upsertFormParam("text=$URL", "csrfmiddlewaretoken", "abc")
	if !strings.Contains(got, "csrfmiddlewaretoken=abc") {
		t.Fatalf("upsertFormParam() = %q, want it to contain csrfmiddlewaretoken=abc", got)
	}
}

func TestUpsertCookieParamReplacesAndAdds(t *testing.T) {
	got := upsertCookieParam("csrftoken=old; sessionid=x", "csrftoken", "new")
	want := "csrftoken=new; sessionid=x"

	if got != want {
		t.Fatalf("upsertCookieParam() = %q, want %q", got, want)
	}
}

func TestTargetURLFindsTheFirstHTTPURL(t *testing.T) {
	got, ok := targetURL([]string{"-H", "x: y", "https://rentry.co/", "-b", "a=1"})
	if !ok || got != "https://rentry.co/" {
		t.Fatalf("targetURL() = %q, %v", got, ok)
	}
	if _, ok := targetURL([]string{"-s", "--data", "x=1"}); ok {
		t.Fatal("targetURL() found a URL when none existed")
	}
}

func TestAsciiSafeMapsPunctuation(t *testing.T) {
	if got := asciiSafe("a → b · c … d"); got != "a -> b - c ... d" {
		t.Fatalf("asciiSafe() = %q", got)
	}
	if got := asciiSafe("judul → dengan panah"); strings.Contains(got, "→") || !utf8.ValidString(got) {
		t.Fatalf("asciiSafe() = %q is not ASCII or invalid", got)
	}
}

func TestTruncateDoesNotSplitUTF8(t *testing.T) {
	arrow := "judul → dengan panah"
	got := truncate(arrow, 8)

	if !utf8.ValidString(got) {
		t.Fatalf("truncate() = %q is not valid UTF-8", got)
	}
	if !strings.HasSuffix(got, "...") {
		t.Fatalf("truncate() = %q should end with an ellipsis", got)
	}
	if strings.Contains(got, "→") && utf8.RuneCountInString(got) > 8 {
		t.Fatalf("truncate() = %q exceeds the rune budget", got)
	}
}

func TestExplainGivesActionableReasons(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		err     error
		wantSub string
	}{
		{"forbidden", http.StatusForbidden, "", nil, "403/401"},
		{"rate limited", http.StatusTooManyRequests, "", nil, "rate limit"},
		{"server error", http.StatusInternalServerError, "", nil, "5xx"},
		{"csrf page", http.StatusOK, `<title>Error</title><p>CSRF token missing</p>`, nil, "CSRF"},
		{"timeout", 0, "", context.DeadlineExceeded, "60 detik"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := explain(tc.status, tc.body, tc.err)
			if !strings.Contains(got, tc.wantSub) {
				t.Fatalf("explain() = %q, want it to contain %q", got, tc.wantSub)
			}
		})
	}
}

func TestReplaceURLFillsEveryPlaceholder(t *testing.T) {
	got := replaceURL([]string{"--data-raw", "csrf=$URL&text=$URL"}, "https://example.com/a?b=1")
	want := []string{"--data-raw", "csrf=https://example.com/a?b=1&text=https://example.com/a?b=1"}

	if !slices.Equal(got, want) {
		t.Fatalf("replaceURL() = %#v, want %#v", got, want)
	}
}
