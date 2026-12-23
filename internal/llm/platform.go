package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Platform asks a review platform for the answer. The platform chooses the
// model and adds its own standards to the instructions.
type Platform struct {
	url          string
	clientID     string
	clientSecret string
	http         *Client
}

func NewPlatform(origin, clientID, clientSecret string) *Platform {
	client := NewClient(origin, "", "")
	// Access answers a refused token with a redirect to its login page. Following
	// it would send the token's headers to another host.
	client.http.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Platform{
		url:          strings.TrimSuffix(origin, "/") + "/api/review",
		clientID:     clientID,
		clientSecret: clientSecret,
		http:         client,
	}
}

// Review returns the answer and the model that gave it.
func (p *Platform) Review(ctx context.Context, system, prompt string) (text, model string, err error) {
	payload, err := json.Marshal(map[string]string{"system": system, "prompt": prompt})
	if err != nil {
		return "", "", fmt.Errorf("marshaling request: %w", err)
	}
	body, err := p.http.post(ctx, p.url, payload, map[string]string{
		"CF-Access-Client-Id":     p.clientID,
		"CF-Access-Client-Secret": p.clientSecret,
	})
	if err != nil {
		return "", "", fmt.Errorf("%w (a 302 or 403 means that Access does not admit this service token)", err)
	}
	var out struct {
		Text  string `json:"text"`
		Model string `json:"model"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", "", fmt.Errorf("parsing platform response: %w", err)
	}
	if strings.TrimSpace(out.Text) == "" {
		return "", "", fmt.Errorf("the platform returned an empty review")
	}
	return out.Text, out.Model, nil
}
