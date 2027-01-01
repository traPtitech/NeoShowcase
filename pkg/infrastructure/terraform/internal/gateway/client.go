package gateway

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"strings"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/infrastructure/grpc/pb/pbconnect"
)

func NewClient(options Options) (pbconnect.APIServiceClient, error) {
	endpoint, err := normalizeEndpoint(options.Endpoint)
	if err != nil {
		return nil, err
	}
	sessionCookie := strings.TrimSpace(options.SessionCookie)
	if sessionCookie == "" {
		return nil, oops.New("session cookie must not be empty")
	}
	if strings.ContainsAny(sessionCookie, "\r\n") {
		return nil, oops.New("session cookie contains invalid characters")
	}

	httpClient := options.HTTPClient
	if httpClient == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.TLSClientConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: options.InsecureSkipVerify, //nolint:gosec // Explicit provider option.
		}
		httpClient = &http.Client{Transport: transport}
	} else if options.InsecureSkipVerify {
		return nil, oops.New("insecure_skip_verify cannot be used with a custom HTTP client")
	}

	httpClient = cloneHTTPClient(httpClient)
	// The transport attaches the session cookie to every request, including redirects.
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	httpClient.Transport = &sessionCookieRoundTripper{
		base:          httpClient.Transport,
		sessionCookie: sessionCookie,
	}

	return pbconnect.NewAPIServiceClient(connect.NewClient(connecthttp.NewTransport(httpClient, endpoint))), nil
}

func normalizeEndpoint(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", oops.New("endpoint must not be empty")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", oops.Wrapf(err, "parse endpoint")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", oops.New("endpoint scheme must be http or https")
	}
	if parsed.Host == "" {
		return "", oops.New("endpoint host must not be empty")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", oops.New("endpoint must not contain a query or fragment")
	}

	parsed.Path = strings.TrimRight(parsed.Path, "/")
	return parsed.String(), nil
}

func cloneHTTPClient(client *http.Client) *http.Client {
	clone := *client
	if clone.Transport == nil {
		clone.Transport = http.DefaultTransport
	}
	return &clone
}

type sessionCookieRoundTripper struct {
	base          http.RoundTripper
	sessionCookie string
}

func (r *sessionCookieRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.Header = request.Header.Clone()
	request.Header.Set("Cookie", r.sessionCookie)
	return r.base.RoundTrip(request)
}
