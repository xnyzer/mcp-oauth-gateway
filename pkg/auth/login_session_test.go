package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/xnyzer/mcp-oauth-gateway/pkg/models"
	"github.com/xnyzer/mcp-oauth-gateway/pkg/repository"
)

// The login page with a session that is already logged in, the signed-in
// view and the navigation bar of the pages after the login (F-034a).

const oidcUserID = "someone@idp.example"

// oidcSession is what an OIDC login leaves behind: authorized, with the
// provider's identity instead of the persisted operator account.
func oidcSession(session sessions.Session) {
	session.Set(SessionKeyAuthorized, true)
	session.Set(SessionKeyUserID, oidcUserID)
}

// newRepo opens a fresh repository that lives as long as the test.
func newRepo(t *testing.T) repository.Repository {
	t.Helper()
	repo, err := repository.NewKVSRepository(filepath.Join(t.TempDir(), "test.db"), "test")
	require.NoError(t, err)
	t.Cleanup(func() { repo.Close() })
	return repo
}

// newPresetSessionServer serves the auth routes of cfg to a browser whose
// session preset writes before every request — a browser that is already
// logged in, without running a login.
func newPresetSessionServer(t *testing.T, cfg Config, preset func(sessions.Session)) *httptest.Server {
	t.Helper()
	authRouter, err := NewAuthRouter(cfg)
	require.NoError(t, err)

	router := gin.New()
	secret := sha256.Sum256([]byte("login_session_test_secret"))
	router.Use(sessions.Sessions("test_session", cookie.NewStore(secret[:])))
	router.Use(func(c *gin.Context) {
		session := sessions.Default(c)
		preset(session)
		require.NoError(t, session.Save())
		c.Next()
	})
	authRouter.SetupRoutes(router)

	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	return server
}

// storeConfig is the production shape of the auth surface: a user store and
// an inventory, password login on.
func storeConfig(repo repository.Repository) Config {
	return Config{
		PasswordHashes: []string{"dummy"},
		Users:          repo,
		Clients:        repo,
		ExternalURL:    testExternalURL,
	}
}

// getPage GETs rawURL without following redirects.
func getPage(t *testing.T, client *http.Client, rawURL string) (*http.Response, string) {
	t.Helper()
	resp, err := client.Get(rawURL)
	require.NoError(t, err)
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	require.NoError(t, err)
	return resp, string(body)
}

// navEntry is one link of the navigation bar.
type navEntry struct {
	Text    string
	Href    string
	Current bool
}

var (
	navRE     = regexp.MustCompile(`(?s)<nav class="session-nav"[^>]*>(.*?)</nav>`)
	navLinkRE = regexp.MustCompile(`<a href="([^"]+)"( aria-current="page")?>([^<]+)</a>`)
)

// navEntries returns the links of the page's one navigation bar, in order.
// It reads the bar itself, so a link elsewhere on the page cannot satisfy it.
func navEntries(t *testing.T, page string) []navEntry {
	t.Helper()
	bars := navRE.FindAllStringSubmatch(page, -1)
	require.Len(t, bars, 1, "the page must carry exactly one navigation bar: %s", page)
	var entries []navEntry
	for _, link := range navLinkRE.FindAllStringSubmatch(bars[0][1], -1) {
		entries = append(entries, navEntry{Text: link[3], Href: link[1], Current: link[2] != ""})
	}
	return entries
}

// requireSignedInView asserts the signed-in view: no login form, no provider
// buttons, and a bar that offers nothing but the log-out link.
func requireSignedInView(t *testing.T, resp *http.Response, page string) {
	t.Helper()
	require.Equal(t, http.StatusOK, resp.StatusCode, page)
	require.Empty(t, resp.Header.Get("Location"))
	require.Contains(t, page, "<h1>You are signed in</h1>")
	require.NotContains(t, page, `name="password"`, "no password form")
	require.NotContains(t, page, `class="provider-button`, "no provider buttons")
	require.Equal(t, []navEntry{{Text: "Log out", Href: LogoutEndpoint}}, navEntries(t, page))
}

func TestLoginPageSendsTheOperatorToSettings(t *testing.T) {
	server, _ := newWebAuthnTestServer(t)

	resp, _ := getPage(t, loggedInOperator(t, server), server.URL+LoginEndpoint)

	require.Equal(t, http.StatusFound, resp.StatusCode)
	require.Equal(t, SettingsEndpoint, resp.Header.Get("Location"))
}

func TestLoginPageShowsOtherSessionsTheSignedInView(t *testing.T) {
	t.Run("no operator account yet", func(t *testing.T) {
		server := newPresetSessionServer(t, storeConfig(newRepo(t)), oidcSession)
		resp, page := getPage(t, newTestClient(t), server.URL+LoginEndpoint)
		requireSignedInView(t, resp, page)
	})

	t.Run("operator account exists", func(t *testing.T) {
		repo := newRepo(t)
		require.NoError(t, repo.CreateUser(t.Context(), &models.User{
			ID: "operator-id", Username: defaultUsername, CreatedAt: time.Now().UTC(),
		}))
		server := newPresetSessionServer(t, storeConfig(repo), oidcSession)
		resp, page := getPage(t, newTestClient(t), server.URL+LoginEndpoint)
		requireSignedInView(t, resp, page)
	})
}

