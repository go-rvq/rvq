package login

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"

	rcron "github.com/robfig/cron/v3"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/account"
	"github.com/go-rvq/rvq/x/i18n"
	"github.com/golang-jwt/jwt/v4"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/text/language"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrPasswordChanged     = errors.New("password changed")
	ErrWrongPassword       = errors.New("wrong password")
	ErrUserLocked          = errors.New("user locked")
	ErrUserGetLocked       = errors.New("user get locked")
	ErrWrongTOTPCode       = errors.New("wrong totp code")
	ErrTOTPCodeHasBeenUsed = errors.New("totp code has been used")
	ErrEmptyPassword       = errors.New("empty password")
	ErrPasswordNotMatch    = errors.New("password not match")
	// ErrPasswordByKey: a request of an access key does not change a
	// password (the keys' protected lines deny the actions; this, the
	// login's own pages and events)
	ErrPasswordByKey = errors.New("an access key does not change a password")
)

type (
	HomeURLFunc func(r *http.Request, user interface{}) string
	HookFunc    func(r *http.Request, user interface{}, extraVals ...interface{}) error
)

type Provider struct {
	Goth goth.Provider
	Key  string
	Text string
	Logo h.HTMLComponent
}

type CookieConfig struct {
	Path     string
	Domain   string
	SameSite http.SameSite
}

type TOTPConfig struct {
	Issuer string
}

type RecaptchaConfig struct {
	SiteKey   string
	SecretKey string
}

type Builder struct {
	secret         string
	providers      []*Provider
	authCookieName string
	// several accounts in a browser (accounts.go): how many (0: the
	// default), and the paths whose /u/N says the account
	maxAccounts           int
	accountPrefixes       []string
	authSecureCookieName  string
	continueUrlCookieName string
	unauthorizedResponder UnauthorizedResponder
	// seconds
	sessionMaxAge int
	// keepSignedInMaxAge is the max age of a session asked to stay signed in
	// (KeepSignedIn); 0: the option is off
	keepSignedInMaxAge int
	cookieConfig       CookieConfig
	totpEnabled        bool
	totpConfig         TOTPConfig
	recaptchaEnabled   bool
	recaptchaConfig    RecaptchaConfig
	// built-in protection used when there is no reCAPTCHA (see challenge.go)
	challengeDisabled  bool
	challengeMinAge    time.Duration
	challengeMaxAge    time.Duration
	challengeStore     *challengeStore
	challengeStoreOnce sync.Once
	// the way past the form protection for whoever operates the server
	// (see secure_key.go)
	secureKeyFile     string
	secureKeyCron     *rcron.Cron
	secureKeyCronMu   sync.Mutex
	warnSecureKeyMode sync.Once
	// basicAuthLockedHook is told an account locked by HTTP Basic
	// (BasicAuthLocked).
	basicAuthLockedHook func(r *http.Request, user any)
	// secureKeyBasicAuth turns the secure key as a login on
	// (SecureKeyBasicAuth).
	secureKeyBasicAuth   func() bool
	autoExtendSession    bool
	maxRetryCount        int
	noForgetPasswordLink bool
	i18nBuilder          *i18n.Builder

	// Common URLs
	homePageURLFunc HomeURLFunc
	loginPageURL    string
	logoutURL       string

	// TOTP URLs
	validateTOTPURL     string
	totpSetupPageURL    string
	totpValidatePageURL string

	// OAuth URLs
	oauthBeginURL            string
	oauthCallbackURL         string
	oauthCallbackCompleteURL string

	// UserPass URLs
	passwordLoginURL string
	// secureKeyLoginURL is the login by the secure key (secure_key_login.go)
	secureKeyLoginURL            string
	resetPasswordURL             string
	resetPasswordPageURL         string
	changePasswordURL            string
	changePasswordPageURL        string
	forgetPasswordPageURL        string
	sendResetPasswordLinkURL     string
	resetPasswordLinkSentPageURL string

	loginPageFunc                 web.PageFunc
	forgetPasswordPageFunc        web.PageFunc
	resetPasswordLinkSentPageFunc web.PageFunc
	resetPasswordPageFunc         web.PageFunc
	changePasswordPageFunc        web.PageFunc
	totpSetupPageFunc             web.PageFunc
	totpValidatePageFunc          web.PageFunc

	beforeSetPasswordHook HookFunc
	passwordValidatorHook HookFunc

	afterLoginHook                        HookFunc
	afterFailedToLoginHook                HookFunc
	afterUserLockedHook                   HookFunc
	afterLogoutHook                       HookFunc
	afterConfirmSendResetPasswordLinkHook HookFunc
	afterResetPasswordHook                HookFunc
	afterChangePasswordHook               HookFunc
	afterExtendSessionHook                HookFunc
	afterTOTPCodeReusedHook               HookFunc
	afterOAuthCompleteHook                HookFunc
	postUserFindHook                      func(user any) (err error)

	db                   *gorm.DB
	userModel            interface{}
	snakePrimaryField    string
	tUser                reflect.Type
	userPassEnabled      bool
	oauthEnabled         bool
	sessionSecureEnabled bool
	// key is provider
	oauthIdentifiers map[string]OAuthIdentifier

	requireForRequest  func(r *http.Request) bool
	initialUserAccount string
	initialPassword    string
	initialUserLogged  bool

	whiteList map[string]any
	// keyAuth authenticates by access keys (KeyAuth)
	keyAuth KeyAuthenticator
}

func (b *Builder) I18nBuilder() *i18n.Builder {
	return b.i18nBuilder
}

func New(i18nB *i18n.Builder) *Builder {
	i18nB.
		RegisterForModule(language.English, I18nLoginKey, Messages_en_US).
		RegisterForModule(language.SimplifiedChinese, I18nLoginKey, Messages_zh_CN).
		RegisterForModule(language.Japanese, I18nLoginKey, Messages_ja_JP).
		RegisterForModule(language.BrazilianPortuguese, I18nLoginKey, Messages_pt_BR)

	r := &Builder{
		i18nBuilder:           i18nB,
		authCookieName:        "auth",
		authSecureCookieName:  "rvq_auth_secure",
		continueUrlCookieName: "rvq_continue_url",

		homePageURLFunc: func(r *http.Request, user interface{}) string {
			return "/"
		},
		loginPageURL: "/auth/login",
		logoutURL:    "/auth/logout",

		validateTOTPURL:     "/auth/2fa/totp/do",
		totpSetupPageURL:    "/auth/2fa/totp/setup",
		totpValidatePageURL: "/auth/2fa/totp/validate",

		oauthBeginURL:            "/auth/begin",
		oauthCallbackURL:         "/auth/callback",
		oauthCallbackCompleteURL: "/auth/callback-complete",

		passwordLoginURL:             "/auth/userpass/login",
		secureKeyLoginURL:            "/auth/secure-key",
		resetPasswordURL:             "/auth/do-reset-password",
		resetPasswordPageURL:         "/auth/reset-password",
		changePasswordURL:            "/auth/do-change-password",
		changePasswordPageURL:        "/auth/change-password",
		forgetPasswordPageURL:        "/auth/forget-password",
		sendResetPasswordLinkURL:     "/auth/send-reset-password-link",
		resetPasswordLinkSentPageURL: "/auth/reset-password-link-sent",

		sessionMaxAge: 60 * 60,
		cookieConfig: CookieConfig{
			Path:     "/",
			Domain:   "",
			SameSite: http.SameSiteStrictMode,
		},
		autoExtendSession: true,
		maxRetryCount:     5,
		totpEnabled:       true,
		totpConfig: TOTPConfig{
			Issuer: "RVQ",
		},
		oauthIdentifiers: make(map[string]OAuthIdentifier),
		requireForRequest: func(r *http.Request) bool {
			return true
		},

		whiteList: map[string]any{},
	}

	vh := r.ViewHelper()
	r.loginPageFunc = defaultLoginPage(vh)
	r.forgetPasswordPageFunc = defaultForgetPasswordPage(vh)
	r.resetPasswordLinkSentPageFunc = defaultResetPasswordLinkSentPage(vh)
	r.resetPasswordPageFunc = defaultResetPasswordPage(vh)
	r.changePasswordPageFunc = defaultChangePasswordPage(vh)
	r.totpSetupPageFunc = defaultTOTPSetupPage(vh)
	r.totpValidatePageFunc = defaultTOTPValidatePage(vh)

	return r
}

func (b *Builder) GetSnakePrimaryField() string {
	return b.snakePrimaryField
}

