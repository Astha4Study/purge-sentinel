package submissions

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const singleLinkLimit = 140

type StoreSubmission struct {
	Curl   string `json:"curl"`
	URL    string `json:"url"`
	Single bool   `json:"single"`
}

func (f *StoreSubmission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Curl, rule.Required),
		rule.Field(&f.URL, rule.Required),
	)
}

type Result struct {
	OK     bool   `json:"ok"`
	Output string `json:"output"`
	Note   string `json:"note"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreSubmission]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Single && utf8.RuneCountInString(form.URL) > singleLinkLimit {
		return web.JSON(Result{Output: "Link maksimal 140 karakter untuk kiriman satu link."}).
			WithStatus(http.StatusUnprocessableEntity)
	}

	ctx, cancel := context.WithTimeout(r, 60*time.Second)
	defer cancel()

	status, body, err := runCurl(ctx, form.Curl, form.URL)
	if err != nil {
		return web.JSON(Result{
			Output: asciiSafe(strings.TrimSpace(err.Error() + " " + body)),
			Note:   asciiSafe(explain(status, body, err)),
		}).WithStatus(http.StatusBadGateway)
	}

	if status < 200 || status > 399 {
		return web.JSON(Result{Output: asciiSafe(summarize(status, body)), Note: asciiSafe(explain(status, body, nil))}).
			WithStatus(http.StatusBadGateway)
	}

	// Many sites answer a rejected submission with 200 and an error page, so the
	// status alone cannot be trusted.
	if isErrorPage(body) {
		return web.JSON(Result{
			Output: asciiSafe(fmt.Sprintf("HTTP %d - ditolak server: %s", status, plainText(body))),
			Note:   asciiSafe(explain(status, body, nil)),
		}).WithStatus(http.StatusBadGateway)
	}

	return web.JSON(Result{OK: true, Output: asciiSafe(summarize(status, body))})
}

// blockedOptions stop a pasted curl command from reading or writing files on
// the server, which would turn this endpoint into a file read/write primitive.
var blockedOptions = map[string]bool{
	"-o": true, "--output": true, "-O": true, "--remote-name": true,
	"-K": true, "--config": true, "-T": true, "--upload-file": true,
	"-D": true, "--dump-header": true, "-c": true, "--cookie-jar": true,
	"--trace": true, "--trace-ascii": true, "--stderr": true,
}

const statusMarker = "\n@@STATUS@@"

func runCurl(ctx context.Context, command, url string) (int, string, error) {
	args := replaceURL(parseCurl(command), url)

	// Django-style sites (like rentry) reject a POST when the csrfmiddlewaretoken
	// in the body does not match the csrftoken cookie. Refresh both from the
	// site first so an anonymous post works without manual token copy-paste.
	if target, ok := targetURL(args); ok {
		args = autoRefreshCSRF(ctx, target, args)
	}

	for _, arg := range args {
		name, _, _ := strings.Cut(arg, "=")
		if blockedOptions[name] {
			return 0, "", fmt.Errorf("opsi curl %s tidak diizinkan", name)
		}
	}

	// Only the web protocols: file://, ftp:// and the like would let curl read
	// local files or reach internal services.
	args = append(
		[]string{"-sS", "-w", statusMarker + "%{http_code}", "--max-time", "60", "--proto", "=http,https"},
		args...,
	)
	out, err := exec.CommandContext(ctx, "curl", args...).CombinedOutput()
	if err != nil {
		return 0, truncate(strings.TrimSpace(string(out)), 2000), err
	}

	body, code, found := strings.Cut(string(out), statusMarker)
	if !found {
		return 0, "", fmt.Errorf("respons curl tidak lengkap")
	}
	status, _ := strconv.Atoi(strings.TrimSpace(code))

	return status, truncate(strings.TrimSpace(body), 2000), nil
}

// targetURL returns the first http(s) URL in the parsed arguments.
func targetURL(args []string) (string, bool) {
	for _, arg := range args {
		if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
			return arg, true
		}
	}

	return "", false
}

// autoRefreshCSRF fetches the target page, extracts the csrftoken cookie and
// the csrfmiddlewaretoken field, and rewrites the curl arguments so the POST
// carries a matching pair.
func autoRefreshCSRF(ctx context.Context, target string, args []string) []string {
	csrf := fetchCSRF(ctx, target)
	if csrf == "" {
		return args
	}

	return replaceFormField(replaceCookie(args, "csrftoken", csrf), "csrfmiddlewaretoken", csrf)
}

// fetchCSRF loads the target page and returns both the csrftoken cookie value
// and the page's csrfmiddlewaretoken (they are equal on Django sites).
func fetchCSRF(ctx context.Context, target string) string {
	out, err := exec.CommandContext(ctx, "curl", "-sSL", "--max-time", "20", target).CombinedOutput()
	if err != nil {
		return ""
	}

	body := string(out)
	token := ""
	if _, rest, ok := strings.Cut(body, `name="csrfmiddlewaretoken"`); ok {
		if _, val, found := strings.Cut(rest, `value="`); found {
			token, _, _ = strings.Cut(val, `"`)
		}
	}
	if token == "" {
		if _, rest, ok := strings.Cut(body, `name='csrfmiddlewaretoken'`); ok {
			if _, val, found := strings.Cut(rest, `value='`); found {
				token, _, _ = strings.Cut(val, `'`)
			}
		}
	}

	return token
}

