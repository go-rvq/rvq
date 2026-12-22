package presets

import (
	"context"
	"net/http"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/web"
	. "github.com/go-rvq/rvq/x/ui/vuetify"
)

type breadcrumbsKey string

// BreadcrumbsKey is the context key of the request's breadcrumbs.
const BreadcrumbsKey breadcrumbsKey = "BreadcrumbsKey"

func GetOrInitBreadcrumbs(r *http.Request) (bc *BreadcrumbsBuilder) {
	if bc = GetBreadcrumbs(r); bc == nil {
		bc = &BreadcrumbsBuilder{}
		r2 := r.WithContext(context.WithValue(r.Context(), BreadcrumbsKey, bc))
		*r = *r2
	}
	return bc
}

func GetBreadcrumbs(r *http.Request) *BreadcrumbsBuilder {
	if v := r.Context().Value(BreadcrumbsKey); v != nil {
		return v.(*BreadcrumbsBuilder)
	}
	return nil
}

// Breadcrumb is a step of the trail: its label, its page (URI) and, of a
// step that opens over the page, Click — the JavaScript of a click with Ctrl
// or Cmd (a dialog of the record, of the listing, of the page:
// DetailDialogClick, ListingDialogClick, FrameDialogClick) —; the link stays
// its URI: a plain click goes to it, the middle button opens it in a new tab.
type Breadcrumb struct {
	URI   string
	Label string
	Click string
}

type BreadcrumbsBuilder struct {
	items []*Breadcrumb
	// overHint is what the title of a step that opens over the page adds
	// (Messages.BreadcrumbOpenOver)
	overHint          string
	youAreHereDisable bool
	// current is the label of the page itself, in the place of its title
	// (Current)
	current string
}

// Current is the label of the last step, the page itself, in the place of
// its title (the form of a record: Editar, after the record).
func (b *BreadcrumbsBuilder) Current(label string) *BreadcrumbsBuilder {
	b.current = label
	return b
}

func (b *BreadcrumbsBuilder) YouAreHere(v bool) *BreadcrumbsBuilder {
	b.youAreHereDisable = !v
	return b
}

func (b *BreadcrumbsBuilder) Items() []*Breadcrumb {
	return b.items
}

func (b *BreadcrumbsBuilder) Labels() (s []string) {
	s = make([]string, len(b.items))
	for i, item := range b.items {
		s[i] = item.Label
	}
	return
}

func (b *BreadcrumbsBuilder) Append(item ...*Breadcrumb) {
	b.items = append(b.items, item...)
}

func (b *BreadcrumbsBuilder) Prepend(item ...*Breadcrumb) {
	b.items = append(item, b.items...)
}

func (b *BreadcrumbsBuilder) Empty() bool {
	return len(b.items) == 0
}

// Component is the trail: a compact line under the title — the home an icon,
// the steps quiet links between small chevrons, the page itself last, in
// evidence —; youAreHere names it to who reads the page aloud (aria-label).
func (b *BreadcrumbsBuilder) Component(youAreHere string) h.HTMLComponent {
	var children h.HTMLComponents
	last := len(b.items) - 1
	for i, item := range b.items {
		// the label is text, never a Vue template (v-pre): a record's title
		var comp h.HTMLComponent = h.Span(item.Label).Attr("v-pre", true)
		if i == 0 && item.URI != "" && last > 0 {
			// the home: its icon, its name in its title
			comp = VIcon("mdi-home-outline").Size(SizeSmall)
		}
		if i < last {
			if item.URI != "" {
				a := h.A(comp).Href(item.URI).Class("rvq-breadcrumbs__link").Attr("title", item.Label)
				if item.Click != "" && i > 0 {
					// a plain click goes to the step; with Ctrl (Cmd) alone,
					// it opens over the page (its title says so); the middle
					// button, Shift, the browser's
					a.Attr("@click.ctrl.exact.prevent", item.Click).Attr("@click.meta.exact.prevent", item.Click).
						Attr("data-breadcrumb-dialog", true)
					if b.overHint != "" {
						a.Attr("title", item.Label+" — "+b.overHint)
					}
				}
				comp = a
			} else {
				comp = h.Span("").Children(comp).Class("rvq-breadcrumbs__group")
			}
			children = append(children,
				VBreadcrumbsItem(comp).Class("rvq-breadcrumbs__item"),
				VBreadcrumbsDivider(VIcon("mdi-chevron-right").Size(SizeXSmall)).Class("rvq-breadcrumbs__divider"),
			)
			continue
		}
		children = append(children, VBreadcrumbsItem(comp).Class("rvq-breadcrumbs__item rvq-breadcrumbs__current").
			Active(true).Attr("aria-current", "page"))
	}
	crumbs := VBreadcrumbs(children...).Class("flex-wrap rvq-presets-breadcrumbs").Density(DensityCompact)
	if !b.youAreHereDisable && youAreHere != "" {
		crumbs.Attr("aria-label", youAreHere)
	}
	return h.Nav(crumbs).Class("rvq-presets-breadcrumbs-wraper")
}