// A session whose user is no longer the persisted account (the store was
// reset) is not the operator: it gets the signed-in view, not the settings
// page's 403 (EC-1).
func TestLoginPageTreatsAStaleSessionAsNotTheOperator(t *testing.T) {
	repo := newRepo(t)
	require.NoError(t, repo.CreateUser(t.Context(), &models.User{
		ID: "current-operator-id", Username: defaultUsername, CreatedAt: time.Now().UTC(),
	}))
	server := newPresetSessionServer(t, storeConfig(repo), func(session sessions.Session) {
		session.Set(SessionKeyAuthorized, true)
		session.Set(SessionKeyUserID, "operator-id-before-the-reset")
	})

	resp, page := getPage(t, newTestClient(t), server.URL+LoginEndpoint)

	requireSignedInView(t, resp, page)
}

// failingUsers answers every read of the operator account with an error.
type failingUsers struct {
	repository.UserStorage
}

func (failingUsers) GetUser(context.Context) (*models.User, error) {
	return nil, errors.New("store unavailable")
}

// When the account cannot be read, the page cannot tell the operator from
// anyone else, so it guesses neither answer (EC-2, §6).
func TestLoginPageFailsClosedWhenTheAccountCannotBeRead(t *testing.T) {
	repo := newRepo(t)
	cfg := storeConfig(repo)
	cfg.Users = failingUsers{repo}
	server := newPresetSessionServer(t, cfg, oidcSession)

	resp, page := getPage(t, newTestClient(t), server.URL+LoginEndpoint)

	require.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	require.Empty(t, resp.Header.Get("Location"), "no redirect")
	require.NotContains(t, page, `name="password"`, "no form")
	require.NotContains(t, page, "You are signed in")
	require.NotContains(t, page, "store unavailable", "the cause stays in the log (§6)")
}

// With a sole OIDC provider, no password and automatic selection on, the login
// page redirects to the provider — unless the session is already logged in:
// redirecting it again would start the next login, a loop (EC-4).
func TestLoginPageBreaksTheLoopThroughASoleProvider(t *testing.T) {
	ctrl := gomock.NewController(t)
	provider := NewMockProvider(ctrl)
	provider.EXPECT().Name().Return("test").AnyTimes()
	provider.EXPECT().Type().Return("test").AnyTimes()
	provider.EXPECT().AuthURL().Return("/.auth/test").AnyTimes()
	provider.EXPECT().RedirectURL().Return("/.auth/test/callback").AnyTimes()
	cfg := Config{Providers: []Provider{provider}}

	t.Run("logged in", func(t *testing.T) {
		server := newPresetSessionServer(t, cfg, oidcSession)
		resp, page := getPage(t, newTestClient(t), server.URL+LoginEndpoint)
		requireSignedInView(t, resp, page)
	})

	t.Run("not logged in", func(t *testing.T) {
		server := newPresetSessionServer(t, cfg, func(sessions.Session) {})
		resp, _ := getPage(t, newTestClient(t), server.URL+LoginEndpoint)
		require.Equal(t, http.StatusFound, resp.StatusCode)
		require.Equal(t, "/.auth/test", resp.Header.Get("Location"))
	})
}

// Only the boolean true marks a completed login; a session flag of any other
// value leaves the login page as it was (EC-6).
func TestLoginPageTreatsANonTrueFlagAsLoggedOut(t *testing.T) {
	for name, flag := range map[string]any{
		"false":          false,
		"string true":    "true",
		"no flag at all": nil,
	} {
		t.Run(name, func(t *testing.T) {
			server := newPresetSessionServer(t, storeConfig(newRepo(t)), func(session sessions.Session) {
				if flag != nil {
					session.Set(SessionKeyAuthorized, flag)
				}
				session.Set(SessionKeyUserID, oidcUserID)
			})

			resp, page := getPage(t, newTestClient(t), server.URL+LoginEndpoint)

			require.Equal(t, http.StatusOK, resp.StatusCode)
			require.Contains(t, page, `name="password"`, "the login form")
			require.NotContains(t, page, "You are signed in")
		})
	}
}

// RequireAuth answers a flag that is present but not true with 401 — a flag of
// another type too, which it used to assert to bool and panic on (§6).
func TestRequireAuthRefusesANonTrueFlag(t *testing.T) {
	for name, flag := range map[string]any{
		"false":       false,
		"string true": "true",
	} {
		t.Run(name, func(t *testing.T) {
			server := newPresetSessionServer(t, storeConfig(newRepo(t)), func(session sessions.Session) {
				session.Set(SessionKeyAuthorized, flag)
			})

			resp, _ := getPage(t, newTestClient(t), server.URL+SettingsEndpoint)

			require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		})
	}
}

func TestSettingsPageCarriesTheNavigationBar(t *testing.T) {
	server, _ := newWebAuthnTestServer(t)
	client := loggedInOperator(t, server)

	resp, page := getPage(t, client, server.URL+SettingsEndpoint)

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, []navEntry{
		{Text: "Settings", Href: SettingsEndpoint, Current: true},
		{Text: "Log out", Href: LogoutEndpoint},
	}, navEntries(t, page))
	require.Equal(t, 1, strings.Count(page, `href="`+LogoutEndpoint+`"`),
		"log-out has one place: the bar, not a second link in the footer")

	// Following "Log out" ends the session: the settings page asks for the
	// login again.
	logoutResp, _ := getPage(t, client, server.URL+LogoutEndpoint)
	require.Equal(t, http.StatusFound, logoutResp.StatusCode)
	afterResp, _ := getPage(t, client, server.URL+SettingsEndpoint)
	require.Equal(t, http.StatusFound, afterResp.StatusCode)
	require.Equal(t, LoginEndpoint, afterResp.Header.Get("Location"))
}
