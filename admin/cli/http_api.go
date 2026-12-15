package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/go-rvq/rvq/cli"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/login"
)

// Config wires the application-specific parts the http_api command needs.
// Handler builds the app's HTTP handler on the given mux (the request is served
// against it in-process); FindUser resolves an account name to the app's user
// object (e.g. login.Builder.FindUserByAccount).
type Config struct {
	Handler  func(mux *http.ServeMux) http.Handler
	FindUser func(account string) (any, error)
	// URIPrefix is the admin's path ("/admin"): a URI of the admin's subpath
	// ("/content/posts") is joined to it. Nil, the URI is served as given.
	URIPrefix func() string
}

// HttpApiCommand runs an HTTP request against the application handler in the same
// process, for use by an operator on the server host.
//
// The request is tagged with web.RequestSourceCLI so handlers can tell it apart
// from network traffic. With --user, it runs as that account through
// login.WithTrustedUser, the in-process equivalent of an authenticated session.
//
// A JSON body of the save of a form — presets_Create, presets_Update — is sent
// as JSON (the presets' forms as JSON, go-rvq/rvq#40), and so asked of the Edit
// (its record's stamp); a key "file:KEY" (a path on disk, or a list of them)
// makes it a multipart body: the JSON in its part "__json", KEY a reference
// to the file's part ({"$file": "file1"}), the file read from disk and left in
// place. A JSON body of another event is flattened into dot/bracket form
// fields (e.g. {"Config":{"TypeID":2}} -> Config.TypeID=2) and sent as
// multipart form data, since it reads form values; there "file:KEY" attaches
// the file as the multipart file field KEY.
//
// In the response, the flash portal (see flashPortalName) is handled specially:
// its snackbar text is stripped of HTML and reported under "flash", and the
// portal is dropped from the encoded response.
//
// A spec may carry "expectedResponse" to assert the result (status code, body
// equal/contains/starts/ends, and required JSON keys); a failed assertion stops
// the run and exits non-zero before the next request.
// httpApiHelp is printed after the usage/flags on `http_api --help`.
const httpApiHelp = `
REQUEST INPUT
  Simple form — a single positional URI (body from --data or piped stdin):
    app http_api --http-method POST --user admin \
      --data '{"Title":"Hi"}' '/admin/posts?__execute_event__=presets_Update'

  JSON form — spec(s) from stdin or FILE(s). A JSON array runs many requests,
  a JSON object runs one; several files are several requests:
    echo '{"login":"admin","method":"POST","uri":"/admin/...","body":{...}}' | app http_api
    app http_api requests.json
    app http_api a.json b.json

SPEC FIELDS (an omitted field falls back to the matching flag)
  login             user login to run the request as (alias: "user")
  method            HTTP method (default GET)
  uri               request URI (required)
  contentType       request Content-Type (default application/json)
  body              request body. Of the save of a form (presets_Create,
                    presets_Update) it is sent as JSON — the record's fields
                    by name, a list editor's items as a list or a patch
                    ($prepend, $append, $update, $remove, $move); see the
                    presets' docs/form-json.md —, answered in JSON
                    ({"data": {"id", "stamp"}} or its errors); the Edit is asked
                    as JSON too (its "stamp": the __formSign of the update):
                      {"file:Cover":"/img.png"}   -> multipart: the JSON in the
                                                     part "__json", Cover a
                                                     {"$file": "file1"} of the
                                                     file read from disk
                    Of another event a JSON body is flattened into form fields:
                      {"Config":{"TypeID":2}}     -> Config.TypeID=2
                      {"Tags":["a","b"]}          -> Tags[0]=a, Tags[1]=b
                      {"file:Cover":"/img.png"}   -> file field "Cover", read from
                                                     disk and left in place
  skipFormSign      true skips the admin form-stamp (optimistic-lock) check, so
                    a save runs without first fetching the rendered signed stamp
  expectedResponse  assertions on the result; the first failure stops the run
                    and exits non-zero (before the next request):
                      status            exact HTTP status code
                      body.equal        response body equals this string
                      body.contains     response body contains this string
                      body.starts       response body starts with this string
                      body.ends         response body ends with this string
                      keys              JSON dot-paths that must exist
                                        (e.g. "response.updatePortals")

OUTPUT
  One result object {status, flash, response} per request (a JSON array input
  yields a JSON array of results). The flash portal text is extracted (HTML
  stripped) into "flash" and that portal is removed from "response".
  --raw prints the untouched response body instead.

REMOTE SERVER
  --remote URL sends the requests to a running server (its address, a path
  included: https://example.com/admin) instead of serving them in-process. The
  URI — of a spec too — is the admin's subpath, joined to it: "/content/posts"
  and "/admin/content/posts" are the same request. The user is the access
  key's: its code goes as a bearer token, read from --token-file FILE, else
  from $HTTP_API_TOKEN (never a flag: it would be seen in the process list).
  --user and skipFormSign are of the in-process mode only.
  ENV: HTTP_API_REMOTE (--remote), HTTP_API_TOKEN_FILE (--token-file),
  HTTP_API_TOKEN (the code).
    app http_api --remote https://example.com/admin --token-file .key \
      --http-method POST --data '{"Title":"Hi"}' '/content/posts?__execute_event__=presets_Update'

EXAMPLE SPEC
  {
    "login": "admin",
    "method": "POST",
    "uri": "/admin/posts?__execute_event__=presets_Update",
    "body": { "Title": "Oi", "file:Cover": "/tmp/capa.png" },
    "expectedResponse": {
      "status": 200,
      "body": { "contains": "salvo" },
      "keys": ["flash", "response.updatePortals"]
    }
  }
`