func (b *Builder) GetProviders() []*Provider {
	return b.providers
}

func (b *Builder) GetAuthSecureCookieName() string {
	return cookieName(b.authSecureCookieName)
}

func (b *Builder) GetContinueUrlCookieName() string {
	return cookieName(b.continueUrlCookieName)
}

// CookieNamespace sets the namespace of the login's cookies (their names
// prefixed with it): two applications on one host — one under the other's
// path — never read each other's. URIPrefix sets one of its own when none
// was set. Of the process: one login a process.
func (b *Builder) CookieNamespace(ns string) *Builder {
	setCookieNamespace(ns)
	return b
}

func (b *Builder) GetTotpEnabled() bool {
	return b.totpEnabled
}

func (b *Builder) GetTotpConfig() TOTPConfig {
	return b.totpConfig
}

func (b *Builder) GetRecaptchaEnabled() bool {
	return b.recaptchaEnabled
}

func (b *Builder) GetRecaptchaConfig() RecaptchaConfig {
	return b.recaptchaConfig
}

func (b *Builder) GetHomePageURLFunc() HomeURLFunc {
	return b.homePageURLFunc
}

func (b *Builder) GetLogoutURL() string {
	return b.logoutURL
}

func (b *Builder) GetLoginPageURL() string {
	return b.loginPageURL
}

func (b *Builder) GetValidateTOTPURL() string {
	return b.validateTOTPURL
}

func (b *Builder) GetTotpSetupPageURL() string {
	return b.totpSetupPageURL
}

func (b *Builder) GetTotpValidatePageURL() string {
	return b.totpValidatePageURL
}

func (b *Builder) GetOauthBeginURL() string {
	return b.oauthBeginURL
}

func (b *Builder) GetOauthCallbackURL() string {
	return b.oauthCallbackURL
}

func (b *Builder) GetOauthCallbackCompleteURL() string {
	return b.oauthCallbackCompleteURL
}

func (b *Builder) GetPasswordLoginURL() string {
	return b.passwordLoginURL
}

func (b *Builder) GetResetPasswordURL() string {
	return b.resetPasswordURL
}

func (b *Builder) GetChangePasswordURL() string {
	return b.changePasswordURL
}

func (b *Builder) GetSendResetPasswordLinkURL() string {
	return b.sendResetPasswordLinkURL
}

func (b *Builder) GetTotpSetupPageFunc() web.PageFunc {
	return b.totpSetupPageFunc
}

func (b *Builder) GetTotpValidatePageFunc() web.PageFunc {
	return b.totpValidatePageFunc
}

func (b *Builder) GetBeforeSetPasswordHook() HookFunc {
	return b.beforeSetPasswordHook
}

func (b *Builder) GetPasswordValidatorHook() HookFunc {
	return b.passwordValidatorHook
}

func (b *Builder) GetAfterLoginHook() HookFunc {
	return b.afterLoginHook
}

func (b *Builder) GetAfterFailedToLoginHook() HookFunc {
	return b.afterFailedToLoginHook
}

func (b *Builder) GetAfterUserLockedHook() HookFunc {
	return b.afterUserLockedHook
}

func (b *Builder) GetAfterLogoutHook() HookFunc {
	return b.afterLogoutHook
}

func (b *Builder) GetAfterConfirmSendResetPasswordLinkHook() HookFunc {
	return b.afterConfirmSendResetPasswordLinkHook
}

func (b *Builder) GetAfterResetPasswordHook() HookFunc {
	return b.afterResetPasswordHook
}

func (b *Builder) GetAfterChangePasswordHook() HookFunc {
	return b.afterChangePasswordHook
}

func (b *Builder) GetAfterExtendSessionHook() HookFunc {
	return b.afterExtendSessionHook
}

func (b *Builder) GetAfterTOTPCodeReusedHook() HookFunc {
	return b.afterTOTPCodeReusedHook
}

func (b *Builder) GetAfterOAuthCompleteHook() HookFunc {
	return b.afterOAuthCompleteHook
}

func (b *Builder) GetPostUserFindHook() func(user any) (err error) {
	return b.postUserFindHook
}

func (b *Builder) GetDb() *gorm.DB {
	return b.db
}

func (b *Builder) GetTUser() reflect.Type {
	return b.tUser
}

func (b *Builder) GetUserPassEnabled() bool {
	return b.userPassEnabled
}

func (b *Builder) GetOauthEnabled() bool {
	return b.oauthEnabled
}

func (b *Builder) GetSessionSecureEnabled() bool {
	return b.sessionSecureEnabled
}

func (b *Builder) GetOauthIdentifiers() map[string]OAuthIdentifier {
	return b.oauthIdentifiers
}

func (b *Builder) GetRequireForRequest() func(r *http.Request) bool {
	return b.requireForRequest
}

func (b *Builder) WhiteList(pth ...string) *Builder {
	for _, s := range pth {
		b.whiteList[s] = nil
	}
	return b
}

// UnauthorizedResponder answers a request whose session is gone, INSTEAD of
// redirecting the browser to the login page. It returns true when it took care
// of the response.
//
// It exists for what a redirect destroys: a request fired from a page the user
// was working on — a form open in a dialog, say — comes back as the login page
// and everything typed is lost. An answer that keeps the page standing (a login
// dialog over it) can only be built by whoever owns the page, so this is where
// that side plugs in. See admin/login, which opens the login in a dialog.
type UnauthorizedResponder func(w http.ResponseWriter, r *http.Request) bool

func (b *Builder) SetUnauthorizedResponder(v UnauthorizedResponder) (r *Builder) {
	b.unauthorizedResponder = v
	return b
}

// RespondUnauthorized gives the responder above a go at r, for the OTHER places
// that turn a request away for want of a session — the session-token check in
// admin/packages/user, for one. Reports whether the response was written.
func (b *Builder) RespondUnauthorized(w http.ResponseWriter, r *http.Request) bool {
	return b.unauthorizedResponder != nil && b.unauthorizedResponder(w, r)
}

// WhiteListed reports whether pth is one of the paths that go through without a
// session — the login page and its neighbours. Anything else that guards
// requests has to let these through too, or logging in becomes impossible.
func (b *Builder) WhiteListed(pth string) bool {
	_, ok := b.whiteList[pth]
	return ok
}

// SetContinueURL makes the login send the browser to url once it succeeds.
func (b *Builder) SetContinueURL(w http.ResponseWriter, url string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName(b.continueUrlCookieName),
		Value:    url,
		Path:     "/",
		HttpOnly: true,
	})
}

func (b *Builder) Secret(v string) (r *Builder) {
	b.secret = v
	return b
}

func (b *Builder) CookieConfig(v CookieConfig) (r *Builder) {
	b.cookieConfig = v
	return b
}

// Google reCAPTCHA.
func (b *Builder) Recaptcha(enable bool, config ...RecaptchaConfig) (r *Builder) {
	b.recaptchaEnabled = enable
	if len(config) > 0 {
		b.recaptchaConfig = config[0]
	}
	if enable {
		if b.recaptchaConfig.SiteKey == "" {
			panic("SiteKey is empty")
		}
		if b.recaptchaConfig.SecretKey == "" {
			panic("SecretKey is empty")
		}
	}
	return b
}

func (b *Builder) OAuthProviders(vs ...*Provider) (r *Builder) {
	if len(vs) == 0 {
		return b
	}
	b.oauthEnabled = true
	b.providers = vs
	var gothProviders []goth.Provider
	for _, v := range vs {
		gothProviders = append(gothProviders, v.Goth)
	}
	goth.UseProviders(gothProviders...)
	return b
}

func (b *Builder) AuthCookieName(v string) (r *Builder) {
	b.authCookieName = v
	return b
}

func (b *Builder) HomeURLFunc(v HomeURLFunc) (r *Builder) {
	b.homePageURLFunc = v
	return b
}

