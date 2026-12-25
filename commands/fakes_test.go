package commands

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"cryptoTelegramBot/repo"
)

// fakeWeb maps a host, or a host and path, to the body it answers with. Anything else fails the test,
// so no test can reach the real websites.
type fakeWeb struct {
	t     *testing.T
	pages map[string]string
}

func (f fakeWeb) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := f.pages[req.URL.Host+req.URL.Path]
	if !ok {
		body, ok = f.pages[req.URL.Host]
	}
	if !ok {
		f.t.Errorf("unexpected request to %s", req.URL)
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}, nil
}

func useFakeWeb(t *testing.T, pages map[string]string) {
	t.Helper()
	original := http.DefaultClient.Transport
	http.DefaultClient.Transport = fakeWeb{t, pages}
	t.Cleanup(func() { http.DefaultClient.Transport = original })
}

// useTempDB runs the test in an empty folder, so the real database is never touched.
func useTempDB(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	repo.Start_db()
	repo.Create_tables()
}
