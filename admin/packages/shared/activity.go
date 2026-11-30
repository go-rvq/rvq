package shared

import (
	"context"

	"github.com/go-rvq/rvq/admin/activity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ActivityPrefix is the start of the actions of the activity of a sharing
// ("shared:granted"…).
const ActivityPrefix = "shared:"

// LogTo puts each event of the history of a record shared in the admin
// (Install) in its activity (ab): the action ActivityPrefix + the event,
// named as the history names it — on the timeline of the record, beside its
// changes. A record whose model the activity does not log is left out (its
// history keeps it).
func (s *Service) LogTo(ab *activity.Builder) {
	for _, e := range []string{EventConfirmationRequested, EventOwnerConfirmed, EventOwnerRejected, EventConfirmationExpired,
		EventInvited, EventAccepted, EventRejected, EventGranted, EventRoleChangeRequested, EventRoleChanged,
		EventRevoked, EventOwnerTransferRequest, EventOwnerTransferred, EventMemberAdded, EventMemberRemoved} {
		e := e
		activity.RegisterActionLabel(ActivityPrefix+e, func(ctx context.Context) string { return msgs(ctx).EventName(e) })
	}
	s.OnEvent(func(tx *gorm.DB, e *Event) error {
		rec := s.recordOf(tx, e.Resource, e.RecordID)
		if rec == nil {
			return nil
		}
		if _, ok := ab.GetModelBuilder(rec); !ok {
			return nil
		}
		// in tx: the activity kept or undone with the event
		ctx := tx.Statement.Context
		if ctx == nil {
			ctx = context.Background()
		}
		return ab.AddCustomizedRecord(ActivityPrefix+e.Event, false, ab.ContextWithDB(ctx, tx.Session(&gorm.Session{NewDB: true})), rec)
	})
}

// recordOf is the record id of the model shared as resource in the admin
// (Install), read in tx; nil none (not installed, or gone).
func (s *Service) recordOf(tx *gorm.DB, resource, id string) any {
	s.mu.RLock()
	var m *installedModel
	for i := range s.installed {
		if s.installed[i].resource == resource {
			m = &s.installed[i]
			break
		}
	}
	res := s.resources[resource]
	s.mu.RUnlock()
	if m == nil || res == nil {
		return nil
	}
	col := res.IDColumn
	if col == "" {
		col = "id"
	}
	rec := m.mb.NewModel()
	if err := tx.Session(&gorm.Session{NewDB: true}).Where(clause.Eq{Column: clause.Column{Name: col}, Value: id}).
		First(rec).Error; err != nil {
		return nil
	}
	return rec
}
