package filebrowser

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/jenkins-x/go-scm/scm"
	"github.com/jenkins-x/go-scm/scm/transport"
)

// Option configures FileBrowsers.
type Option func(*FileBrowsers)

// WithServerAuth makes GetURL send basic auth to server only, as the URLs it fetches can come from an untrusted pull request.
func WithServerAuth(server *url.URL, user string, token scm.TokenSource) Option {
	return func(f *FileBrowsers) {
		f.httpClient = &http.Client{
			Transport: &serverOnlyTransport{
				server: server,
				auth: &transport.Auth{
					Source:     token,
					Credential: transport.BasicAuthCredential(user),
				},
			},
		}
	}
}

type serverOnlyTransport struct {
	server *url.URL
	auth   http.RoundTripper
}

func (t *serverOnlyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Scheme == t.server.Scheme && strings.EqualFold(r.URL.Host, t.server.Host) {
		return t.auth.RoundTrip(r)
	}
	return http.DefaultTransport.RoundTrip(r)
}