func HttpApiCommand(cfg Config) *cli.Command {
	var (
		method       string
		userAccount  string
		dataArg      string
		contentType  string
		rawOut       bool
		skipFormSign bool
		remote       string
		tokenFile    string
	)

	return &cli.Command{
		Name:        "http_api",
		Usage:       "URI | [FILE.json...]",
		Description: "runs one or more HTTP requests against the app in the same process",
		New: func(ctx *cli.CommandContext) error {
			fs := ctx.Flags()
			fs.StringVar(&method, "http-method", http.MethodGet, "HTTP method (default for JSON specs)")
			fs.StringVar(&userAccount, "user", "", "account name to run the request as (default for JSON specs)")
			fs.StringVar(&dataArg, "data", "", "request body; '@FILE' reads a file, '@-' or omitted reads piped stdin")
			fs.StringVar(&contentType, "content-type", "application/json", "request Content-Type (default for JSON specs)")
			fs.BoolVar(&rawOut, "raw", false, "print the raw response body without extracting the flash portal")
			fs.BoolVar(&skipFormSign, "skip-form-sign", false, "skip the admin form-stamp (optimistic-lock) check on saves")
			fs.StringVar(&remote, "remote", os.Getenv("HTTP_API_REMOTE"), "address of a running server (https://host/admin) to send the requests to, instead of in-process (env HTTP_API_REMOTE)")
			fs.StringVar(&tokenFile, "token-file", os.Getenv("HTTP_API_TOKEN_FILE"), "with --remote: file with the access key's code (env HTTP_API_TOKEN_FILE; else env HTTP_API_TOKEN, the code)")
			return nil
		},
		Help: func(ctx *cli.CommandContext) error {
			_, err := fmt.Fprint(ctx.Err, httpApiHelp)
			return err
		},
		Run: func(ctx *cli.CommandContext) error {
			o := httpApiOptions{
				method:       strings.ToUpper(method),
				userAccount:  userAccount,
				data:         dataArg,
				contentType:  contentType,
				raw:          rawOut,
				skipFormSign: skipFormSign,
				remote:       remote,
			}
			if remote != "" {
				if userAccount != "" {
					return fmt.Errorf("http_api: --user is of the in-process mode; remotely the user is the access key's")
				}
				token, err := remoteToken(tokenFile)
				if err != nil {
					return err
				}
				o.token = token
			}
			args := ctx.Args
			// A single positional that is not an existing file is the URI: the
			// simple form `http_api [--http-method M] [--user U] URI`.
			if len(args) == 1 && !fileExists(args[0]) {
				o.uri = args[0]
				return runSingle(ctx, cfg, o)
			}
			// Otherwise requests come as JSON from FILE(s) or stdin: a JSON array
			// runs many requests, a JSON object runs one.
			return runFromJSON(ctx, cfg, o, args)
		},
	}
}

