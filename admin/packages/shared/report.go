package shared

import (
	"context"
	"net/url"
	"sort"
	"strings"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/web"
	vx "github.com/go-rvq/rvq/x/ui/vuetifyx"
	"gorm.io/gorm"
)

// ReportModelID is the id of the model of the report of the events of the
// sharings (InstallReport): its permissions, its item of the menu.
const ReportModelID = "shared_events"

// reportUser is the user of the request of the report (currentUser; a test
// gives its own).
var reportUser = currentUser

// paramWithMe is the query of the tab of the events of the user (done by
// them, or given to them or to their groups).
const paramWithMe = "with_me"

// InstallReport puts in pb the report of the history of every sharing: its
// events, the newest first — by period, event, model and who did it; the tab
// "With me", the events of the user (done by them, or given to them or to a
// group of theirs) —, the detail of each one (the role and the actions
// before and after, where it came from). Nobody edits, creates or deletes
// them. To who may list its model (ReportModelID); where it goes in the
// menu is the application's.
func (s *Service) InstallReport(pb *presets.Builder) *presets.ModelBuilder {
	mb := pb.Model(&Event{}, presets.ModelConfig().SetId(ReportModelID),
		presets.ModelBuilderOptionFunc(func(mb *presets.ModelBuilder) { mb.SetModuleKey(I18nSharedKey) })).
		URIName("shared-events").
		MenuIcon("mdi-share-variant-outline").
		GlobalSearch(false)
	mb.SetLabel("SharingEvent").SetPluralLabel("SharingEvents")
	mb.SetEditingDisabled(true).SetCreatingDisabled(true).SetDeletingDisabled(true)

	l := mb.Listing("At", "Event", "Resource", "RecordID", "Subject", "Role", "By").OrderBy("at DESC")
	td := func(f func(e *Event, ctx *web.EventContext) h.HTMLComponent) presets.FieldComponentFunc {
		return func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			return h.Td(f(field.Obj.(*Event), ctx))
		}
	}
	l.Field("At").ComponentFunc(td(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
		return plainText(presets.InTimeLocation(ctx, e.At).Format("2006-01-02 15:04"))
	}))
	l.Field("Event").ComponentFunc(td(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
		return plainText(msgs(ctx.Context()).EventName(e.Event))
	}))
	l.Field("Resource").ComponentFunc(td(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
		return plainText(s.resourceTitle(ctx.Context(), e.Resource))
	}))
	l.Field("RecordID").ComponentFunc(td(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
		return s.recordLink(ctx, e)
	}))
	l.Field("Subject").ComponentFunc(td(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
		return plainText(s.subjectText(ctx.Context(), e.Subject))
	}))
	l.Field("Role").ComponentFunc(td(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
		return plainText(s.roleChange(ctx.Context(), e))
	}))
	l.Field("By").ComponentFunc(td(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
		return plainText(s.byText(ctx.Context(), e.By))
	}))

	// the tab of the user: what they did, what was given to them or to their
	// groups
	l.FilterTabsFunc(func(ctx *web.EventContext) []*presets.FilterTab {
		m := msgs(ctx.Context())
		return []*presets.FilterTab{
			{Label: m.SharingEventsAll, Query: url.Values{paramWithMe: []string{}}},
			{Label: m.SharingEventsWithMe, Query: url.Values{paramWithMe: []string{"1"}}},
		}
	})
	l.WrapSearchFunc(func(in presets.SearchFunc) presets.SearchFunc {
		return func(model interface{}, params *presets.SearchParams, ctx *web.EventContext) (interface{}, int, error) {
			// the tab's query, as the listing writes it (f_<key>)
			if q := ctx.R.URL.Query(); q.Get("f_"+paramWithMe) == "1" || q.Get(paramWithMe) == "1" {
				me := reportUser(ctx.R)
				subs := []string{UserSubject(me)}
				for _, g := range s.o.Users.Groups(ctx.R.Context(), me) {
					subs = append(subs, GroupSubject(g))
				}
				params.SQLConditions = append(params.SQLConditions,
					&presets.SQLCondition{Query: "(actor = ? OR subject IN ?)", Args: []interface{}{me, subs}})
			}
			return in(model, params, ctx)
		}
	})
	l.FilterDataFunc(func(ctx *web.EventContext) vx.FilterData {
		m := msgs(ctx.Context())
		var events []*vx.SelectItem
		for _, e := range []string{EventConfirmationRequested, EventOwnerConfirmed, EventOwnerRejected, EventConfirmationExpired,
			EventInvited, EventAccepted, EventRejected, EventGranted, EventRoleChangeRequested, EventRoleChanged,
			EventRevoked, EventOwnerTransferRequest, EventOwnerTransferred, EventMemberAdded, EventMemberRemoved} {
			events = append(events, &vx.SelectItem{Text: m.EventName(e), Value: e})
		}
		var models []*vx.SelectItem
		for _, r := range s.installedResources() {
			models = append(models, &vx.SelectItem{Text: s.resourceTitle(ctx.Context(), r), Value: r})
		}
		var users []*vx.SelectItem
		for _, u := range s.listUsers(ctx.R.Context()) {
			users = append(users, &vx.SelectItem{Text: u.Title, Value: u.Value})
		}
		return []*vx.FilterItem{
			{Key: "at", Label: m.SharingEventAt, ItemType: vx.ItemTypeDatetimeRange, SQLCondition: `at %s ?`},
			{Key: "event", Label: m.SharingEventEvent, ItemType: vx.ItemTypeSelect, SQLCondition: `event %s ?`, Options: events},
			{Key: "resource", Label: m.SharingEventResource, ItemType: vx.ItemTypeSelect, SQLCondition: `resource %s ?`, Options: models},
			{Key: "actor", Label: m.SharingEventBy, ItemType: vx.ItemTypeSelect, SQLCondition: `actor %s ?`, Options: users},
		}
	})

	d := mb.Detailing("At", "Event", "Resource", "RecordID", "Subject", "Role", "Actions", "By", "IP", "UserAgent", "Note")
	ro := func(f func(e *Event, ctx *web.EventContext) h.HTMLComponent) presets.FieldComponentFunc {
		return func(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
			c := f(field.Obj.(*Event), ctx)
			if c == nil {
				return nil
			}
			return vx.VXReadonlyField(c).Label(field.Label)
		}
	}
	text := func(f func(e *Event, ctx *web.EventContext) string) presets.FieldComponentFunc {
		return ro(func(e *Event, ctx *web.EventContext) h.HTMLComponent {
			if v := f(e, ctx); v != "" {
				return plainText(v)
			}
			return nil
		})
	}
	d.Field("At").ComponentFunc(text(func(e *Event, ctx *web.EventContext) string {
		return presets.InTimeLocation(ctx, e.At).Format("2006-01-02 15:04:05")
	}))
	d.Field("Event").ComponentFunc(text(func(e *Event, ctx *web.EventContext) string { return msgs(ctx.Context()).EventName(e.Event) }))
	d.Field("Resource").ComponentFunc(text(func(e *Event, ctx *web.EventContext) string { return s.resourceTitle(ctx.Context(), e.Resource) }))
	d.Field("RecordID").ComponentFunc(ro(func(e *Event, ctx *web.EventContext) h.HTMLComponent { return s.recordLink(ctx, e) }))
	d.Field("Subject").ComponentFunc(text(func(e *Event, ctx *web.EventContext) string { return s.subjectText(ctx.Context(), e.Subject) }))
	d.Field("Role").ComponentFunc(text(func(e *Event, ctx *web.EventContext) string { return s.roleChange(ctx.Context(), e) }))
	d.Field("Actions").ComponentFunc(text(func(e *Event, _ *web.EventContext) string {
		before, after := strings.Join(e.ActionsBefore, ", "), strings.Join(e.ActionsAfter, ", ")
		if before == "" || before == after {
			return after
		}
		return before + " → " + after
	}))
	d.Field("By").ComponentFunc(text(func(e *Event, ctx *web.EventContext) string { return s.byText(ctx.Context(), e.By) }))
	d.Field("IP").ComponentFunc(text(func(e *Event, _ *web.EventContext) string { return e.IP }))
	d.Field("UserAgent").ComponentFunc(text(func(e *Event, _ *web.EventContext) string { return e.UserAgent }))
	d.Field("Note").ComponentFunc(text(func(e *Event, ctx *web.EventContext) string {
		// a member who joined or left: their name
		if strings.HasPrefix(e.Note, SubjectUser) || strings.HasPrefix(e.Note, SubjectGroup) {
			return s.subjectText(ctx.Context(), e.Note)
		}
		return e.Note
	}))
	return mb
}