// replaceCookie swaps a -b/--cookie value, keeping the cookie jar's other values.
// When the curl command carries no cookie jar at all, it inserts one.
func replaceCookie(args []string, name, value string) []string {
	for i, arg := range args {
		if arg == "-b" || arg == "--cookie" {
			if i+1 < len(args) {
				args[i+1] = upsertCookieParam(args[i+1], name, value)
			}
			return args
		}
		if strings.HasPrefix(arg, name+"=") {
			args[i] = name + "=" + value
			return args
		}
	}

	return append([]string{"-b", name + "=" + value}, args...)
}

// upsertCookieParam replaces one cookie value inside a "k1=v1; k2=v2" string.
func upsertCookieParam(cookie, name, value string) string {
	parts := strings.Split(cookie, ";")
	changed := false
	for i, part := range parts {
		if k, _, ok := strings.Cut(strings.TrimSpace(part), "="); ok && k == name {
			parts[i] = name + "=" + value
			changed = true
		} else {
			parts[i] = strings.TrimSpace(part)
		}
	}
	if !changed {
		parts = append(parts, name+"="+value)
	}

	return strings.Join(parts, "; ")
}

// replaceFormField sets a key inside the URL-encoded body.
func replaceFormField(args []string, name, value string) []string {
	for i, arg := range args {
		if arg == "--data-raw" || arg == "-d" || arg == "--data" {
			if i+1 < len(args) {
				args[i+1] = upsertFormParam(args[i+1], name, value)
			}
		} else if strings.HasPrefix(arg, name+"=") || strings.Contains(arg, "&"+name+"=") {
			args[i] = upsertFormParam(arg, name, value)
		}
	}

	return args
}

// upsertFormParam replaces or adds a form field in a "a=1&b=2" string.
func upsertFormParam(form, name, value string) string {
	parts := strings.Split(form, "&")
	changed := false
	for i, part := range parts {
		if k, _, ok := strings.Cut(part, "="); ok && k == name {
			parts[i] = name + "=" + value
			changed = true
		}
	}
	if !changed {
		parts = append(parts, name+"="+value)
	}

	return strings.Join(parts, "&")
}

// isErrorPage catches the common "rejected but 200 OK" pattern, like Rentry's
// <title>Error</title> page, so a failed submission is not reported as success.
func isErrorPage(body string) bool {
	title := strings.ToLower(titleOf(body))

	return strings.Contains(title, "error") || strings.Contains(title, "forbidden")
}

// titleOf returns the page's <title>, or "" when it has none.
func titleOf(body string) string {
	lower := strings.ToLower(body)
	_, rest, ok := strings.Cut(lower, "<title>")
	if !ok {
		return ""
	}
	title, _, _ := strings.Cut(rest, "</title>")

	return strings.TrimSpace(title)
}

// title text keeps its original casing, so read it from the untouched body.
func displayTitle(body string) string {
	lower := strings.ToLower(body)
	start := strings.Index(lower, "<title>")
	if start < 0 {
		return ""
	}
	start += len("<title>")
	end := strings.Index(lower[start:], "</title>")
	if end < 0 {
		return ""
	}

	return strings.TrimSpace(body[start : start+end])
}

// plainText turns a small HTML error page into one readable log line.
func plainText(body string) string {
	if title := displayTitle(body); title != "" {
		return truncate(title, 200)
	}

	return truncate(collapseSpaces(stripTags(body)), 200)
}

