package scmclients_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jenkins-x/lighthouse/pkg/scmclients"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFileBrowsersGetURLAuthenticatesToGitServer(t *testing.T) {
	t.Setenv("GIT_KIND", "")
	t.Setenv("GIT_SERVER", "")
	t.Setenv("GIT_USER", "")
	t.Setenv("GIT_TOKEN", "abc")

	var user, password string
	var ok bool
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		user, password, ok = r.BasicAuth()
	}))
	t.Cleanup(server.Close)
	cs := newClientSet(t, configGetter("fake", server.URL, "bot"), scmclients.Options{})

	_, err := cs.FileBrowsers.GetURL(server.URL + "/org/repo/raw/main/pipeline.yaml")
	require.NoError(t, err)

	assert.True(t, ok, "expected basic auth")
	assert.Equal(t, "bot", user)
	assert.Equal(t, "abc", password)
}