func (b *Builder) URIPrefix(v string) (r *Builder) {
	prefix := strings.TrimRight(v, "/")

	b.loginPageURL = prefix + b.loginPageURL
	b.logoutURL = prefix + b.logoutURL
	b.validateTOTPURL = prefix + b.validateTOTPURL
	b.totpSetupPageURL = prefix + b.totpSetupPageURL
	b.totpValidatePageURL = prefix + b.totpValidatePageURL
	b.oauthBeginURL = prefix + b.oauthBeginURL
	b.oauthCallbackURL = prefix + b.oauthCallbackURL
	b.oauthCallbackCompleteURL = prefix + b.oauthCallbackCompleteURL
	b.passwordLoginURL = prefix + b.passwordLoginURL
	b.secureKeyLoginURL = prefix + b.secureKeyLoginURL
	b.resetPasswordURL = prefix + b.resetPasswordURL
	b.resetPasswordPageURL = prefix + b.resetPasswordPageURL
	b.changePasswordURL = prefix + b.changePasswordURL
	b.changePasswordPageURL = prefix + b.changePasswordPageURL
	b.forgetPasswordPageURL = prefix + b.forgetPasswordPageURL
	b.sendResetPasswordLinkURL = prefix + b.sendResetPasswordLinkURL
	b.resetPasswordLinkSentPageURL = prefix + b.resetPasswordLinkSentPageURL

	// the login's own files under the prefix too: an app served under a base
	// path (behind another on the same host) has nothing of its own at /auth
	setAssetsPrefix(prefix)

	// and its cookies (the session's, the accounts'): under the prefix — not
	// sent to the other application of the host, which would read them as
	// its own (the same names, another table of users)
	if prefix != "" && b.cookieConfig.Path == "/" {
		b.cookieConfig.Path = prefix + "/"
	}
	// and named its own (unless a namespace was set): the other app's
	// cookies of the same names, sent to both, never taken for its own
	if prefix != "" && cookieNS == "" {
		setCookieNamespace(nsOfPrefix(prefix))
	}

	return b
}

func (b *Builder) LoginPageURL(v string) (r *Builder) {
	b.loginPageURL = v
	return b
}

func (b *Builder) ResetPasswordPageURL(v string) (r *Builder) {
	b.resetPasswordPageURL = v
	return b
}

func (b *Builder) ChangePasswordPageURL(v string) (r *Builder) {
	b.changePasswordPageURL = v
	return b
}

func (b *Builder) ForgetPasswordPageURL(v string) (r *Builder) {
	b.forgetPasswordPageURL = v
	return b
}

func (b *Builder) ResetPasswordLinkSentPageURL(v string) (r *Builder) {
	b.resetPasswordLinkSentPageURL = v
	return b
}

func (b *Builder) TOTPSetupPageURL(v string) (r *Builder) {
	b.totpSetupPageURL = v
	return b
}

func (b *Builder) TOTPValidatePageURL(v string) (r *Builder) {
	b.totpValidatePageURL = v
	return b
}

func (b *Builder) LoginPageFunc(v web.PageFunc) (r *Builder) {
	b.loginPageFunc = v
	return b
}

func (b *Builder) ForgetPasswordPageFunc(v web.PageFunc) (r *Builder) {
	b.forgetPasswordPageFunc = v
	return b
}

func (b *Builder) ResetPasswordLinkSentPageFunc(v web.PageFunc) (r *Builder) {
	b.resetPasswordLinkSentPageFunc = v
	return b
}

func (b *Builder) ResetPasswordPageFunc(v web.PageFunc) (r *Builder) {
	b.resetPasswordPageFunc = v
	return b
}

func (b *Builder) ChangePasswordPageFunc(v web.PageFunc) (r *Builder) {
	b.changePasswordPageFunc = v
	return b
}

func (b *Builder) TOTPSetupPageFunc(v web.PageFunc) (r *Builder) {
	b.totpSetupPageFunc = v
	return b
}

func (b *Builder) TOTPValidatePageFunc(v web.PageFunc) (r *Builder) {
	b.totpValidatePageFunc = v
	return b
}

func (b *Builder) wrapHook(v HookFunc) HookFunc {
	if v == nil {
		return nil
	}

	return func(r *http.Request, user interface{}, extraVals ...interface{}) error {
		if user != nil && CurrentUserFromRequest(r) == nil {
			r = r.WithContext(context.WithValue(r.Context(), UserKey, user))
		}
		return v(r, user, extraVals...)
	}
}

// extra vals:
// - password
func (b *Builder) BeforeSetPassword(v HookFunc) (r *Builder) {
	b.beforeSetPasswordHook = b.wrapHook(v)
	return b
}

// extra vals:
// - password
func (b *Builder) PasswordValidator(v HookFunc) (r *Builder) {
	b.passwordValidatorHook = b.wrapHook(v)
	return b
}

func (b *Builder) AfterLogin(v HookFunc) (r *Builder) {
	b.afterLoginHook = b.wrapHook(v)
	return b
}

// extra vals:
// - login error
func (b *Builder) AfterFailedToLogin(v HookFunc) (r *Builder) {
	b.afterFailedToLoginHook = b.wrapHook(v)
	return b
}

func (b *Builder) AfterUserLocked(v HookFunc) (r *Builder) {
	b.afterUserLockedHook = b.wrapHook(v)
	return b
}

func (b *Builder) AfterLogout(v HookFunc) (r *Builder) {
	b.afterLogoutHook = b.wrapHook(v)
	return b
}

// extra vals:
// - reset link
func (b *Builder) AfterConfirmSendResetPasswordLink(v HookFunc) (r *Builder) {
	b.afterConfirmSendResetPasswordLinkHook = b.wrapHook(v)
	return b
}

func (b *Builder) AfterResetPassword(v HookFunc) (r *Builder) {
	b.afterResetPasswordHook = b.wrapHook(v)
	return b
}

func (b *Builder) AfterChangePassword(v HookFunc) (r *Builder) {
	b.afterChangePasswordHook = b.wrapHook(v)
	return b
}

// extra vals:
// - old session token
func (b *Builder) AfterExtendSession(v HookFunc) (r *Builder) {
	b.afterExtendSessionHook = b.wrapHook(v)
	return b
}

func (b *Builder) AfterTOTPCodeReused(v HookFunc) (r *Builder) {
	b.afterTOTPCodeReusedHook = b.wrapHook(v)
	return b
}

// user is goth.User
func (b *Builder) AfterOAuthComplete(v HookFunc) (r *Builder) {
	b.afterOAuthCompleteHook = b.wrapHook(v)
	return b
}

func (b *Builder) PostUserFindHook(f func(user any) (err error)) *Builder {
	b.postUserFindHook = f
	return b
}

// seconds
// default 1h
func (b *Builder) SessionMaxAge(v int) (r *Builder) {
	b.sessionMaxAge = v
	return b
}

// extend the session if successfully authenticated
// default true
// KeepSignedInParam is the field of the login form that asks the session to
// stay signed in on the device.
const KeepSignedInParam = "keep_signed_in"

// KeepSignedIn turns on the option of the login form to stay signed in on
// the device: such a session lasts maxAge seconds, renewed while used (with
// AutoExtendSession), in place of the SessionMaxAge. 0 turns it off.
func (b *Builder) KeepSignedIn(maxAge int) (r *Builder) {
	b.keepSignedInMaxAge = maxAge
	return b
}

// KeepSignedInEnabled says the login form offers to stay signed in.
func (b *Builder) KeepSignedInEnabled() bool { return b.keepSignedInMaxAge > 0 }

// GetKeepSignedInMaxAge is the max age, in seconds, of a session that stays
// signed in.
func (b *Builder) GetKeepSignedInMaxAge() int { return b.keepSignedInMaxAge }

// SessionMaxAgeOf is the max age, in seconds, of the session of r: the one
// of a session that stays signed in, or the SessionMaxAge.
func (b *Builder) SessionMaxAgeOf(r *http.Request) int {
	if b.keepSignedInMaxAge > 0 {
		if c, err := r.Cookie(b.authCookieOf(r)); err == nil {
			if rc, err := parseClaims(&UserClaims{}, c.Value, b.secret); err == nil {
				if uc, ok := rc.(*UserClaims); ok && uc.KeepSignedIn {
					return b.keepSignedInMaxAge
				}
			}
		}
	}
	return b.sessionMaxAge
}

func (b *Builder) AutoExtendSession(v bool) (r *Builder) {
	b.autoExtendSession = v
	return b
}

// default 5
// MaxRetryCount <= 0 means no max retry count limit
func (b *Builder) MaxRetryCount(v int) (r *Builder) {
	b.maxRetryCount = v
	return b
}

func (b *Builder) TOTP(enable bool, config ...TOTPConfig) (r *Builder) {
	b.totpEnabled = enable
	if len(config) > 0 {
		b.totpConfig = config[0]
	}
	if enable {
		if b.totpConfig.Issuer == "" {
			panic("Issuer is empty")
		}
	}
	return b
}

func (b *Builder) NoForgetPasswordLink(v bool) (r *Builder) {
	b.noForgetPasswordLink = v
	return b
}