// summarize keeps successful output short: the status plus the page title.
func summarize(status int, body string) string {
	if text := plainText(body); text != "" {
		return fmt.Sprintf("HTTP %d - %s", status, text)
	}

	return fmt.Sprintf("HTTP %d", status)
}

// explain reads a failure and returns a short Indonesian sentence the user can
// act on, so a failed submission is never a silent mystery.
func explain(status int, body string, cmdErr error) string {
	body = strings.ToLower(body)

	switch {
	case cmdErr != nil && strings.Contains(cmdErr.Error(), "deadline exceeded"):
		return "Waktu kirim habis (lebih dari 60 detik). Link lambat atau server tidak merespons."
	case cmdErr != nil:
		return "Curl gagal dijalankan. Cek kembali perintah curl yang ditempel."
	case strings.Contains(body, "csrf"):
		return "Token CSRF tidak cocok dengan cookie atau sudah kedaluwarsa. Pastikan csrfmiddlewaretoken sama dengan nilai cookie csrftoken."
	case status == http.StatusForbidden || status == http.StatusUnauthorized:
		return "Ditolak oleh server (403/401). Penyebab umum: token CSRF salah, sesi tidak disertakan, atau Cloudflare memblokir IP server. Login ulang lalu salin ulang curl."
	case status == http.StatusTooManyRequests:
		return "Server membatasi kecepatan (rate limit). Coba jeda yang lebih lama antar kiriman."
	case status == http.StatusNotFound:
		return "Endpoint tidak ditemukan. Cek kembali jalur (path) pada URL curl."
	case status >= 500:
		return "Server situs mengalami galat (5xx). Coba lagi beberapa saat kemudian."
	case isErrorPage(body):
		return "Ditolak server: periksa kembali isi form, cookie, dan token CSRF."
	default:
		return "Terjadi kegagalan yang tidak dikenal. Periksa output respons di atas."
	}
}

func stripTags(s string) string {
	var out strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			out.WriteRune(r)
		}
	}

	return out.String()
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// replaceURL swaps the $URL placeholder in every argument, leaving the rest of
// the pasted command untouched.
func replaceURL(args []string, url string) []string {
	out := make([]string, len(args))
	for i, arg := range args {
		out[i] = strings.ReplaceAll(arg, "$URL", url)
	}

	return out
}

// parseCurl splits a pasted curl command the way a shell would, honouring single
// and double quotes plus backslash and backtick line continuations.
func parseCurl(command string) []string {
	var (
		args    []string
		current strings.Builder
		inArg   bool
	)

	flush := func() {
		if inArg {
			args = append(args, current.String())
			current.Reset()
			inArg = false
		}
	}

	for i := 0; i < len(command); i++ {
		switch c := command[i]; c {
		case ' ', '\t', '\n', '\r':
			flush()
		case '\\', '`':
			if i+1 < len(command) && (command[i+1] == '\n' || command[i+1] == '\r') {
				i++
				continue
			}
			if c == '\\' && i+1 < len(command) {
				i++
			}
			current.WriteByte(command[i])
			inArg = true
		case '\'':
			inArg = true
			for i++; i < len(command) && command[i] != '\''; i++ {
				current.WriteByte(command[i])
			}
		case '"':
			inArg = true
			for i++; i < len(command) && command[i] != '"'; i++ {
				if command[i] == '\\' && i+1 < len(command) {
					i++
				}
				current.WriteByte(command[i])
			}
		default:
			current.WriteByte(c)
			inArg = true
		}
	}
	flush()

	if len(args) > 0 && (args[0] == "curl" || args[0] == "curl.exe") {
		args = args[1:]
	}

	return args
}

// asciiSafe replaces non-ASCII runes so no downstream tool can panic while
// cutting the string at a byte boundary. Common punctuation maps to ASCII;
// everything else becomes "?".
func asciiSafe(s string) string {
	var out strings.Builder
	for _, r := range s {
		switch r {
		case '→':
			out.WriteString("->")
		case '←':
			out.WriteString("<-")
		case '…':
			out.WriteString("...")
		case '·', '•':
			out.WriteString("-")
		case '–', '—':
			out.WriteString("-")
		case '“', '”', '‘', '’', '`':
			out.WriteByte('"')
		case '™', '®', '©':
			out.WriteByte('/')
		default:
			if r < 128 {
				out.WriteRune(r)
			} else {
				out.WriteByte('?')
			}
		}
	}

	return out.String()
}

// truncate cuts s to at most n bytes without splitting a UTF-8 rune. The "..."
// is appended only when bytes were actually removed.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}

	return s[:n] + "..."
}
