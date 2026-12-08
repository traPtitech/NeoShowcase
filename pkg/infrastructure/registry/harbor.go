package registry

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/regclient/regclient/types/ref"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain/builder"
)

const maxHarborPushTokenLifetime = time.Hour

var (
	harborHTTPClient = &http.Client{Timeout: 15 * time.Second}
	jwtPattern       = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
)

// HarborPushToken exchanges the registry's robot credentials for a short-lived token
// granting only pull and push to the repository of imageDest.
func HarborPushToken(ctx context.Context, registry builder.RegistryConfig, imageDest string) (string, error) {
	return harborPushToken(ctx, harborHTTPClient, registry, imageDest)
}

func harborPushToken(ctx context.Context, client *http.Client, registry builder.RegistryConfig, imageDest string) (string, error) {
	if registry.Scheme != "https" {
		return "", oops.New("Harbor push authentication requires an HTTPS registry")
	}
	dest, err := ref.New(imageDest)
	if err != nil || dest.Scheme != "reg" || dest.Registry != registry.Addr || dest.Digest != "" || !strings.Contains(dest.Repository, "/") {
		return "", oops.New("Harbor push destination must be a tagged image in a project of the configured registry")
	}

	// Harbor serves this endpoint on the registry origin. Never forward the robot password to a redirect target.
	endpoint := url.URL{Scheme: "https", Host: registry.Addr, Path: "/service/token"}
	endpoint.RawQuery = url.Values{
		"service": {"harbor-registry"},
		"scope":   {"repository:" + dest.Repository + ":pull,push"},
	}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return "", oops.Wrapf(err, "creating Harbor token request")
	}
	req.SetBasicAuth(registry.Username, registry.Password)
	noRedirect := *client
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := noRedirect.Do(req)
	if err != nil {
		return "", oops.Wrapf(err, "requesting Harbor push token")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", oops.Errorf("requesting Harbor push token: HTTP %d", res.StatusCode)
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&result); err != nil {
		return "", oops.New("invalid Harbor push token response")
	}
	if err := validateHarborPushToken(result.Token, dest.Repository, time.Now()); err != nil {
		return "", err
	}
	return result.Token, nil
}

func validateHarborPushToken(token, repository string, now time.Time) error {
	// Harbor's HTTPS endpoint is trusted to issue the token, and the registry verifies its signature.
	// Inspect the claims because Harbor grants every repository action the robot has in the project.
	if !jwtPattern.MatchString(token) {
		return oops.New("invalid Harbor push token")
	}
	parts := strings.Split(token, ".")
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return oops.New("invalid Harbor push token payload")
	}
	var claims struct {
		Expiry int64 `json:"exp"`
		Access []struct {
			Type    string   `json:"type"`
			Name    string   `json:"name"`
			Actions []string `json:"actions"`
		} `json:"access"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return oops.New("invalid Harbor push token claims")
	}
	lifetime := time.Unix(claims.Expiry, 0).Sub(now)
	if lifetime <= 0 || lifetime > maxHarborPushTokenLifetime {
		return oops.New("Harbor push token must expire within one hour")
	}
	if len(claims.Access) != 1 {
		return oops.New("Harbor push token must grant access to the destination repository only")
	}
	access := claims.Access[0]
	if access.Type != "repository" || access.Name != repository || len(access.Actions) != 2 ||
		!slices.Contains(access.Actions, "pull") || !slices.Contains(access.Actions, "push") {
		return oops.New("Harbor push token must grant only pull and push on the destination repository")
	}
	return nil
}