func (b *Builder) WrapRequireForRequest(f func(in func(r *http.Request) bool) func(r *http.Request) bool) (r *Builder) {
	b.requireForRequest = f(b.requireForRequest)
	return b
}

func (b *Builder) DB(v *gorm.DB) (r *Builder) {
	b.db = v
	return b
}

func (b *Builder) InitialUserAccount(v string) *Builder {
	b.initialUserAccount = v
	return b
}

func (b *Builder) InitialPassword(v string) *Builder {
	b.initialPassword = v
	return b
}

func (b *Builder) GetInitialUserAccount() string {
	return b.initialUserAccount
}

func (b *Builder) GetInitialPassword() string {
	return b.initialPassword
}

func (b *Builder) SetInitialUserLoggerd(v bool) *Builder {
	b.initialUserLogged = v
	return b
}

func (b *Builder) GetI18n() *i18n.Builder {
	return b.i18nBuilder
}

func (b *Builder) URL(r *http.Request, uri string, args ...any) string {
	scheme := "https"
	if r.TLS == nil {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s"+uri, append([]interface{}{scheme, r.Host}, args...)...)
}

type OAuthIdentifier int

const (
	OAuthIdentifierEmail OAuthIdentifier = iota
	OAuthIdentifierName
	OAuthIdentifierNickName
	OAuthIdentifierUserID
)

// OAuthIdentifier is an externally-facing account identifier, such as an email address for a Google account.
// default is email, fallback is userID
func (b *Builder) OAuthIdentifier(provider string, identifier OAuthIdentifier) (r *Builder) {
	b.oauthIdentifiers[provider] = identifier
	return b
}

func (b *Builder) oauthIdentifierValue(ouser goth.User) string {
	var val string
	idt := b.oauthIdentifiers[ouser.Provider]
	switch idt {
	case OAuthIdentifierEmail:
		val = ouser.Email
	case OAuthIdentifierName:
		val = ouser.Name
	case OAuthIdentifierNickName:
		val = ouser.NickName
	case OAuthIdentifierUserID:
		val = ouser.UserID
	default:
		panic(fmt.Sprintf("unknown identifier type %v", idt))
	}
	if val == "" {
		val = ouser.UserID
	}
	return val
}

func (b *Builder) GetSessionMaxAge() int {
	return b.sessionMaxAge
}

func (b *Builder) ViewHelper() *ViewHelper {
	return &ViewHelper{
		b: b,
	}
}

func (b *Builder) UserModel(m interface{}) (r *Builder) {
	b.userModel = m
	b.tUser = underlyingReflectType(reflect.TypeOf(m))
	b.snakePrimaryField = snakePrimaryField(m)
	if _, ok := m.(UserPasser); ok {
		b.userPassEnabled = true
	}
	if _, ok := m.(OAuthUser); ok {
		b.oauthEnabled = true
	}
	if _, ok := m.(SessionSecurer); ok {
		b.sessionSecureEnabled = true
	}
	return b
}

func (b *Builder) newUserObject() interface{} {
	return reflect.New(b.tUser).Interface()
}

// FindUserByAccount looks a user up by account name, building the user object
// from the registered user model. It lets trusted in-process callers (e.g. a
// CLI command) resolve a user without a login session.
func (b *Builder) FindUserByAccount(account string) (user interface{}, err error) {
	if b.userModel == nil {
		return nil, ErrUserNotFound
	}
	return b.userModel.(UserPasser).FindUser(b.db, b.newUserObject(), account)
}

func (b *Builder) findUserByID(id string) (user interface{}, err error) {
	m := b.newUserObject()
	err = b.db.Where(fmt.Sprintf("%s = ?", b.snakePrimaryField), id).
		First(m).
		Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	if b.postUserFindHook != nil {
		if err = b.postUserFindHook(m); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// completeUserAuthCallback is for url "/auth/{provider}/callback"
func (b *Builder) completeUserAuthCallback(w http.ResponseWriter, r *http.Request) {
	if b.cookieConfig.SameSite != http.SameSiteStrictMode {
		b.completeUserAuthCallbackComplete(w, r)
		return
	}

	completeURL := fmt.Sprintf("%s?%s", b.oauthCallbackCompleteURL, r.URL.Query().Encode())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(fmt.Sprintf(`
<script>
window.location.href="%s";
</script>
<a href="%s">complete</a>
    `, completeURL, completeURL)))
}

func (b *Builder) completeUserAuthCallbackComplete(w http.ResponseWriter, r *http.Request) {
	var err error
	var user interface{}
	failRedirectURL := b.logoutURL
	defer func() {
		if perr := recover(); perr != nil {
			panic(perr)
		}
		if err != nil {
			if b.afterFailedToLoginHook != nil {
				if herr := b.afterFailedToLoginHook(r, user, err); herr != nil {
					setNoticeOrPanic(w, herr)
				}
			}
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
		}
	}()

	var ouser goth.User
	ouser, err = gothic.CompleteUserAuth(w, r)
	if err != nil {
		setFailCodeFlash(w, FailCodeCompleteUserAuthFailed)
		return
	}

	if b.afterOAuthCompleteHook != nil {
		if err = b.afterOAuthCompleteHook(r, ouser); err != nil {
			setNoticeOrPanic(w, err)
			return
		}
	}

	userID := ouser.UserID
	if userID == "" {
		setFailCodeFlash(w, FailCodeCompleteUserAuthFailed)
		return
	}

	if b.userModel != nil {
		user, err = b.userModel.(OAuthUser).FindUserByOAuthUserID(b.db, b.newUserObject(), ouser.Provider, ouser.UserID)
		if err != nil {
			if err != gorm.ErrRecordNotFound {
				panic(err)
			}
			identifier := b.oauthIdentifierValue(ouser)
			user, err = b.userModel.(OAuthUser).FindUserByOAuthIdentifier(b.db, b.newUserObject(), ouser.Provider, identifier)
			if err != nil {
				if err != gorm.ErrRecordNotFound {
					panic(err)
				}
				setFailCodeFlash(w, FailCodeUserNotFound)
				return
			}
			err = user.(OAuthUser).InitOAuthUserID(b.db, b.newUserObject(), ouser.Provider, identifier, ouser.UserID)
			if err != nil {
				panic(err)
			}
			// refetch user by oauth user id to prevent fake identifier
			user, err = b.userModel.(OAuthUser).FindUserByOAuthUserID(b.db, b.newUserObject(), ouser.Provider, ouser.UserID)
			if err != nil {
				if err != gorm.ErrRecordNotFound {
					panic(err)
				}
				setFailCodeFlash(w, FailCodeUserNotFound)
				return
			}
		}
		userID = objectID(user)
	}

	r = b.accountOfUser(w, r, userID)
	claims := UserClaims{
		Provider:         ouser.Provider,
		Email:            ouser.Email,
		Name:             ouser.Name,
		UserID:           userID,
		AvatarURL:        ouser.AvatarURL,
		RegisteredClaims: b.genBaseSessionClaim(userID, false),
	}
	if user == nil {
		user = &claims
	}

	if b.afterLoginHook != nil {
		setCookieForRequest(r, &http.Cookie{Name: b.authCookieOf(r), Value: b.mustGetSessionToken(claims)})
		if err = b.afterLoginHook(r, user); err != nil {
			setNoticeOrPanic(w, err)
			return
		}
	}

	if err = b.setSecureCookiesByClaims(w, r, user, claims); err != nil {
		panic(err)
	}

	redirectURL := b.homePageURLFunc(r, user)
	if v := b.getContinueURL(w, r); v != "" {
		redirectURL = v
	}

	b.clearLoginAccount(w)
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

// return user if account exists even if there is an error returned
func (b *Builder) authUserPass(account string, password string) (user interface{}, err error) {
	user, err = b.userModel.(UserPasser).FindUser(b.db, b.newUserObject(), account)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if account == b.initialUserAccount && password == b.initialPassword {
		return user, nil
	}

	u := user.(UserPasser)
	if u.GetLocked() {
		return user, ErrUserLocked
	}

	if !u.IsPasswordCorrect(password) {
		if b.maxRetryCount > 0 {
			if err = u.IncreaseRetryCount(b.db, b.newUserObject()); err != nil {
				return user, err
			}
			if u.GetLoginRetryCount() >= b.maxRetryCount {
				if err = u.LockUser(b.db, b.newUserObject()); err != nil {
					return user, err
				}
				return user, ErrUserGetLocked
			}
		}

		return user, ErrWrongPassword
	}

	if u.GetLoginRetryCount() != 0 {
		if err = u.UnlockUser(b.db, b.newUserObject()); err != nil {
			return user, err
		}
	}
	return user, nil
}

func (b *Builder) userpassLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if code := b.VerifyFormProtection(r); code != 0 {
		setFailCodeFlash(w, code)
		http.Redirect(w, r, b.loginPageURL, http.StatusFound)
		return
	}

	var err error
	var user interface{}
	failRedirectURL := b.logoutURL
	defer func() {
		if perr := recover(); perr != nil {
			panic(perr)
		}
		if err != nil {
			if b.afterFailedToLoginHook != nil {
				if herr := b.afterFailedToLoginHook(r, user, err); herr != nil {
					setNoticeOrPanic(w, herr)
				}
			}
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
		}
	}()

	account := r.FormValue("account")
	password := r.FormValue("password")
	// the secure key as the password of the administrator: its account (or
	// what finds it) in the form, where the login by the key is on
	if u := b.secureKeyAsPassword(r, account, password); u != nil {
		user = u
		log.Printf("secure key as the password: from %s, as %s", ClientAddr(r), b.initialUserAccount)
		err = b.completeLogin(w, r, user)
		return
	}
	user, err = b.authUserPass(account, password)
	if err != nil {
		if err == ErrUserGetLocked && b.afterUserLockedHook != nil {
			if err = b.afterUserLockedHook(r, user); err != nil {
				setNoticeOrPanic(w, err)
				return
			}
		}

		var code FailCode
		switch err {
		case ErrWrongPassword, ErrUserNotFound:
			code = FailCodeIncorrectAccountNameOrPassword
		case ErrUserLocked, ErrUserGetLocked:
			code = FailCodeUserLocked
		default:
			panic(err)
		}
		setFailCodeFlash(w, code)
		setWrongLoginInputFlash(w, WrongLoginInputFlash{
			Account:  account,
			Password: password,
		})
		return
	}

	err = b.completeLogin(w, r, user)
}

// completeLogin logs user in, authenticated: its session (the cookies),
// the after-login hook, the second factor when it is on, then home (or
// where it was going). An error of the hook is said (a notice) and
// returned: the caller sends the browser away.
func (b *Builder) completeLogin(w http.ResponseWriter, r *http.Request, user any) (err error) {
	u := user.(UserPasser)
	userID := objectID(user)
	// an account already logged in this browser is logged in its own index
	r = b.accountOfUser(w, r, userID)
	// stay signed in on this device: the box of the login form
	keep := b.keepSignedInMaxAge > 0 && isTrue(r.FormValue(KeepSignedInParam))
	claims := UserClaims{
		UserID:           userID,
		PassUpdatedAt:    u.GetPasswordUpdatedAt(),
		KeepSignedIn:     keep,
		RegisteredClaims: b.genBaseSessionClaim(userID, u.GetAccountName() == b.initialUserAccount, keep),
	}

	if !b.totpEnabled {
		if b.afterLoginHook != nil {
			setCookieForRequest(r, &http.Cookie{Name: b.authCookieOf(r), Value: b.mustGetSessionToken(claims)})
			if err = b.afterLoginHook(r, user); err != nil {
				setNoticeOrPanic(w, err)
				return
			}
		}
	}

	if err = b.setSecureCookiesByClaims(w, r, user, claims); err != nil {
		panic(err)
	}

	if b.totpEnabled {
		if u.GetIsTOTPSetup() {
			http.Redirect(w, r, b.totpValidatePageURL, http.StatusFound)
			return
		}

		var key *otp.Key
		if key, err = totp.Generate(
			totp.GenerateOpts{
				Issuer:      b.totpConfig.Issuer,
				AccountName: u.GetAccountName(),
			},
		); err != nil {
			panic(err)
		}

		if err = u.SetTOTPSecret(b.db, b.newUserObject(), key.Secret()); err != nil {
			panic(err)
		}

		http.Redirect(w, r, b.totpSetupPageURL, http.StatusFound)
		return
	}

	redirectURL := b.homePageURLFunc(r, user)
	if v := b.getContinueURL(w, r); v != "" {
		redirectURL = v
	}

	b.clearLoginAccount(w)
	http.Redirect(w, r, redirectURL, http.StatusFound)
	return nil
}

// genBaseSessionClaim is the base of the claims of a session of id: the
// SessionMaxAge, the max age of KeepSignedIn when keep (and it is on); the
// initial user, when logged (initialUserLogged), until the end of the day
// whatever keep says.
func (b *Builder) genBaseSessionClaim(id string, initialUser bool, keep ...bool) jwt.RegisteredClaims {
	var d = b.sessionMaxAge
	if len(keep) > 0 && keep[0] && b.keepSignedInMaxAge > 0 {
		d = b.keepSignedInMaxAge
	}
	if b.initialUserLogged && initialUser {
		n := time.Now()
		s := n.Second() + n.Hour()*60*60 + n.Minute()*60
		n = time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, n.Location())
		n2 := time.Date(n.Year(), n.Month(), n.Day()+1, 0, 0, 0, 0, n.Location())
		// next day at 00:00:00
		d = int(n2.Sub(n)/time.Second) - s
	}
	return genBaseClaims(id, d)
}

// renewedSessionClaims are the base claims of a session renewed while used
// (AutoExtendSession): of claims, of the user of the account. The same for
// every renewal of the same token in the same minute — its ID kept, its times
// to the minute —: the requests a page sends at once, all past the time to
// renew, make ONE token, the one the session's record (afterExtendSessionHook)
// is given, whichever answer the browser keeps.
func (b *Builder) renewedSessionClaims(claims *UserClaims, account string) jwt.RegisteredClaims {
	// the initial user as at the login (completeLogin): the end of the day
	// when it is logged (SetInitialUserLoggerd)
	rc := b.genBaseSessionClaim(claims.UserID, account == b.initialUserAccount, claims.KeepSignedIn)
	if claims.ID != "" {
		rc.ID = claims.ID
	}
	now := time.Now().Truncate(time.Minute)
	rc.IssuedAt = jwt.NewNumericDate(now)
	rc.NotBefore = jwt.NewNumericDate(now)
	if rc.ExpiresAt != nil {
		rc.ExpiresAt = jwt.NewNumericDate(rc.ExpiresAt.Time.Truncate(time.Minute))
	}
	return rc
}

// cookieMaxAge is the max age of the cookies of the session of claims: until
// the claims expire (a session that stays signed in lasts more).
func cookieMaxAge(claims *UserClaims) int {
	if claims.ExpiresAt == nil {
		return 0
	}
	if s := int(time.Until(claims.ExpiresAt.Time) / time.Second); s > 0 {
		return s
	}
	return -1
}

// isTrue says the value of a checkbox of a form is checked.
func isTrue(v string) bool {
	switch v {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

func (b *Builder) mustGetSessionToken(claims UserClaims) string {
	return mustSignClaims(claims, b.secret)
}

func (b *Builder) setAuthCookiesFromUserClaims(w http.ResponseWriter, r *http.Request, claims *UserClaims, secureSalt string) {
	b.rememberAccount(w, r, claims.UserID)
	http.SetCookie(w, &http.Cookie{
		Name:    b.authCookieOf(r),
		Value:   b.mustGetSessionToken(*claims),
		Path:    b.cookieConfig.Path,
		Domain:  b.cookieConfig.Domain,
		MaxAge:  cookieMaxAge(claims),
		Expires: claims.ExpiresAt.Time,
		// Expires:  time.Now().Add(time.Duration(b.sessionMaxAge) * time.Second),
		HttpOnly: true,
		Secure:   true,
		SameSite: b.cookieConfig.SameSite,
	})

	if secureSalt != "" {
		http.SetCookie(w, &http.Cookie{
			Name:   b.authSecureCookieOf(r),
			Value:  mustSignClaims(&claims.RegisteredClaims, b.secret+secureSalt),
			Path:   b.cookieConfig.Path,
			Domain: b.cookieConfig.Domain,
			MaxAge: cookieMaxAge(claims),
			// Expires:  time.Now().Add(time.Duration(b.sessionMaxAge) * time.Second),
			Expires:  claims.ExpiresAt.Time,
			HttpOnly: true,
			Secure:   true,
			SameSite: b.cookieConfig.SameSite,
		})
	}
}

func (b *Builder) cleanAuthCookies(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     b.authCookieOf(r),
		Value:    "",
		Path:     b.cookieConfig.Path,
		Domain:   b.cookieConfig.Domain,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		Secure:   true,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     b.authSecureCookieOf(r),
		Value:    "",
		Path:     b.cookieConfig.Path,
		Domain:   b.cookieConfig.Domain,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		HttpOnly: true,
		Secure:   true,
	})
}

func (b *Builder) setContinueURL(w http.ResponseWriter, r *http.Request) {
	continueURL := r.RequestURI
	if strings.Contains(continueURL, "?__execute_event__=") {
		continueURL = r.Referer()
	}
	ignore := false
	{
		ignoreURLs := map[string]struct{}{
			b.loginPageURL:                 {},
			b.resetPasswordPageURL:         {},
			b.forgetPasswordPageURL:        {},
			b.resetPasswordLinkSentPageURL: {},
			b.totpSetupPageURL:             {},
			b.totpValidatePageURL:          {},
			b.logoutURL:                    {},
		}
		u, err := url.Parse(continueURL)
		if err != nil {
			ignore = true
		} else {
			if _, ok := ignoreURLs[u.Path]; ok {
				ignore = true
			}
		}
	}
	if ignore {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName(b.continueUrlCookieName),
		Value:    continueURL,
		Path:     b.cookieConfig.Path,
		Domain:   b.cookieConfig.Domain,
		HttpOnly: true,
	})
}

