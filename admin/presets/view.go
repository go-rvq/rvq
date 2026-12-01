package presets

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/account"
)

// A view of the admin named in its address — a workspace's
// (admin/packages/workspace) —: /admin/@<name>/… (after the account's
// /u/N). ServeHTTP takes the segment out of the path (the routes see the
// path without it) and puts the name in the request's context; the links of
// the admin keep it: URIPrefixCtx has it, the links made in the browser get
// it (viewScript), the requests of its page say it (ViewHeader), the
// redirects keep it. What the name is — its menu (MenuView) — is the
// package's that names it.

// ViewHeader is the header a page of a view sends with its requests (its
// events, its portals): the view of a request whose path has no /@name.
const ViewHeader = "X-Rvq-View"

// ViewMark opens the segment of the view in a path: /admin/@name.
const ViewMark = "@"

// viewNameRe is the name of a view: lower case, digits, hyphens.
var viewNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// ValidViewName says name may name a view.
func ValidViewName(name string) bool { return viewNameRe.MatchString(name) }

type viewCtxKey struct{}

// WithView is ctx of the view name.
func WithView(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, viewCtxKey{}, name)
}

// ViewOf is the view of ctx ("" none: the admin as its defaults say).
func ViewOf(ctx context.Context) string {
	name, _ := ctx.Value(viewCtxKey{}).(string)
	return name
}

// SplitView takes the /@name of p, a path under base: the path without it,
// and name ("", false when p has none).
func SplitView(base, p string) (path, name string, ok bool) {
	base = strings.TrimSuffix(base, "/")
	if p != base && !strings.HasPrefix(p, base+"/") {
		return p, "", false
	}
	rest := p[len(base):]
	if !strings.HasPrefix(rest, "/"+ViewMark) {
		return p, "", false
	}
	seg := rest[2:]
	end := strings.IndexByte(seg, '/')
	if end < 0 {
		end = len(seg)
	}
	if !ValidViewName(seg[:end]) {
		return p, "", false
	}
	return base + seg[end:], seg[:end], true
}

// accountSegRe is the /u/N of an account at the start of a path's rest
// (x/account): the view's segment goes after it.
var accountSegRe = regexp.MustCompile(`^/` + account.Segment + `/\d+(?:/|$)`)

// ViewPath is the path p — one under base, an account's /u/N kept first — in
// the view name; any other path, or one of a view already, as it is.
func ViewPath(base, p, name string) string {
	base = strings.TrimSuffix(base, "/")
	if name == "" || (p != base && !strings.HasPrefix(p, base+"/")) {
		return p
	}
	rest := p[len(base):]
	if m := accountSegRe.FindString(rest); m != "" {
		m = strings.TrimSuffix(m, "/")
		base, rest = base+m, rest[len(m):]
	}
	if strings.HasPrefix(rest, "/"+ViewMark) {
		return p
	}
	return base + "/" + ViewMark + name + rest
}

// withView is r with the view its path or its header says, its path without
// it; r when views are off or it says none.
func (b *Builder) withView(r *http.Request) *http.Request {
	if b.menuView == nil {
		return r
	}
	if p, name, ok := SplitView(b.prefix, r.URL.Path); ok {
		u := *r.URL
		u.Path, u.RawPath = p, ""
		r2 := r.Clone(WithView(r.Context(), name))
		r2.URL = &u
		r2.RequestURI = u.RequestURI()
		return r2
	}
	if name := r.Header.Get(ViewHeader); ValidViewName(name) {
		return r.WithContext(WithView(r.Context(), name))
	}
	return r
}

// viewWriter keeps the view in the redirects of the admin it sends.
type viewWriter struct {
	http.ResponseWriter
	base, name string
}