type httpApiOptions struct {
	method       string
	userAccount  string
	data         string
	contentType  string
	uri          string
	raw          bool
	skipFormSign bool
	remote       string
	token        string
}

// remoteToken is the access key's code of a remote run: the file's (blanks
// trimmed), else $HTTP_API_TOKEN.
func remoteToken(file string) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("token file: %w", err)
		}
		if t := strings.TrimSpace(string(b)); t != "" {
			return t, nil
		}
		return "", fmt.Errorf("token file %s is empty", file)
	}
	if t := strings.TrimSpace(os.Getenv("HTTP_API_TOKEN")); t != "" {
		return t, nil
	}
	return "", fmt.Errorf("http_api: --remote needs an access key: --token-file FILE or $HTTP_API_TOKEN")
}

// requestSpec is one request described in JSON. It carries everything a request
// needs — the user login, the HTTP method and the URI — so no command flag is
// required; any omitted field falls back to the corresponding flag default.
type requestSpec struct {
	Method           string            `json:"method"`
	URI              string            `json:"uri"`
	Login            string            `json:"login"`
	User             string            `json:"user"` // alias for login
	ContentType      string            `json:"contentType"`
	Body             json.RawMessage   `json:"body"`
	ExpectedResponse *ExpectedResponse `json:"expectedResponse"`
	// SkipFormSign opts this request out of the admin's form-stamp
	// (optimistic-lock) check, so a save can be submitted without first
	// fetching the rendered signed stamp. Only honoured for the in-process CLI.
	SkipFormSign bool `json:"skipFormSign"`
}

// account returns the user login for this spec: "login", or the "user" alias.
func (s requestSpec) account() string {
	return coalesce(s.Login, s.User)
}

// ExpectedResponse validates a served response. Every field set must hold, or
// the command fails (non-zero exit).
type ExpectedResponse struct {
	Status *int       `json:"status"` // exact HTTP status code
	Body   *BodyMatch `json:"body"`   // string checks on the raw response body
	Keys   []string   `json:"keys"`   // dot-paths that must exist in the JSON response
}

// BodyMatch holds the string checks for the response body; each set field must
// hold.
type BodyMatch struct {
	Equal    *string `json:"equal"`
	Contains *string `json:"contains"`
	Starts   *string `json:"starts"`
	Ends     *string `json:"ends"`
}

// DispatchResult is what one served request reports back.
type DispatchResult struct {
	Status   int      `json:"status"`
	URI      string   `json:"uri,omitempty"`
	Flash    []string `json:"flash"`
	Response any      `json:"response,omitempty"`
	Raw      string   `json:"raw,omitempty"`
}

func runSingle(ctx *cli.CommandContext, cfg Config, o httpApiOptions) error {
	if cfg.Handler == nil && o.remote == "" {
		return fmt.Errorf("http_api: no in-process handler configured")
	}

	data := o.data
	if data == "" && (o.method == http.MethodGet || o.method == http.MethodHead) {
		// a GET has no body: a stdin left open (a pipe) is not waited for
		data = "@none"
	}
	rawBody, err := loadHTTPBody(data)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}

	res, err := Serve(ctx.Context, cfg, Dispatch{
		Method:       o.method,
		URI:          o.uri,
		User:         o.userAccount,
		ContentType:  o.contentType,
		RawBody:      rawBody,
		Raw:          o.raw,
		SkipFormSign: o.skipFormSign,
		Remote:       o.remote,
		Token:        o.token,
	})
	if err != nil {
		return err
	}
	res.URI = "" // single mode: the URI is obvious from the invocation
	return writeJSON(ctx.Out, res)
}

