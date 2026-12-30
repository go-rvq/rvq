package admin

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/go-rvq/rvq/admin/presets"
)

type onlyKeyConf struct {
	ID   uint `gorm:"primarykey"`
	Mode string
	On   bool
}

type onlyKeyDoc struct {
	ID     uint `gorm:"primarykey"`
	Title  string
	ConfID *uint
	Conf   *onlyKeyConf
}

// A record inside the record made with nothing said in it is no difference from
// none; once something is said, it is one.
func TestRecordOfOnlyKey(t *testing.T) {
	for name, c := range map[string]struct {
		conf onlyKeyConf
		want []string
	}{
		"nothing said": {onlyKeyConf{}, []string{"Title"}},
		"a text":       {onlyKeyConf{Mode: "all"}, []string{"Conf", "Title"}},
		"a switch":     {onlyKeyConf{On: true}, []string{"Conf", "Title"}},
	} {
		t.Run(name, func(t *testing.T) {
			d := &onlyKeyDoc{Title: "t1"}
			g := openGuard(t, d, func(b *presets.Builder, mb *presets.ModelBuilder) {
				in := b.Model(&onlyKeyConf{})
				mb.Editing("Title", "Conf")
				mb.Editing().Field("Conf").Nested(presets.NestedStruct(in,
					presets.NewFieldsBuilder(b).Model(&onlyKeyConf{}).Defaults(presets.NewFieldDefaults(presets.WRITE)).Only("Mode", "On")))
			}, func() {
				*d = onlyKeyDoc{ID: d.ID, Title: "t2"}
			})
			compare, _, err := g.mh.revertCompare(g.ctx(nil))
			if err != nil {
				t.Fatal(err)
			}
			// the current one has it, made with its key
			conf := c.conf
			conf.ID = 7
			raw, _ := json.Marshal(conf)
			compare.left.snap["Conf"], compare.left.obj.(*onlyKeyDoc).Conf = raw, &conf
			var got []string
			for _, e := range compare.entries([]string{"Title", "Conf"}) {
				got = append(got, e.field)
			}
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("%v, want %v", got, c.want)
			}
		})
	}
}