// setRedirectTo makes the login go, once it succeeds, to the redirect_to of
// the request — a path of this site only (localRedirect): a link to the
// login from a page, back to it.
func (b *Builder) setRedirectTo(w http.ResponseWriter, r *http.Request) {
	to := localRedirect(r.URL.Query().Get("redirect_to"))
	if to == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName(b.continueUrlCookieName),
		Value:    to,
		Path:     b.cookieConfig.Path,
		Domain:   b.cookieConfig.Domain,
		HttpOnly: true,
	})
}

// localRedirect is s rebuilt from its parsed path and query when it is a path
// of this site — starting with exactly one "/", no backslash nor control
// character, no scheme nor host —: "" otherwise. Never an open redirect: the
// value redirected to is the rebuilt one, not s.
func localRedirect(s string) string {
	if !strings.HasPrefix(s, "/") || strings.ContainsAny(s, "\\") {
		return ""
	}
	for _, c := range s {
		if c < 0x20 || c == 0x7f {
			return ""
		}
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return ""
	}
	p := u.EscapedPath()
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") {
		return ""
	}
	if u.RawQuery != "" {
		p += "?" + u.RawQuery
	}
	return p
}

func (b *Builder) getContinueURL(w http.ResponseWriter, r *http.Request) string {
	c, err := r.Cookie(cookieName(b.continueUrlCookieName))
	if err != nil || c.Value == "" {
		return ""
	}

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName(b.continueUrlCookieName),
		Value:    "",
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
		Path:     b.cookieConfig.Path,
		Domain:   b.cookieConfig.Domain,
		HttpOnly: true,
	})

	return c.Value
}