func runFromJSON(ctx *cli.CommandContext, cfg Config, o httpApiOptions, files []string) error {
	if cfg.Handler == nil && o.remote == "" {
		return fmt.Errorf("http_api: no in-process handler configured")
	}

	specs, array, err := gatherSpecs(files)
	if err != nil {
		return err
	}
	if len(specs) == 0 {
		return fmt.Errorf("no request given (provide a URI, a JSON file, or JSON on stdin)")
	}

	results := make([]*DispatchResult, 0, len(specs))
	for i, spec := range specs {
		method := strings.ToUpper(coalesce(spec.Method, o.method))
		user := coalesce(spec.account(), o.userAccount)
		ct := coalesce(spec.ContentType, o.contentType)
		if spec.URI == "" {
			return fmt.Errorf("request %d: missing \"uri\"", i)
		}

		var body []byte
		if len(spec.Body) > 0 && !bytes.Equal(bytes.TrimSpace(spec.Body), []byte("null")) {
			body = spec.Body
		}

		res, err := Serve(ctx.Context, cfg, Dispatch{
			Method:       method,
			URI:          spec.URI,
			User:         user,
			ContentType:  ct,
			RawBody:      body,
			Raw:          o.raw,
			SkipFormSign: spec.SkipFormSign || o.skipFormSign,
			Expected:     spec.ExpectedResponse,
			Remote:       o.remote,
			Token:        o.token,
		})
		if err != nil {
			return fmt.Errorf("request %d (%s): %w", i, spec.URI, err)
		}
		if array {
			res.URI = spec.URI
		}
		results = append(results, res)
	}

	// A JSON array of requests reports a JSON array of results; a single JSON
	// object reports a single result object.
	if array {
		return writeJSON(ctx.Out, results)
	}
	return writeJSON(ctx.Out, results[0])
}

// serve builds one request, dispatches it into the app handler in-process, and
// returns the processed result. rawBody is the request body before wire
// encoding: when it is JSON it is flattened into multipart form fields.
// Dispatch describes one request to serve in-process. It is exported so other
// commands can drive the same in-process request flow (see Serve).
type Dispatch struct {
	Method       string
	URI          string
	User         string
	ContentType  string
	RawBody      []byte
	Raw          bool
	SkipFormSign bool
	Expected     *ExpectedResponse
	// Remote is the address of a running server to send the request to
	// (https://host/admin), instead of serving it in-process; Token is the
	// access key's code it carries, as a bearer token.
	Remote string
	Token  string
}

// Serve builds one request from d, dispatches it into the app handler in-process
// (tagging it as CLI-originated, optionally as a trusted user and/or skipping the
// form-stamp check), validates the response against d.Expected, and returns the
// processed result. It is exported for reuse by other in-process commands.
func Serve(baseCtx context.Context, cfg Config, d Dispatch) (*DispatchResult, error) {
	wireBody, wireContentType, err := prepareBody(d.ContentType, d.URI, d.RawBody)
	if err != nil {
		return nil, err
	}

	c := baseCtx
	if c == nil {
		c = context.Background()
	}
	if d.Remote != "" {
		return serveRemote(c, d, wireBody, wireContentType)
	}
	c = web.WithRequestSource(c, web.RequestSourceCLI)
	if d.SkipFormSign {
		c = web.WithSkipFormSign(c)
	}

	if d.User != "" {
		if cfg.FindUser == nil {
			return nil, fmt.Errorf("http_api: --user given but no user finder configured")
		}
		u, err := cfg.FindUser(d.User)
		if err != nil {
			return nil, fmt.Errorf("user %q: %w", d.User, err)
		}
		c = login.WithTrustedUser(c, u)
	}

	var bodyReader io.Reader
	if len(wireBody) > 0 {
		bodyReader = bytes.NewReader(wireBody)
	}

	uri := d.URI
	if cfg.URIPrefix != nil {
		u, err := url.Parse(uri)
		if err != nil {
			return nil, fmt.Errorf("http_api: uri %q: %w", uri, err)
		}
		u.Path, u.RawPath = joinPrefix(cfg.URIPrefix(), u.Path), ""
		uri = u.String()
	}
	req := httptest.NewRequest(d.Method, uri, bodyReader).WithContext(c)
	if wireContentType != "" && len(wireBody) > 0 {
		req.Header.Set("Content-Type", wireContentType)
	}
	if takesFormJSON(d.URI) {
		req.Header.Set("Accept", "application/json")
	}

	rec := httptest.NewRecorder()
	cfg.Handler(http.NewServeMux()).ServeHTTP(rec, req)

	respBody := rec.Body.Bytes()
	respType := rec.Result().Header.Get("Content-Type")

	// Validate before continuing: a failed expectation ends the run with an
	// error (non-zero exit).
	if err := validateResponse(d.Expected, rec.Code, respBody); err != nil {
		return nil, err
	}

	if d.Raw || !isJSONContentType(respType) {
		return &DispatchResult{Status: rec.Code, Raw: string(respBody)}, nil
	}
	return processResponse(rec.Code, respBody), nil
}

