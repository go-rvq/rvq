package presets

import (
	"errors"
	"net/http"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
)

func (d *DetailingBuilder) setupPagesRegistrator() {
	d.pagesRegistrator = NewPagesRegistrator(
		d.mb.p,
		func() string {
			return d.mb.itemRoutePath
		},
		func(pf web.PageFunc, do DoPageBuilder) http.Handler {
			return d.mb.p.Wrap(pf, do)
		},
		RequestPermVerifierFunc(func(r *http.Request) *perm.Verifier {
			// the record of the page: put in the context by its page func, or,
			// for a plain handler, the one of the path
			mid, ok := r.Context().Value(ModelIDKey).(model.ID)
			if !ok {
				mid, _ = d.mb.ParseRecordID(r.PathValue(ParamID))
			}
			parents, ok := r.Context().Value(ParentsModelIDKey).(model.IDSlice)
			if !ok {
				parents = ParentsModelID(r)
			}
			return d.mb.permissioner.Reader(r, mid, parents...)
		}),
	).
		Model(d.mb).
		// the record of a page (RecordLayout's fetch): the detail's fetch,
		// read when asked — it is set after
		FetchFunc(func(obj interface{}, id ID, ctx *web.EventContext) error {
			return d.GetFetchFunc()(obj, id, ctx)
		}).
		LayoutFunc(func(config *LayoutConfig, f func(ctx *web.EventContext) (r web.PageResponse, err error)) web.PageFunc {
			return d.mb.p.detailLayoutFunc(d.mb.BindPageFunc(f), config)
		}).
		RecordIdLayoutFunc(func(config *LayoutConfig, f func(ctx *web.EventContext) (r web.PageResponse, err error)) web.PageFunc {
			return d.mb.p.detailLayoutFunc(d.mb.BindPageFunc(func(ctx *web.EventContext) (r web.PageResponse, err error) {
				var mid ID

				if !d.mb.singleton {
					id := ctx.Param(ParamID)

					if id == "" {
						err = MustGetMessages(ctx.Context()).ErrEmptyParamID
						return
					}

					if mid, err = d.mb.ParseRecordID(id); err != nil {
						return
					}

					parentsID := ParentsModelID(ctx.R)

					if !IsSkipAutoBreadcrumb(ctx) {
						var (
							bc     = GetOrInitBreadcrumbs(ctx.R)
							record = d.mb.NewModel()
							label  string
						)

						mid.SetTo(record)

						if label, err = d.mb.RecordTitleFetch(record, ctx); err != nil {
							return
						}

						href := d.mb.Info().DetailingHref(mid.String(), parentsID...)
						bc.Append(&Breadcrumb{
							Label: label,
							URI:   href,
							Click: d.mb.detailClick(ctx, mid.String(), label, parentsID...),
						})
						d.appendPagePath(ctx, bc, href)
					}
				}

				ctx.WithContextValue(ModelIDKey, mid)

				return f(ctx)
			}), config)
		})
}

// appendPagePath appends to bc the steps of the path of the page of the
// record (its detail at href) between the record and the page — the
// page itself the layout's —, as its URI says them
// (…/projetos/{p}/finance/relatorios/saldos: Financeiro, Relatórios): a page
// of the record there, a link to it; a group of pages of the record chosen
// in the menu of that name (MenuRecordPageGroup), its title; another, none.
func (d *DetailingBuilder) appendPagePath(ctx *web.EventContext, bc *BreadcrumbsBuilder, href string) {
	rest, ok := strings.CutPrefix(ctx.R.URL.Path, href+"/")
	if !ok {
		return
	}
	segs := strings.Split(strings.Trim(rest, "/"), "/")
	// the pages the one shown is under (SubPage) are its own trail's
	under := map[*HttpPageBuilder]bool{}
	if shown := d.pagesRegistrator.GetHttpPage("/" + strings.Join(segs, "/")); shown != nil {
		for p := shown.parent; p != nil; p = p.parent {
			under[p] = true
		}
	}
	for i := 1; i < len(segs); i++ {
		sub := "/" + strings.Join(segs[:i], "/")
		if page := d.pagesRegistrator.GetHttpPage(sub); page != nil {
			if under[page] {
				continue
			}
			label := page.TTitle(ctx.Context())
			bc.Append(&Breadcrumb{Label: label, URI: href + sub, Click: trailPageClick(page, href+sub, label)})
			continue
		}
		for _, pg := range d.mb.MenuRecordSelectorConfig().PageGroups {
			if pg.Name != segs[i-1] {
				continue
			}
			label := pg.Name
			if pg.Title != nil {
				label = pg.Title(ctx.Context())
			}
			bc.Append(&Breadcrumb{Label: label})
			break
		}
	}
}

func (b *DetailingBuilder) PagesRegistrator() *PagesRegistrator {
	return b.pagesRegistrator
}

func (b *DetailingBuilder) BuildPage(vf *perm.PermVerifierBuilder, builder func(ctx *web.EventContext, obj any, mid model.ID) (r web.PageResponse, err error)) func(ctx *web.EventContext) (r web.PageResponse, err error) {
	if vf == nil {
		vf = perm.PermVerifier()
	}
	return b.mb.BindPageFunc(func(ctx *web.EventContext) (r web.PageResponse, err error) {
		var mid ID

		obj := b.mb.NewModel()
		msgr := MustGetMessages(ctx.Context())

		if !b.mb.singleton {
			id := ctx.Param(ParamID)
			if id == "" {
				err = msgr.ErrEmptyParamID
				return
			}

			if mid, err = b.mb.ParseRecordID(id); err != nil {
				return
			}
		}

		v := vf.Build(b.mb.permissioner.Reader(ctx.R, mid, ParentsModelID(ctx.R)...))

		if v.Denied() {
			r.Body = h.Div(h.Text(MustGetMessages(ctx.Context()).ErrPermissionDenied.Error()))
			return
		}

		err = b.GetFetchFunc()(obj, mid, ctx)
		if err != nil {
			if errors.Is(err, ErrRecordNotFound) {
				return b.mb.p.DefaultNotFoundPageFunc(ctx)
			}
			return
		}

		return builder(ctx, obj, mid)
	})
}