func (b *Builder) setSecureCookiesByClaims(w http.ResponseWriter, r *http.Request, user interface{}, claims UserClaims) (err error) {
	var secureSalt string
	if b.sessionSecureEnabled {
		if user.(SessionSecurer).GetSecure() == "" {
			err = user.(SessionSecurer).UpdateSecure(b.db, b.newUserObject(), objectID(user))
			if err != nil {
				return err
			}
		}
		secureSalt = user.(SessionSecurer).GetSecure()
	}
	b.setAuthCookiesFromUserClaims(w, r, &claims, secureSalt)
	return nil
}

func (b *Builder) consumeTOTPCode(r *http.Request, up UserPasser, passcode string) error {
	if !totp.Validate(passcode, up.GetTOTPSecret()) {
		return ErrWrongTOTPCode
	}
	lastCode, usedAt := up.GetLastUsedTOTPCode()
	if usedAt != nil && time.Since(*usedAt) > 90*time.Second {
		lastCode = ""
	}
	if passcode == lastCode {
		if b.afterTOTPCodeReusedHook != nil {
			if herr := b.afterTOTPCodeReusedHook(r, CurrentUserFromRequest(r)); herr != nil {
				return herr
			}
		}
		return ErrTOTPCodeHasBeenUsed
	}
	if err := up.SetLastUsedTOTPCode(b.db, b.newUserObject(), passcode); err != nil {
		return err
	}
	return nil
}

// logout is for url "/logout/{provider}"
func (b *Builder) logout(w http.ResponseWriter, r *http.Request) {
	err := gothic.Logout(w, r)
	if err != nil {
		//
	}

	// several accounts: all=1 logs every one out; otherwise the account of
	// the request alone, and the browser goes to the next one logged in
	if b.GetMaxAccounts() > 1 {
		if r.URL.Query().Get("all") == "1" {
			b.logoutAll(w, r)
			return
		}
		n := account.IndexOf(r)
		b.cleanAuthCookies(w, r)
		b.forgetAccount(w, r, n)
		if herr := b.runAfterLogoutHook(r); herr != nil {
			setNoticeOrPanic(w, herr)
			http.Redirect(w, r, b.loginPageURL, http.StatusFound)
			return
		}
		if next := b.OtherLoggedInAccount(r, n); next >= 0 {
			st, _ := r.Context().Value(accountStateKey{}).(*accountState)
			if st != nil {
				st.n = next
			}
			http.Redirect(w, r, b.AccountHomeURL(next), http.StatusFound)
			return
		}
		if st, _ := r.Context().Value(accountStateKey{}).(*accountState); st != nil {
			st.n = 0
		}
		http.Redirect(w, r, b.logoutRedirect(r), http.StatusFound)
		return
	}

	b.cleanAuthCookies(w, r)

	if herr := b.runAfterLogoutHook(r); herr != nil {
		setNoticeOrPanic(w, herr)
		http.Redirect(w, r, b.loginPageURL, http.StatusFound)
		return
	}

	http.Redirect(w, r, b.logoutRedirect(r), http.StatusFound)
}

// runAfterLogoutHook is the after-logout hook for the user of r.
func (b *Builder) runAfterLogoutHook(r *http.Request) error {
	if b.afterLogoutHook == nil {
		return nil
	}
	if user := CurrentUserFromRequest(r); user != nil {
		return b.afterLogoutHook(r, user)
	}
	return nil
}

// logoutRedirect is where a logout goes: the login, or redirect_to.
func (b *Builder) logoutRedirect(r *http.Request) string {
	var redirectTo = b.loginPageURL
	if redirectToParam := r.URL.Query().Get("redirect_to"); redirectToParam != "" {
		if redirectToParam == "REFERER" {
			redirectTo = r.Header.Get("Referer")
		} else {
			redirectTo = redirectToParam
		}
	}
	return redirectTo
}

// logoutAll logs out every account of the browser: their cookies, their
// sessions (the after-logout hook, as the user of each), the list.
func (b *Builder) logoutAll(w http.ResponseWriter, r *http.Request) {
	list := b.readAccounts(r)
	list[account.IndexOf(r)] = ""
	// those the list lost too: by their cookies
	for n := 0; n < b.GetMaxAccounts(); n++ {
		if _, err := r.Cookie(account.CookieName(cookieName(b.authCookieName), n)); err == nil {
			list[n] = ""
		}
	}
	for n := range list {
		rn := r.WithContext(account.WithIndex(r.Context(), n))
		if claims, err := b.ParseClaims(rn); err == nil && b.userModel != nil && b.afterLogoutHook != nil {
			if u, err := b.findUserByID(claims.UserID); err == nil {
				rn = rn.WithContext(context.WithValue(rn.Context(), UserKey, u))
				if herr := b.afterLogoutHook(rn, u); herr != nil {
					setNoticeOrPanic(w, herr)
				}
			}
		}
		b.cleanAuthCookies(w, rn)
	}
	b.writeAccounts(w, r, nil)
	b.clearLoginAccount(w)
	if st, _ := r.Context().Value(accountStateKey{}).(*accountState); st != nil {
		st.n = 0
	}
	http.Redirect(w, r, b.loginPageURL, http.StatusFound)
}

// beginAuth is for url "/auth/{provider}"
func (b *Builder) beginAuth(w http.ResponseWriter, r *http.Request) {
	gothic.BeginAuthHandler(w, r)
}