// serveRemote sends the request of d to the server d.Remote, as the access key
// d.Token, and returns the processed result as Serve does.
func serveRemote(c context.Context, d Dispatch, wireBody []byte, wireContentType string) (*DispatchResult, error) {
	if d.SkipFormSign {
		return nil, fmt.Errorf("http_api: skipFormSign is of the in-process mode")
	}
	target, err := remoteURL(d.Remote, d.URI)
	if err != nil {
		return nil, err
	}
	var bodyReader io.Reader
	if len(wireBody) > 0 {
		bodyReader = bytes.NewReader(wireBody)
	}
	req, err := http.NewRequestWithContext(c, d.Method, target, bodyReader)
	if err != nil {
		return nil, err
	}
	if wireContentType != "" && len(wireBody) > 0 {
		req.Header.Set("Content-Type", wireContentType)
	}
	if takesFormJSON(d.URI) {
		req.Header.Set("Accept", "application/json")
	}
	if d.Token != "" {
		req.Header.Set("Authorization", "Bearer "+d.Token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if err := validateResponse(d.Expected, resp.StatusCode, respBody); err != nil {
		return nil, err
	}
	if d.Raw || !isJSONContentType(resp.Header.Get("Content-Type")) {
		return &DispatchResult{Status: resp.StatusCode, Raw: string(respBody)}, nil
	}
	return processResponse(resp.StatusCode, respBody), nil
}

// remoteURL joins uri to the server's address base: its path once — a URI
// that already starts with it ("/admin/pages" of https://host/admin) is kept.
func remoteURL(base, uri string) (string, error) {
	b, err := url.Parse(base)
	if err != nil || b.Scheme == "" || b.Host == "" {
		return "", fmt.Errorf("http_api: --remote %q is not an address (https://host/path)", base)
	}
	u, err := url.Parse(uri)
	if err != nil {
		return "", fmt.Errorf("http_api: uri %q: %w", uri, err)
	}
	b.Path, b.RawPath, b.RawQuery, b.Fragment = joinPrefix(b.Path, u.Path), "", u.RawQuery, ""
	return b.String(), nil
}

// joinPrefix is the path p under prefix, once: a p that already starts with
// it is kept.
func joinPrefix(prefix, p string) string {
	prefix = strings.TrimSuffix(prefix, "/")
	p = "/" + strings.TrimPrefix(p, "/")
	if prefix != "" && p != prefix && !strings.HasPrefix(p, prefix+"/") {
		p = prefix + p
	}
	return p
}

// validateResponse checks a served response against expected. It reports the
// first failed check; nil expected always passes.
func validateResponse(expected *ExpectedResponse, status int, respBody []byte) error {
	if expected == nil {
		return nil
	}

	if expected.Status != nil && status != *expected.Status {
		return fmt.Errorf("status = %d, expected %d", status, *expected.Status)
	}

	if b := expected.Body; b != nil {
		s := string(respBody)
		if b.Equal != nil && s != *b.Equal {
			return fmt.Errorf("body != expected (equal)")
		}
		if b.Contains != nil && !strings.Contains(s, *b.Contains) {
			return fmt.Errorf("body does not contain %q", *b.Contains)
		}
		if b.Starts != nil && !strings.HasPrefix(s, *b.Starts) {
			return fmt.Errorf("body does not start with %q", *b.Starts)
		}
		if b.Ends != nil && !strings.HasSuffix(s, *b.Ends) {
			return fmt.Errorf("body does not end with %q", *b.Ends)
		}
	}

	if len(expected.Keys) > 0 {
		var root any
		if err := json.Unmarshal(respBody, &root); err != nil {
			return fmt.Errorf("cannot check keys: response is not JSON: %w", err)
		}
		for _, k := range expected.Keys {
			if !keyExists(root, k) {
				return fmt.Errorf("expected key %q not found in response", k)
			}
		}
	}

	return nil
}

// keyExists reports whether the dot-separated path exists in a decoded JSON
// value, walking object members segment by segment.
func keyExists(root any, path string) bool {
	cur := root
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		v, ok := m[seg]
		if !ok {
			return false
		}
		cur = v
	}
	return true
}

// formJSONEvents are the events of the admin that take a form as JSON —
// the save of the edit and of the new, and the Edit (the record's stamp) —
// (go-rvq/rvq#40; mirrors presets' actions, free of an import cycle).
var formJSONEvents = map[string]bool{"presets_Create": true, "presets_Update": true, "presets_Edit": true}

// takesFormJSON reports whether the request of uri is of an event that
// takes its form as JSON (formJSONEvents): sent as JSON, answered in JSON.
func takesFormJSON(uri string) bool {
	u, err := url.Parse(uri)
	return err == nil && formJSONEvents[u.Query().Get(web.EventFuncIDName)]
}

// prepareBody turns a request body into its wire form. A JSON body of an event
// that takes the form as JSON (takesFormJSON) is sent as JSON — with files,
// multipart (formJSONBody) —; of another, flattened into dot/bracket
// multipart form fields (it reads form values); anything else is sent as-is.
func prepareBody(contentType, uri string, rawBody []byte) (body []byte, wireContentType string, err error) {
	if len(rawBody) == 0 || !isJSONContentType(contentType) {
		return rawBody, contentType, nil
	}
	if takesFormJSON(uri) {
		return formJSONBody(rawBody)
	}
	var decoded any
	if err = json.Unmarshal(rawBody, &decoded); err != nil {
		return nil, "", fmt.Errorf("parse JSON body: %w", err)
	}
	values := url.Values{}
	var files []formFile
	flattenJSON("", decoded, values, &files)
	return encodeMultipart(values, files)
}

// processResponse decodes the JSON EventResponse, lifts the flash portal text out
// (HTML stripped) into Flash and removes that portal from the response.
func processResponse(status int, respBody []byte) *DispatchResult {
	res := &DispatchResult{Status: status, Flash: []string{}}

	var resp map[string]any
	if err := json.Unmarshal(respBody, &resp); err != nil {
		res.Raw = string(respBody)
		return res
	}

	if ups, ok := resp["updatePortals"].([]any); ok {
		kept := make([]any, 0, len(ups))
		for _, up := range ups {
			m, _ := up.(map[string]any)
			if m != nil {
				if name, _ := m["name"].(string); name == flashPortalName {
					if b, _ := m["body"].(string); b != "" {
						if text := stripHTML(b); text != "" {
							res.Flash = append(res.Flash, text)
						}
					}
					continue // remove the flash portal from the response
				}
			}
			kept = append(kept, up)
		}
		if len(kept) == 0 {
			delete(resp, "updatePortals")
		} else {
			resp["updatePortals"] = kept
		}
	}

	res.Response = resp
	return res
}

// flashPortalName mirrors presets.FlashPortalName ("flash"). It is duplicated
// here to keep this command free of an import cycle with the presets package.
const flashPortalName = "flash"

var htmlTagRe = regexp.MustCompile(`(?s)<[^>]*>`)

// stripHTML removes HTML tags and unescapes entities, collapsing whitespace, so
// a rendered flash snackbar becomes its plain message text.
func stripHTML(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

func isJSONContentType(ct string) bool {
	return strings.Contains(strings.ToLower(ct), "json")
}

// loadHTTPBody resolves the --data flag: "@FILE" reads a file, "@-" reads stdin,
// an empty value reads stdin when it is piped (not a terminal), otherwise the
// literal string is the body.
func loadHTTPBody(data string) ([]byte, error) {
	switch {
	case data == "@none":
		return nil, nil
	case data == "@-":
		return io.ReadAll(os.Stdin)
	case strings.HasPrefix(data, "@"):
		return os.ReadFile(data[1:])
	case data != "":
		return []byte(data), nil
	default:
		if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
			return io.ReadAll(os.Stdin)
		}
		return nil, nil
	}
}

// formFile is a multipart file part: the flattened field name and the path on
// disk whose contents are uploaded under it.
type formFile struct {
	Field string
	Path  string
}

const fileKeyPrefix = "file:"

// flattenJSON walks a decoded JSON value into form fields: object members join
// with '.', array elements with '[i]', matching the admin's form field naming.
// A key "file:KEY" with a string value is collected into files as a file part
// (field KEY) instead of a plain form value.
func flattenJSON(prefix string, v any, out url.Values, files *[]formFile) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			name := k
			isFile := false
			if strings.HasPrefix(k, fileKeyPrefix) {
				name = k[len(fileKeyPrefix):]
				isFile = true
			}
			key := name
			if prefix != "" {
				key = prefix + "." + name
			}
			if isFile {
				if p, ok := val.(string); ok {
					*files = append(*files, formFile{Field: key, Path: p})
				} else {
					out.Add(key, fmt.Sprintf("%v", val))
				}
				continue
			}
			flattenJSON(key, val, out, files)
		}
	case []any:
		for i, val := range t {
			flattenJSON(prefix+"["+strconv.Itoa(i)+"]", val, out, files)
		}
	case nil:
		out.Add(prefix, "")
	case bool:
		out.Add(prefix, strconv.FormatBool(t))
	case float64:
		out.Add(prefix, strconv.FormatFloat(t, 'f', -1, 64))
	case string:
		out.Add(prefix, t)
	default:
		out.Add(prefix, fmt.Sprintf("%v", t))
	}
}

