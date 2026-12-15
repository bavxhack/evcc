package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/evcc-io/evcc/util/auth"
	"github.com/stretchr/testify/require"
)

type siteKeyAuth struct{ auth.Auth }

func (siteKeyAuth) ValidateApiKey(key string) bool { return key == "fixture-key" }

func TestSiteAccess(t *testing.T) {
	srv := NewHTTPd("", NewSocketHub(), Customization{})
	srv.Router().HandleFunc("/api/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	require.NoError(t, srv.ProtectSite("fixture password", "evcc", siteKeyAuth{}))

	request := func(method, path string, form url.Values, cookie *http.Cookie, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.Header.Set("Accept-Language", "de")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		w := httptest.NewRecorder()
		srv.Router().ServeHTTP(w, r)
		return w
	}

	root := request(http.MethodGet, "/", nil, nil, "")
	require.Equal(t, http.StatusSeeOther, root.Code)
	require.Equal(t, "./login", root.Header().Get("Location"))
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/ws", nil, nil, "").Code)
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/api/test", nil, nil, "").Code)
	require.Equal(t, http.StatusNoContent, request(http.MethodGet, "/api/test", nil, nil, "fixture-key").Code)
	require.Equal(t, http.StatusSeeOther, request(http.MethodGet, "/", nil, nil, "fixture-key").Code)
	require.Equal(t, http.StatusNoContent, request(http.MethodGet, "/healthz", nil, nil, "").Code)

	page := request(http.MethodGet, "/login", nil, nil, "")
	require.Equal(t, http.StatusOK, page.Code)
	require.Contains(t, page.Body.String(), "Passwort")
	require.Contains(t, page.Body.String(), `name="password"`)
	require.NotContains(t, page.Body.String(), `name="username"`)

	wrong := request(http.MethodPost, "/login", url.Values{"password": {"wrong"}}, nil, "")
	require.Equal(t, http.StatusUnauthorized, wrong.Code)
	require.Empty(t, wrong.Result().Cookies())

	login := request(http.MethodPost, "https://evcc.test/login", url.Values{"password": {"fixture password"}}, nil, "")
	require.Equal(t, http.StatusSeeOther, login.Code)
	require.Equal(t, "./", login.Header().Get("Location"))
	cookies := login.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, siteCookieName, cookies[0].Name)
	require.True(t, cookies[0].HttpOnly)
	require.True(t, cookies[0].Secure)
	require.Equal(t, http.StatusNoContent, request(http.MethodGet, "/api/test", nil, cookies[0], "").Code)
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/api/test", nil,
		&http.Cookie{Name: authCookieName, Value: cookies[0].Value}, "").Code)

	logout := request(http.MethodPost, "/login", url.Values{"logout": {"1"}}, cookies[0], "")
	require.Equal(t, http.StatusSeeOther, logout.Code)
	require.Equal(t, -1, logout.Result().Cookies()[0].MaxAge)
}

func TestSiteAccessDisabled(t *testing.T) {
	srv := NewHTTPd("", NewSocketHub(), Customization{})
	srv.Router().HandleFunc("/api/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	require.NoError(t, srv.ProtectSite("", "", nil))

	got := httptest.NewRecorder()
	srv.Router().ServeHTTP(got, httptest.NewRequest(http.MethodGet, "/api/test", nil))
	require.Equal(t, http.StatusNoContent, got.Code)

	require.Error(t, srv.ProtectSite(strings.Repeat("x", 73), "", nil))
}
