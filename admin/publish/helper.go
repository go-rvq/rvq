package publish

import (
	"github.com/go-rvq/rvq/admin/presets"
)

// notDeleted refuses a deleted record (presets.ModelBuilder.IsDeleted): in
// the trash, it is not published, unpublished, scheduled nor renamed.
func notDeleted(mb *presets.ModelBuilder, obj any) error {
	if mb.IsDeleted(obj) {
		return presets.ErrUpdateRecordNotAllowed
	}
	return nil
}