// formJSONBody is the JSON of a form as its wire form: as it is, or — with
// "file:KEY" entries (a path on disk) — a multipart body of the JSON (its part
// "__json", each file a reference {"$file": "<part>"} in it) and the files.
func formJSONBody(rawBody []byte) (body []byte, contentType string, err error) {
	d := json.NewDecoder(bytes.NewReader(rawBody))
	d.UseNumber()
	var v any
	if err = d.Decode(&v); err != nil {
		return nil, "", fmt.Errorf("parse JSON body: %w", err)
	}
	var files []formFile
	v, err = formJSONFiles(v, &files)
	if err != nil {
		return nil, "", err
	}
	if len(files) == 0 {
		return rawBody, "application/json", nil
	}
	js, err := json.Marshal(v)
	if err != nil {
		return nil, "", err
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err = mw.WriteField(formJSONPartName, string(js)); err != nil {
		return nil, "", err
	}
	for _, f := range files {
		if err = writeFilePart(mw, f); err != nil {
			return nil, "", err
		}
	}
	if err = mw.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), mw.FormDataContentType(), nil
}

// formJSONPartName mirrors presets.FormJSONPartName.
const formJSONPartName = "__json"

// formJSONFiles is v with each "file:KEY" entry — a path, or a list of them —
// the field KEY of references to parts ({"$file": "file1"}), the files to
// send as those parts appended to files.
func formJSONFiles(v any, files *[]formFile) (any, error) {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if !strings.HasPrefix(k, fileKeyPrefix) {
				x, err := formJSONFiles(val, files)
				if err != nil {
					return nil, err
				}
				out[k] = x
				continue
			}
			name := k[len(fileKeyPrefix):]
			var paths []string
			switch p := val.(type) {
			case string:
				paths = []string{p}
			case []any:
				for _, it := range p {
					s, ok := it.(string)
					if !ok {
						return nil, fmt.Errorf("%s: expected the path of a file", k)
					}
					paths = append(paths, s)
				}
			default:
				return nil, fmt.Errorf("%s: expected the path of a file", k)
			}
			var refs []any
			for _, path := range paths {
				part := fmt.Sprintf("file%d", len(*files)+1)
				*files = append(*files, formFile{Field: part, Path: path})
				refs = append(refs, part)
			}
			if len(refs) == 1 {
				out[name] = map[string]any{"$file": refs[0]}
			} else {
				out[name] = map[string]any{"$file": refs}
			}
		}
		return out, nil
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			x, err := formJSONFiles(val, files)
			if err != nil {
				return nil, err
			}
			out[i] = x
		}
		return out, nil
	}
	return v, nil
}