// installedResources are the resources of the models shared in the admin,
// in order.
func (s *Service) installedResources() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []string
	for _, m := range s.installed {
		out = append(out, m.resource)
	}
	sort.Strings(out)
	return out
}

// installedByResource is the model shared as resource (nil none).
func (s *Service) installedByResource(resource string) *presets.ModelBuilder {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.installed {
		if m.resource == resource {
			return m.mb
		}
	}
	return nil
}

// resourceTitle is the name of the model of the resource (its title); the
// resource itself, of none.
func (s *Service) resourceTitle(ctx context.Context, resource string) string {
	if mb := s.installedByResource(resource); mb != nil {
		return mb.TTitle(ctx)
	}
	return resource
}

// recordLink is the record of the event: its label (Resource.Label, else
// its id), a link to its detail when its model has no parents (one under
// another is reached by its parent's); one that is no more (a label of
// none), its id said removed.
func (s *Service) recordLink(ctx *web.EventContext, e *Event) h.HTMLComponent {
	label := e.RecordID
	s.mu.RLock()
	res := s.resources[e.Resource]
	s.mu.RUnlock()
	if res != nil && res.Label != nil {
		l := res.Label(ctx.R.Context(), s.o.DB.WithContext(ctx.R.Context()).Session(&gorm.Session{NewDB: true}), e.RecordID)
		if l == "" {
			// no more: its id, said removed (its events kept)
			return h.Span("").Children(plainText(e.RecordID+" "), h.I(msgs(ctx.Context()).SharingEventGone)).Class("text-medium-emphasis")
		}
		label = l
	}
	mb := s.installedByResource(e.Resource)
	if mb == nil || len(mb.Parents()) > 0 || !mb.Info().HasDetailing() {
		return plainText(label)
	}
	return h.A(plainText(label)).Href(mb.Info().DetailingHref(e.RecordID))
}

