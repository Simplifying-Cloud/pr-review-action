package llm

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, status int, body string, check func(*http.Request, string)) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ := io.ReadAll(r.Body)
		if check != nil {
			check(r, string(got))
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestCompleteRejectsUnfinishedReviews(t *testing.T) {
	cases := map[string]string{
		"used all":     `{"choices":[{"message":{"content":""},"finish_reason":"length"}]}`,
		"empty review": `{"choices":[{"message":{"content":" "},"finish_reason":"stop"}]}`,
	}
	for want, body := range cases {
		c := NewClient(serve(t, 200, body, nil), "", "m")
		if _, err := c.Complete(context.Background(), nil, 10); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want one containing %q", err, want)
		}
	}
}

func TestPlatformReview(t *testing.T) {
	url := serve(t, 200, `{"text":"{}","model":"p/m"}`, func(r *http.Request, body string) {
		if r.URL.Path != "/api/review" || r.Header.Get("CF-Access-Client-Id") != "id" || r.Header.Get("CF-Access-Client-Secret") != "secret" {
			t.Errorf("unexpected request %s %v", r.URL.Path, r.Header)
		}
		if body != `{"prompt":"P","system":"S"}` {
			t.Errorf("body = %s", body)
		}
	})
	text, model, err := NewPlatform(url+"/", "id", "secret").Review(context.Background(), "S", "P")
	if err != nil || text != "{}" || model != "p/m" {
		t.Errorf("got %q %q %v", text, model, err)
	}

	other := serve(t, 200, "<html>Sign in</html>", func(*http.Request, string) { t.Error("followed the login redirect") })
	login := httptest.NewServer(http.RedirectHandler(other, http.StatusFound))
	defer login.Close()
	if _, _, err := NewPlatform(login.URL, "id", "bad").Review(context.Background(), "S", "P"); err == nil || !strings.Contains(err.Error(), "Access") {
		t.Errorf("redirect error = %v", err)
	}
}