func encodeMultipart(values url.Values, files []formFile) (body []byte, contentType string, err error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys) // stable output

	for _, k := range keys {
		for _, v := range values[k] {
			if err = mw.WriteField(k, v); err != nil {
				return nil, "", err
			}
		}
	}

	// Read each "file:" entry straight from disk into its multipart part; the
	// source path is left untouched (it is not a temporary upload to clean up).
	for _, f := range files {
		if err = writeFilePart(mw, f); err != nil {
			return nil, "", err
		}
	}

	if err = mw.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), mw.FormDataContentType(), nil
}

func writeFilePart(mw *multipart.Writer, f formFile) error {
	src, err := os.Open(f.Path)
	if err != nil {
		return fmt.Errorf("file field %q: %w", f.Field, err)
	}
	defer src.Close()

	part, err := mw.CreateFormFile(f.Field, filepath.Base(f.Path))
	if err != nil {
		return fmt.Errorf("file field %q: %w", f.Field, err)
	}
	if _, err = io.Copy(part, src); err != nil {
		return fmt.Errorf("file field %q: %w", f.Field, err)
	}
	return nil
}

// gatherSpecs collects request specs from the given JSON files, or from stdin
// when none is given. It also reports whether the requests should be presented
// as an array: a top-level JSON array, or more than one input file, means many.
func gatherSpecs(files []string) (specs []requestSpec, array bool, err error) {
	switch len(files) {
	case 0:
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, false, fmt.Errorf("read stdin: %w", err)
		}
		return parseSpecsMode(data)
	case 1:
		data, err := os.ReadFile(files[0])
		if err != nil {
			return nil, false, fmt.Errorf("read %s: %w", files[0], err)
		}
		specs, array, err := parseSpecsMode(data)
		if err != nil {
			return nil, false, fmt.Errorf("%s: %w", files[0], err)
		}
		return specs, array, nil
	default:
		// Several files are inherently several requests.
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				return nil, false, fmt.Errorf("read %s: %w", f, err)
			}
			s, _, err := parseSpecsMode(data)
			if err != nil {
				return nil, false, fmt.Errorf("%s: %w", f, err)
			}
			specs = append(specs, s...)
		}
		return specs, true, nil
	}
}

// parseSpecsMode decodes a JSON array of request specs (array=true) or a single
// spec object (array=false).
func parseSpecsMode(data []byte) (specs []requestSpec, array bool, err error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, false, nil
	}
	if trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &specs); err != nil {
			return nil, false, fmt.Errorf("parse JSON array of requests: %w", err)
		}
		return specs, true, nil
	}
	var spec requestSpec
	if err := json.Unmarshal(trimmed, &spec); err != nil {
		return nil, false, fmt.Errorf("parse JSON request: %w", err)
	}
	return []requestSpec{spec}, false, nil
}

func fileExists(name string) bool {
	fi, err := os.Stat(name)
	return err == nil && !fi.IsDir()
}

func coalesce(v, fallback string) string {
	if v != "" {
		return v
	}
	return fallback
}

func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