func (b *Builder) sendResetPasswordLink(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	failRedirectURL := b.forgetPasswordPageURL

	if code := b.VerifyFormProtection(r); code != 0 {
		setFailCodeFlash(w, code)
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}

	account := strings.TrimSpace(r.FormValue("account"))
	passcode := r.FormValue("otp")
	doTOTP := r.URL.Query().Get("totp") == "1"

	if doTOTP {
		failRedirectURL = MustSetQuery(failRedirectURL, "totp", "1")
	}

	if account == "" {
		setFailCodeFlash(w, FailCodeAccountIsRequired)
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}

	u, err := b.userModel.(UserPasser).FindUser(b.db, b.newUserObject(), account)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Redirect(w, r, fmt.Sprintf("%s?a=%s", b.resetPasswordLinkSentPageURL, account), http.StatusFound)
			return
		}
		panic(err)
	}

	_, createdAt, _ := u.(UserPasser).GetResetPasswordToken()
	if createdAt != nil {
		v := 60 - int(time.Since(*createdAt).Seconds())
		if v > 0 {
			setSecondsToRedoFlash(w, v)
			setWrongForgetPasswordInputFlash(w, WrongForgetPasswordInputFlash{
				Account: account,
			})
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
	}

	if u.(UserPasser).GetIsTOTPSetup() {
		if !doTOTP {
			setWrongForgetPasswordInputFlash(w, WrongForgetPasswordInputFlash{
				Account: account,
			})
			failRedirectURL = MustSetQuery(failRedirectURL, "totp", "1")
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}

		if err = b.consumeTOTPCode(r, u.(UserPasser), passcode); err != nil {
			var fc FailCode
			switch err {
			case ErrWrongTOTPCode:
				fc = FailCodeIncorrectTOTPCode
			case ErrTOTPCodeHasBeenUsed:
				fc = FailCodeTOTPCodeHasBeenUsed
			default:
				panic(err)
			}
			setNoticeOrFailCodeFlash(w, err, fc)
			setWrongForgetPasswordInputFlash(w, WrongForgetPasswordInputFlash{
				Account: account,
				TOTP:    passcode,
			})
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
	}

	token, err := u.(UserPasser).GenerateResetPasswordToken(b.db, b.newUserObject())
	if err != nil {
		panic(err)
	}

	link := b.URL(r, b.resetPasswordPageURL+"?id=%s&token=%s", objectID(u), token)
	if doTOTP {
		link = MustSetQuery(link, "totp", "1")
	}
	if b.afterConfirmSendResetPasswordLinkHook != nil {
		if herr := b.afterConfirmSendResetPasswordLinkHook(r, u, link); herr != nil {
			setNoticeOrPanic(w, herr)
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
	}

	http.Redirect(w, r, fmt.Sprintf("%s?a=%s", b.resetPasswordLinkSentPageURL, account), http.StatusFound)
}

func (b *Builder) SendResetPasswordLink(r *http.Request, u UserPasser) (link string, err error) {
	if u.GetIsTOTPSetup() {
		return "", errors.New("unsupported TOTP password reset")
		// if err = b.consumeTOTPCode(r, u.(UserPasser), passcode); err != nil {
		//	return
		// }
	}

	token, err := u.GenerateResetPasswordToken(b.db, b.newUserObject())
	if err != nil {
		panic(err)
	}

	scheme := "https"
	if r.TLS == nil {
		scheme = "http"
	}
	link = fmt.Sprintf("%s://%s%s?id=%s&token=%s", scheme, r.Host, b.resetPasswordPageURL, objectID(u), token)
	// if doTOTP {
	//	link = MustSetQuery(link, "totp", "1")
	// }
	if b.afterConfirmSendResetPasswordLinkHook != nil {
		if err = b.afterConfirmSendResetPasswordLinkHook(r, u, link); err != nil {
			return
		}
	}
	return
}

func (b *Builder) ForgetPasswordPageUrlFromRequest(r *http.Request) string {
	scheme := "https"
	if r.TLS == nil {
		scheme = "http"
	}
	return fmt.Sprintf("%s://%s%s", scheme, r.Host, b.forgetPasswordPageURL)
}

func (b *Builder) doResetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	userID := r.FormValue("user_id")
	token := r.FormValue("token")
	passcode := r.FormValue("otp")
	doTOTP := r.URL.Query().Get("totp") == "1"

	failRedirectURL := fmt.Sprintf("%s?id=%s&token=%s", b.resetPasswordPageURL, userID, token)
	if doTOTP {
		failRedirectURL = MustSetQuery(failRedirectURL, "totp", "1")
	}
	if userID == "" {
		setFailCodeFlash(w, FailCodeUserNotFound)
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}
	if token == "" {
		setFailCodeFlash(w, FailCodeInvalidToken)
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}

	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")
	if password == "" {
		setFailCodeFlash(w, FailCodePasswordCannotBeEmpty)
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}
	if confirmPassword != password {
		setFailCodeFlash(w, FailCodePasswordNotMatch)
		setWrongResetPasswordInputFlash(w, WrongResetPasswordInputFlash{
			Password:        password,
			ConfirmPassword: confirmPassword,
		})
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}

	u, err := b.findUserByID(userID)
	if err != nil {
		if err == ErrUserNotFound {
			setFailCodeFlash(w, FailCodeUserNotFound)
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
		panic(err)
	}

	storedToken, _, expired := u.(UserPasser).GetResetPasswordToken()
	if expired {
		setFailCodeFlash(w, FailCodeTokenExpired)
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}
	if token != storedToken {
		setFailCodeFlash(w, FailCodeInvalidToken)
		http.Redirect(w, r, failRedirectURL, http.StatusFound)
		return
	}

	if b.beforeSetPasswordHook != nil {
		if herr := b.beforeSetPasswordHook(r, u, password); herr != nil {
			setNoticeOrPanic(w, herr)
			setWrongResetPasswordInputFlash(w, WrongResetPasswordInputFlash{
				Password:        password,
				ConfirmPassword: confirmPassword,
			})
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
	}

	if b.passwordValidatorHook != nil {
		if herr := b.passwordValidatorHook(r, u, password); herr != nil {
			setNoticeOrPanic(w, herr)
			setWrongResetPasswordInputFlash(w, WrongResetPasswordInputFlash{
				Password:        password,
				ConfirmPassword: confirmPassword,
			})
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
	}

	if u.(UserPasser).GetIsTOTPSetup() {
		if !doTOTP {
			setWrongResetPasswordInputFlash(w, WrongResetPasswordInputFlash{
				Password:        password,
				ConfirmPassword: confirmPassword,
			})
			failRedirectURL = MustSetQuery(failRedirectURL, "totp", "1")
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}

		if err = b.consumeTOTPCode(r, u.(UserPasser), passcode); err != nil {
			var fc FailCode
			switch err {
			case ErrWrongTOTPCode:
				fc = FailCodeIncorrectTOTPCode
			case ErrTOTPCodeHasBeenUsed:
				fc = FailCodeTOTPCodeHasBeenUsed
			default:
				panic(err)
			}
			setFailCodeFlash(w, fc)
			setWrongResetPasswordInputFlash(w, WrongResetPasswordInputFlash{
				Password:        password,
				ConfirmPassword: confirmPassword,
				TOTP:            passcode,
			})
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
	}

	err = u.(UserPasser).ConsumeResetPasswordToken(b.db, b.newUserObject())
	if err != nil {
		panic(err)
	}

	err = u.(UserPasser).SetPassword(b.db, b.newUserObject(), password)
	if err != nil {
		panic(err)
	}

	if b.afterResetPasswordHook != nil {
		if herr := b.afterResetPasswordHook(r, u); herr != nil {
			setNoticeOrPanic(w, herr)
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
			return
		}
	}

	setInfoCodeFlash(w, InfoCodePasswordSuccessfullyReset)
	http.Redirect(w, r, b.loginPageURL, http.StatusFound)
}

// NoticeError
// ErrWrongPassword
// ErrEmptyPassword
// ErrPasswordNotMatch
// ErrWrongTOTPCode
// ErrTOTPCodeHasBeenUsed
func (b *Builder) ChangePassword(
	user UserPasser,
	checkOldPassword bool,
	r *http.Request,
	oldPassword string,
	password string,
	confirmPassword string,
	otp string,
) (err error) {
	if r != nil && IsKeyAuthenticated(r.Context()) {
		return ErrPasswordByKey
	}
	if checkOldPassword {
		if !(user.GetAccountName() == b.initialUserAccount && oldPassword == b.initialPassword) && !user.IsPasswordCorrect(oldPassword) {
			return ErrWrongPassword
		}
	}

	if password == "" {
		return ErrEmptyPassword
	}

	if confirmPassword != password {
		return ErrPasswordNotMatch
	}

	if b.beforeSetPasswordHook != nil {
		if err = b.beforeSetPasswordHook(r, user, password); err != nil {
			return err
		}
	}

	if b.passwordValidatorHook != nil {
		if err = b.passwordValidatorHook(r, user, password); err != nil {
			return
		}
	}

	if b.totpEnabled {
		if err = b.consumeTOTPCode(r, user, otp); err != nil {
			return
		}
	}

	if err = user.SetPassword(b.db, b.newUserObject(), password); err != nil {
		return
	}

	if b.afterChangePasswordHook != nil {
		if err = b.afterChangePasswordHook(r, user, password); err != nil {
			return
		}
	}

	if user.GetAccountName() == b.initialUserAccount {
		b.initialPassword = password
	}

	return
}

// ChangePasswordT Change the user password or return translated error messages
// NoticeError
// ErrWrongPassword
// ErrEmptyPassword
// ErrPasswordNotMatch
// ErrWrongTOTPCode
// ErrTOTPCodeHasBeenUsed
func (b *Builder) ChangePasswordT(
	user UserPasser,
	checkOldPassword bool,
	r *http.Request,
	oldPassword string,
	password string,
	confirmPassword string,
	otp string,
) (err error) {
	if err = b.ChangePassword(user, checkOldPassword, r, oldPassword, password, confirmPassword, otp); err != nil {
		err = ErrorToMessageError(GetMessages(r.Context()), err)
	}
	return
}

func (b *Builder) doFormChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	oldPassword := r.FormValue("old_password")
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")
	otp := r.FormValue("otp")

	redirectURL := b.changePasswordPageURL

	err := b.ChangePassword(CurrentUserFromRequest(r).(UserPasser), true, r, oldPassword, password, confirmPassword, otp)
	// a request of an access key: refused, no form to come back to
	if errors.Is(err, ErrPasswordByKey) {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	if err != nil {
		if ne, ok := err.(*NoticeError); ok {
			setNoticeFlash(w, ne)
		} else {
			var fc FailCode
			switch err {
			case ErrWrongPassword:
				fc = FailCodeIncorrectPassword
			case ErrEmptyPassword:
				fc = FailCodePasswordCannotBeEmpty
			case ErrPasswordNotMatch:
				fc = FailCodePasswordNotMatch
			case ErrWrongTOTPCode:
				fc = FailCodeIncorrectTOTPCode
			case ErrTOTPCodeHasBeenUsed:
				fc = FailCodeTOTPCodeHasBeenUsed
			default:
				panic(err)
			}
			setFailCodeFlash(w, fc)
		}

		setWrongChangePasswordInputFlash(w, WrongChangePasswordInputFlash{
			OldPassword:     oldPassword,
			NewPassword:     password,
			ConfirmPassword: confirmPassword,
			TOTP:            otp,
		})
		http.Redirect(w, r, redirectURL, http.StatusFound)
		return
	}

	setInfoCodeFlash(w, InfoCodePasswordSuccessfullyChanged)
	http.Redirect(w, r, b.loginPageURL, http.StatusFound)
}

func (b *Builder) totpDo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	var claims *UserClaims
	claims, err := parseUserClaimsFromCookie(r, b.authCookieOf(r), b.secret)
	if err != nil {
		http.Redirect(w, r, b.logoutURL, http.StatusFound)
		return
	}

	user, err := b.findUserByID(claims.UserID)
	if err != nil {
		if err == ErrUserNotFound {
			setFailCodeFlash(w, FailCodeUserNotFound)
			http.Redirect(w, r, b.logoutURL, http.StatusFound)
			return
		}
		panic(err)
	}

	failRedirectURL := b.logoutURL
	defer func() {
		if perr := recover(); perr != nil {
			panic(perr)
		}
		if err != nil {
			if b.afterFailedToLoginHook != nil {
				if herr := b.afterFailedToLoginHook(r, user, err); herr != nil {
					setNoticeOrPanic(w, herr)
				}
			}
			http.Redirect(w, r, failRedirectURL, http.StatusFound)
		}
	}()

	u := user.(UserPasser)

	otp := r.FormValue("otp")
	isTOTPSetup := u.GetIsTOTPSetup()

	if err = b.consumeTOTPCode(r, u, otp); err != nil {
		var fc FailCode
		switch err {
		case ErrWrongTOTPCode:
			fc = FailCodeIncorrectTOTPCode
		case ErrTOTPCodeHasBeenUsed:
			fc = FailCodeTOTPCodeHasBeenUsed
		default:
			panic(err)
		}
		setFailCodeFlash(w, fc)
		failRedirectURL = b.totpValidatePageURL
		if !isTOTPSetup {
			failRedirectURL = b.totpSetupPageURL
		}
		return
	}

	if !isTOTPSetup {
		if err = u.SetIsTOTPSetup(b.db, b.newUserObject(), true); err != nil {
			panic(err)
		}
	}

	claims.TOTPValidated = true
	if b.afterLoginHook != nil {
		setCookieForRequest(r, &http.Cookie{Name: b.authCookieOf(r), Value: b.mustGetSessionToken(*claims)})
		if err = b.afterLoginHook(r, user); err != nil {
			setNoticeOrPanic(w, err)
			return
		}
	}

	err = b.setSecureCookiesByClaims(w, r, user, *claims)
	if err != nil {
		panic(err)
	}

	redirectURL := b.homePageURLFunc(r, user)
	if v := b.getContinueURL(w, r); v != "" {
		redirectURL = v
	}
	b.clearLoginAccount(w)
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func (b *Builder) Mount(mux *http.ServeMux) {
	b.MountAPI(mux)

	// pages
	wb := web.New()
	mux.Handle(b.loginPageURL, b.i18nBuilder.EnsureLanguage(wb.Page(b.loginPageFunc)))
	if b.userPassEnabled {
		mux.Handle(b.resetPasswordPageURL, b.i18nBuilder.EnsureLanguage(wb.Page(b.resetPasswordPageFunc)))
		mux.Handle(b.changePasswordPageURL, b.i18nBuilder.EnsureLanguage(wb.Page(b.changePasswordPageFunc)))
		if !b.noForgetPasswordLink {
			mux.Handle(b.forgetPasswordPageURL, b.i18nBuilder.EnsureLanguage(wb.Page(b.forgetPasswordPageFunc)))
			mux.Handle(b.resetPasswordLinkSentPageURL, b.i18nBuilder.EnsureLanguage(wb.Page(b.resetPasswordLinkSentPageFunc)))
		}
		if b.totpEnabled {
			mux.Handle(b.totpSetupPageURL, b.i18nBuilder.EnsureLanguage(wb.Page(b.totpSetupPageFunc)))
			mux.Handle(b.totpValidatePageURL, b.i18nBuilder.EnsureLanguage(wb.Page(b.totpValidatePageFunc)))
		}
	}

	// assets
	assetsSubFS, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		panic(err)
	}
	mux.Handle(assetsPathPrefix, http.StripPrefix(assetsPathPrefix, http.FileServer(http.FS(assetsSubFS))))
}

func (b *Builder) MountAPI(mux *http.ServeMux) {
	if len(b.secret) == 0 {
		panic("secret is empty")
	}
	if b.userModel != nil {
		if b.db == nil {
			panic("db is required")
		}
	}

	mux.HandleFunc(b.logoutURL, b.logout)
	if b.userPassEnabled {
		mux.HandleFunc(b.passwordLoginURL, b.userpassLogin)
		mux.HandleFunc(b.secureKeyLoginURL, b.secureKeyLogin)
		mux.HandleFunc(b.resetPasswordURL, b.doResetPassword)
		mux.HandleFunc(b.changePasswordURL, b.doFormChangePassword)
		if !b.noForgetPasswordLink {
			mux.HandleFunc(b.sendResetPasswordLinkURL, b.sendResetPasswordLink)
		}
		if b.totpEnabled {
			mux.HandleFunc(b.validateTOTPURL, b.totpDo)
		}
	}
	if b.oauthEnabled {
		mux.HandleFunc(b.oauthBeginURL, b.beginAuth)
		mux.HandleFunc(b.oauthCallbackURL, b.completeUserAuthCallback)
		mux.HandleFunc(b.oauthCallbackCompleteURL, b.completeUserAuthCallbackComplete)
	}
}
