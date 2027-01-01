package traq

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Directory struct {
	client   *http.Client
	usersURL string
	token    string
}

func NewDirectory(origin, token string) (*Directory, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.TrimSpace(token) == "" {
		return nil, errors.New("MCP requires an HTTPS traQ origin and a server token")
	}
	return &Directory{client: &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, usersURL: u.JoinPath("api/v3/users").String(), token: strings.TrimSpace(token)}, nil
}

func (d *Directory) ActiveUserID(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "", nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.usersURL+"?name="+url.QueryEscape(name), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+d.token)
	resp, err := d.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("traQ account lookup failed")
	}
	var users []struct {
		ID    string
		Name  string
		State int
		Bot   bool
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&users); err != nil {
		return "", err
	}
	// traQ's name filter also returns suspended and deactivated accounts.
	if len(users) != 1 || users[0].Name != name || users[0].State != 1 || users[0].Bot {
		return "", nil
	}
	return users[0].ID, nil
}
