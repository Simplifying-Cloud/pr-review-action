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