func (w *viewWriter) WriteHeader(code int) {
	if loc := w.Header().Get("Location"); loc != "" && strings.HasPrefix(loc, "/") {
		w.Header().Set("Location", ViewPath(w.base, loc, w.name))
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *viewWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *viewWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// viewScript keeps a page of the view name in it: its links, its history,
// its requests (ViewHeader) — the paths under the admin's prefix (with an
// account's /u/N or not) without a view of their own get /@name.
func viewScript(prefix, name string) h.HTMLComponent {
	return h.Script(fmt.Sprintf(`(function(){
var P=%q,N=%q,H=%q;
if(window.__rvqView)return;
function fix(u){try{var x=new URL(u,location.href);if(x.origin!==location.origin)return u;var p=x.pathname;
if(p!==P&&p.indexOf(P+"/")!==0)return u;var b=P,m=p.slice(P.length).match(/^\/u\/\d+(?=\/|$)/);if(m)b+=m[0];
var r=p.slice(b.length);if(r.indexOf("/@")===0)return u;x.pathname=b+"/@"+N+r;return x.pathname+x.search+x.hash}catch(e){}return u}
function same(u){try{return new URL(u,location.href).origin===location.origin}catch(e){return false}}
window.__rvqView={name:N,fix:fix};
var f=window.fetch;window.fetch=function(i,o){o=o||{};try{var u=typeof i==="string"?i:(i&&i.url)||String(i);
if(same(u)){var hd=new Headers(o.headers||(i instanceof Request?i.headers:undefined));if(!hd.has(H))hd.set(H,N);o.headers=hd}}catch(e){}
return f.call(this,i,o)};
var xo=XMLHttpRequest.prototype.open,xs=XMLHttpRequest.prototype.send;
XMLHttpRequest.prototype.open=function(m,u){this.__rvqViewSame=same(u);return xo.apply(this,arguments)};
XMLHttpRequest.prototype.send=function(){if(this.__rvqViewSame){try{this.setRequestHeader(H,N)}catch(e){}}return xs.apply(this,arguments)};
var ps=history.pushState,rs=history.replaceState;
history.pushState=function(s,t,u){return ps.call(this,s,t,u==null?u:fix(String(u)))};
history.replaceState=function(s,t,u){return rs.call(this,s,t,u==null?u:fix(String(u)))};
document.addEventListener("click",function(e){var a=e.target&&e.target.closest&&e.target.closest("a[href]");if(!a)return;
var v=a.getAttribute("href");if(!v||v.charAt(0)==="#")return;var g=fix(v);if(g!==v)a.setAttribute("href",g)},true);
document.addEventListener("submit",function(e){var fm=e.target;if(!fm||!fm.getAttribute)return;var v=fm.getAttribute("action");
if(v){var g=fix(v);if(g!==v)fm.setAttribute("action",g)}},true);
var here=fix(location.pathname+location.search+location.hash);if(here!==location.pathname+location.search+location.hash)rs.call(history,history.state,"",here);
})();`, strings.TrimSuffix(prefix, "/"), name, ViewHeader))
}

// ViewHomeFunc is where a request of the admin's home (its prefix, no view
// in its path: a login, a link of the top bar, a bookmark) goes: the address
// of a view (its home), "" none — the admin as it is.
type ViewHomeFunc func(r *http.Request) string

// ViewHome sets where the admin's home goes when no view is in its path (the
// defaults of the workspaces).
func (b *Builder) ViewHome(f ViewHomeFunc) *Builder {
	b.viewHome = f
	return b
}

// homeRedirect is the address a request of the admin's home, of no view,
// is sent to (ViewHome): a page opened (not an event, not a portal), "" else.
func (b *Builder) homeRedirect(r *http.Request) string {
	if b.viewHome == nil || r.Method != http.MethodGet || ViewOf(r.Context()) != "" {
		return ""
	}
	if p := strings.TrimSuffix(r.URL.Path, "/"); p != strings.TrimSuffix(b.prefix, "/") {
		return ""
	}
	if r.URL.Query().Has(web.EventFuncIDName) || r.Header.Get(ViewHeader) != "" {
		return ""
	}
	return b.viewHome(r)
}
