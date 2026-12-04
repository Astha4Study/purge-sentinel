package feature_test

import (
	"strings"
	"testing"

	"app/tests"
)

func TestSubmissionsRequireACurlCommandAndLink(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/submissions", map[string]any{"url": "https://example.com"}).AssertUnprocessable().
		AssertInvalid("curl")
}

func TestSubmissionsRejectSingleLinksOver140Characters(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/submissions", map[string]any{
		"curl":   "curl --url https://example.com",
		"url":    "https://example.com/" + strings.Repeat("a", 140),
		"single": true,
	}).AssertUnprocessable().
		AssertJSONPath("output", "Link maksimal 140 karakter untuk kiriman satu link.")
}