// menuGroupsOf are the menu groups of mb — its group and the ones above it
// —, from the outer.
func menuGroupsOf(mb *ModelBuilder) []*MenuGroupBuilder {
	if mb == nil {
		return nil
	}
	if g := mb.MenuGroup(); g != nil {
		return append(g.Ancestors(), g)
	}
	return nil
}

// appendMenuGroups appends to bc the menu groups of mb that its parent has
// not (a child of the organization in Financeiro: Financeiro, between the
// organization and it), each a link to its page — of the record parentID
// of the parent (its parents parentParents).
func appendMenuGroups(ctx *web.EventContext, bc *BreadcrumbsBuilder, parent, mb *ModelBuilder, parentID string, parentParents IDSlice) {
	have := map[*MenuGroupBuilder]bool{}
	for _, g := range menuGroupsOf(parent) {
		have[g] = true
	}
	for _, g := range menuGroupsOf(mb) {
		if !have[g] {
			label, href := g.TTitle(ctx.Context()), g.recordHref(parent, parentID, parentParents)
			bc.Append(&Breadcrumb{Label: label, URI: href, Click: trailPageClick(g.recordPage(parent), href, label)})
		}
	}
}

// trailPageClick is the click of a step to a page at href (pageClick), none
// with no address.
func trailPageClick(page *HttpPageBuilder, href, label string) string {
	if href == "" {
		return ""
	}
	return pageClick(page, href, label)
}

// appendRootGroups appends to bc the group g and the ones above it, each a
// link to its page (rootHref).
func appendRootGroups(ctx *web.EventContext, bc *BreadcrumbsBuilder, g *MenuGroupBuilder) {
	if g == nil {
		return
	}
	for _, g := range append(g.Ancestors(), g) {
		label, href := g.TTitle(ctx.Context()), g.rootHref()
		bc.Append(&Breadcrumb{Label: label, URI: href, Click: trailPageClick(g.rootPage(), href, label)})
	}
}

func AddModelsTreeToBreadcrumb(rooted bool, ctx *web.EventContext, parents []*ModelBuilder, parentsID IDSlice, bc *BreadcrumbsBuilder) (records []any, err error) {
	parentsIDPtr := web.GetContextValuer(context.WithValue(ctx.R.Context(), ParentsModelIDKey, parentsID), ParentsModelIDKey)
	records = make([]any, len(parentsID))

	if rooted {
		appendRootGroups(ctx, bc, parents[0].MenuGroup())
	}

	for i, id := range parentsID {
		if i > 0 {
			appendMenuGroups(ctx, bc, parents[i-1], parents[i], parentsID[i-1].String(), parentsID[:i-1])
		}
		if parents[i].singleton {
			label, href := parents[i].TTitle(ctx.Context()), parents[i].modelInfo.ListingHref(parentsID[:i]...)
			bc.Append(&Breadcrumb{Label: label, URI: href, Click: FrameDialogClick(href, label)})
		} else {
			bc.Append(&Breadcrumb{
				Label: parents[i].TTitlePlural(ctx.Context()),
				URI:   parents[i].modelInfo.ListingHref(parentsID[:i]...),
				Click: parents[i].listingClick(ctx, parentsID[:i]...),
			})

			var (
				r     = parents[i].NewModel()
				label string
			)

			id.SetTo(r)

			parentsIDPtr.Set(parentsID[:i])
			if label, err = parents[i].RecordTitleFetch(r, ctx); err != nil {
				return
			}

			bc.Append(&Breadcrumb{
				Label: label,
				URI:   parents[i].Info().DetailingHref(id.String(), parentsID[:i]...),
				Click: parents[i].detailClick(ctx, id.String(), label, parentsID[:i]...),
			})

			records[i] = r
		}
	}

	return
}