// subjectText is the name of the subject (a user, a group), "" of none.
func (s *Service) subjectText(ctx context.Context, subject string) string {
	if subject == "" {
		return ""
	}
	return s.subjectName(ctx, subject)
}

// byText is the name of who did it, "" of no one.
func (s *Service) byText(ctx context.Context, by string) string {
	if by == "" {
		return ""
	}
	return s.o.Users.Name(ctx, by)
}

// roleChange is the role of the event: the one after, the one before → the
// one after when it changed.
func (s *Service) roleChange(ctx context.Context, e *Event) string {
	name := func(id string) string {
		var t ShareTemplate
		if err := s.o.DB.WithContext(ctx).Session(&gorm.Session{NewDB: true}).First(&t, "id = ?", id).Error; err != nil {
			return ""
		}
		return t.Name
	}
	after := ""
	if e.RoleAfter != nil {
		after = name(e.RoleAfter.String())
	}
	if e.RoleBefore != nil {
		if before := name(e.RoleBefore.String()); before != "" && before != after {
			return before + " → " + after
		}
	}
	return after
}

// plainText is a text of the report — a record's name, a user's, a note,
// a user agent: of others, any of them — drawn as text, never a Vue
// template (v-pre).
func plainText(s string) h.HTMLComponent {
	return h.Span(s).Attr("v-pre", true)
}
