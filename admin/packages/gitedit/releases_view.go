package gitedit

import (
	"context"
	"fmt"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/perm"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// ActionRollback makes the site serve a release kept (a repository by
// releases): its own permission.
const ActionRollback = "Rollback"

// releasesPortal is the portal of the tab of the releases: drawn again by a
// rollback; nested in the base of the page (presets.PortalsOf).
func releasesPortal(ctx *web.EventContext) string {
	return presets.PortalsOf(ctx).New("gitEditReleases")
}

// releasesView is the tab of the releases (a repository by releases): each
// kept — its commit, who made it, since when it is served —, the current
// marked, a button to go back to each other one.
func (b *Builder) releasesView(ctx *web.EventContext, m *Messages) h.HTMLComponent {
	rel := b.Repo.Releases
	list, err := rel.List()
	if err != nil {
		return h.P(h.Text(err.Error())).Class("text-error")
	}
	mayRollback := true
	if ver := b.page.Page().ActionVerifier(ctx.R, presets.ActionPerm(ActionRollback)); ver != nil {
		mayRollback = ver.Allowed()
	}
	var items []h.HTMLComponent
	for _, r := range list {
		title, sub := r.Commit[:7], r.Commit[:7]
		if out, err := b.Repo.site(ctx.Context(), "log", "-1", "--format=%H%x1f%h%x1f%an%x1f%ae%x1f%aI%x1f%s", r.Commit); err == nil {
			if cs := parseLog(out); len(cs) == 1 {
				c := cs[0]
				title = c.Subject
				sub = c.Short + " · " + c.Author + " · " + presets.InTimeLocation(ctx, c.Date).Format("2006-01-02 15:04")
			}
		}
		if !r.At.IsZero() {
			sub += " · " + fmt.Sprintf(m.ReleaseAt, presets.InTimeLocation(ctx, r.At).Format("2006-01-02 15:04"))
		}
		var end h.HTMLComponent
		switch {
		case r.Current:
			end = v.VChip(h.Text(m.ReleaseCurrent)).Color("success").Size(v.SizeSmall).Attr("data-release-current", true)
		case mayRollback:
			end = v.VBtn(m.RollbackAction).PrependIcon("mdi-history").Variant(v.VariantTonal).Size(v.SizeSmall).
				Attr("data-rollback", r.Commit).
				Attr("@click", b.actionOnClick(ctx, ActionRollback, "gitEditAction", "commit", r.Commit))
		}
		items = append(items, v.VListItem(
			v.VListItemTitle(h.Text(title)),
			v.VListItemSubtitle(h.Text(sub)),
			web.Slot(end).Name(v.VSlotAppend),
		).Attr("data-release", r.Commit))
	}
	var body h.HTMLComponent = h.P(h.Text(m.NoReleases)).Class("text-medium-emphasis")
	if len(items) > 0 {
		body = v.VList(items...).Density(v.DensityCompact)
	}
	var behind h.HTMLComponent
	if cur, _ := rel.Current(); cur != "" {
		if head, _ := b.Repo.Head(ctx.Context()); head != "" && head != cur {
			behind = v.VAlert(h.Text(fmt.Sprintf(m.ReleaseBehind, head[:7]))).Type("info").Variant(v.VariantTonal).
				Density(v.DensityCompact).Class("mb-3").Attr("data-release-behind", true)
		}
	}
	return v.VCard(
		v.VCardText(
			h.P(h.Text(fmt.Sprintf(m.ReleasesHint, rel.keep()))).Class("mb-3 text-medium-emphasis"),
			behind,
			body,
		),
	).Variant(v.VariantOutlined)
}

// setupRollback is the action that makes the site serve a release kept,
// one at a time with a publishing (Repo.Lock); the tab drawn again.
func (b *Builder) setupRollback(pg *presets.PageBuilder) {
	pg.Action(ActionRollback).SetVerifier(func(ctx *web.EventContext) *perm.Verifier {
		return b.page.Page().ActionVerifier(ctx.R, presets.ActionPerm(ActionRollback))
	}).Icon("mdi-history").
		SetI18nLabel(func(ctx context.Context) string { return b.msgs(ctx).RollbackAction }).
		UpdateFunc(func(_ string, ctx *web.EventContext) error {
			if b.Repo.Releases == nil {
				return ErrNoRelease
			}
			commit := ctx.R.FormValue("commit")
			b.Repo.Lock()
			err := b.Repo.Releases.Rollback(commit)
			b.Repo.Unlock()
			if err != nil {
				return err
			}
			m := b.msgs(ctx.Context())
			ctx.Flash = fmt.Sprintf(m.RolledBack, commit[:7])
			if ctx.Resp != nil {
				ctx.Resp.UpdatePortals = append(ctx.Resp.UpdatePortals,
					&web.PortalUpdate{Name: releasesPortal(ctx), Body: b.releasesView(ctx, m)})
			}
			return nil
		})
}
