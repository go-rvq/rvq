package admin

// The examples of docs/JSON_FIELDS.md: what the guide shows is what runs here
// (TestJSONFieldGuide).

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	h "github.com/go-rvq/htmlgo"
	"github.com/go-rvq/rvq/admin/model"
	"github.com/go-rvq/rvq/admin/presets"
	"github.com/go-rvq/rvq/admin/presets/fields/schemaform"
	"github.com/go-rvq/rvq/admin/presets/gorm2op"
	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/x/i18n"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Delivery struct {
	Carrier string
	Days    int
	Free    bool
	Stops   []Stop
	Label   DeliveryLabel
}

type Stop struct{ City string }

// DeliveryLabel is one value: its file and its words go together.
type DeliveryLabel struct{ File, Alt string }

// MarshalJSON makes it one: a type that writes itself is not told apart.
func (l DeliveryLabel) MarshalJSON() ([]byte, error) {
	type plain DeliveryLabel
	return json.Marshal(plain(l))
}

type Product struct {
	ID       uint `gorm:"primarykey"`
	Name     string
	Delivery Delivery `gorm:"serializer:json"`
}

func deliverySchema() *schemaform.Schema {
	return &schemaform.Schema{Fields: []*schemaform.Field{
		{Name: "Carrier", Type: schemaform.DefaultType},
		{Name: "Days", Type: "int"},
		{Name: "Free", Type: "bool"},
		{Name: "Stops", Type: schemaform.FormType, Schema: &schemaform.Schema{
			Slice:  true,
			Fields: []*schemaform.Field{{Name: "City", Type: schemaform.DefaultType}},
		}},
		{Name: "Label", Type: schemaform.DefaultType},
	}}
}

func deliveryForm() *schemaform.Builder {
	return schemaform.New().FieldInfo(func(ctx *web.EventContext, path string) schemaform.FieldInfo {
		return schemaform.FieldInfo{Label: map[string]string{
			"Carrier": "Carrier name", "Days": "Days to deliver", "Free": "Free shipping",
			"Stops": "Stops on the way", "Stops.City": "City", "Label": "Shipping label",
		}[path]}
	})
}

func deliveryPath(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
	d, ok := field.Value().(Delivery)
	if !ok {
		return nil
	}
	return deliveryForm().PathNode(ctx, deliverySchema(), jsonMap(d))
}

// jsonMap is v by the keys its JSON has.
func jsonMap(v any) map[string]any {
	out := map[string]any{}
	if raw, err := json.Marshal(v); err == nil {
		_ = json.Unmarshal(raw, &out)
	}
	return out
}

func deliveryInput(field *presets.FieldContext, ctx *web.EventContext) h.HTMLComponent {
	d, _ := field.Value().(Delivery)
	return v.VTextField().Label("Carrier name").Attr(web.VField(field.FormKey+".Carrier", d.Carrier)...)
}

// deliverySetter reads the keys of the form of the field: those posted alone.
func deliverySetter(obj any, field *presets.FieldContext, ctx *web.EventContext) error {
	d := &obj.(*Product).Delivery
	for key, to := range map[string]*string{
		".Carrier":    &d.Carrier,
		".Label.File": &d.Label.File,
		".Label.Alt":  &d.Label.Alt,
	} {
		if ctx.R.Form.Has(field.FormKey + key) {
			*to = ctx.R.Form.Get(field.FormKey + key)
		}
	}
	return nil
}

// In the form of the model.
func deliveryInForm(db *gorm.DB, mb *presets.ModelBuilder) *ModelHistory {
	mb.Editing("Name", "Delivery")
	mb.Editing().Field("Delivery").
		ComponentFunc(deliveryInput).
		SetterFunc(deliverySetter).
		PathOpener(deliveryPath)

	return New(db).Model(mb).Build()
}

// Written at a page of its own.
func deliveryElsewhere(db *gorm.DB, mb *presets.ModelBuilder) *ModelHistory {
	mb.Editing("Name")
	mb.Diffing().Field("Delivery").
		PathOpener(deliveryOwnPath).
		SetterFunc(deliverySetter)

	return New(db).Model(mb).ExtraFields("Delivery").Build()
}

func deliveryOwnPath(field *presets.FieldContext, ctx *web.EventContext) *presets.PathNode {
	n := deliveryPath(field, ctx)
	if n == nil {
		return nil
	}
	d := field.Value().(Delivery)
	open := n.Open
	n.Open = func(name string) *presets.PathNode {
		in := open(name)
		if in == nil {
			return nil
		}
		switch name {
		case "Carrier":
			carrierNode(in, d.Carrier)
		case "Free":
			freeNode(in, d.Free)
		case "Label":
			labelNode(in, field.FormKey+".Label", d.Label)
		}
		return in
	}
	return n
}

func carrierNode(n *presets.PathNode, carrier string) {
	n.Detail = func() h.HTMLComponent {
		if carrier == "" {
			return nil
		}
		return v.VChip(h.Text(carrier))
	}
	n.Editor = func(bind string) h.HTMLComponent {
		return v.VSelect().Items([]string{"Acme", "Globex"}).Attr("v-model", bind)
	}
	n.Read = func(value any) (any, error) {
		s, _ := value.(string)
		if s != "Acme" && s != "Globex" {
			return nil, errors.New("unknown carrier")
		}
		return s, nil
	}
	n.Same = func(old, current presets.DiffValue) bool {
		return strings.EqualFold(string(old.Raw), string(current.Raw))
	}
}

func freeNode(n *presets.PathNode, free bool) {
	n.Detail = func() h.HTMLComponent {
		if free {
			return h.Text("Free delivery")
		}
		return h.Text("Paid delivery")
	}
	// a switch is drawn by its type: by the detail above instead
	n.Diff = func(presets.FieldMode) presets.FieldComponentFunc { return presets.ValueDiffComponentFunc }
}

func labelNode(n *presets.PathNode, key string, label DeliveryLabel) {
	n.Detail = func() h.HTMLComponent {
		if label.File == "" {
			return nil
		}
		return h.Img(label.File).Alt(label.Alt)
	}
	n.FormKeys = true
	n.Editor = func(string) h.HTMLComponent {
		return h.Div(
			v.VTextField().Attr(web.VField(key+".File", label.File)...),
			v.VTextField().Attr(web.VField(key+".Alt", label.Alt)...),
		)
	}
	n.Read = func(value any) (any, error) {
		var l DeliveryLabel
		raw, err := json.Marshal(value)
		if err == nil {
			err = json.Unmarshal(raw, &l)
		}
		return l, err
	}
	n.Shown = func() any {
		if label.File == "" {
			return nil
		}
		return label
	}
}

const deliveryGad = `
export class default {
	[label="Carrier name", options=(;acme="Acme", globex="Globex")]
	carrier? str
	[label="Days to deliver", min=1, max=60]
	days int = 5
	[label="Free shipping"]
	free bool = false
}`

func gadPath() (presets.PathOpener, error) {
	form := schemaform.New()
	schema, err := form.Parse(deliveryGad)
	if err != nil {
		return nil, err
	}
	return form.PathOpener(schema), nil
}

func openProduct(t *testing.T, config func(db *gorm.DB, mb *presets.ModelBuilder) *ModelHistory) (*guard, *Product) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Product{}); err != nil {
		t.Fatal(err)
	}
	b := presets.New(i18n.New()).URIPrefix("/admin")
	b.DataOperator(gorm2op.DataOperator(db))
	mb := b.Model(&Product{}).URIName("docs")
	g := &guard{t: t, db: db, mb: mb, mh: config(db, mb)}
	p := &Product{Name: "Table", Delivery: Delivery{Carrier: "Acme", Days: 5, Free: true, Stops: []Stop{{"Springfield"}}, Label: DeliveryLabel{"/old.png", "old"}}}
	save := func(id model.ID) {
		t.Helper()
		if err := mb.Editing().Saver(p, id, revertCtx()); err != nil {
			t.Fatal(err)
		}
	}
	save(model.ID{})
	g.id = mb.MustRecordID(p)
	revs, err := g.mh.Chain(g.id.String())
	if err != nil || len(revs) != 1 {
		t.Fatalf("the chain: %d %v", len(revs), err)
	}
	g.first = revs[0].Hash.String()
	p.Delivery = Delivery{Carrier: "Globex", Days: 3, Stops: []Stop{{"Shelbyville"}, {"Ogdenville"}}}
	save(g.id)
	return g, p
}

func TestJSONFieldExample(t *testing.T) {
	old := Delivery{Carrier: "Acme", Days: 5, Free: true, Stops: []Stop{{"Springfield"}}, Label: DeliveryLabel{"/old.png", "old"}}
	now := Delivery{Carrier: "Globex", Days: 3, Stops: []Stop{{"Shelbyville"}, {"Ogdenville"}}}
	for name, config := range map[string]func(*gorm.DB, *presets.ModelBuilder) *ModelHistory{"in the form": deliveryInForm, "elsewhere": deliveryElsewhere} {
		t.Run(name, func(t *testing.T) {
			g, p := openProduct(t, config)
			out, form := g.preview(g.ctx(nil))
			for _, want := range []string{"Delivery.Carrier", "Delivery.Days", "Delivery.Free", "Delivery.Stops", "Delivery.Label", "Carrier name", "Days to deliver", "Stops on the way"} {
				if !strings.Contains(out, want) {
					t.Errorf("no %q in the preview", want)
				}
			}
			stored := func() Delivery {
				var got Product
				if err := g.db.First(&got, p.ID).Error; err != nil {
					t.Fatal(err)
				}
				return got.Delivery
			}
			if name == "elsewhere" {
				for _, want := range []string{"<v-select", "/old.png", "Paid delivery"} {
					if !strings.Contains(out, want) {
						t.Errorf("no %q in the preview", want)
					}
				}
				if err := g.revert(form, "edited.Delivery.Carrier", "Nobody"); err == nil || !reflect.DeepEqual(stored(), now) {
					t.Errorf("a carrier not known: %v, %+v", err, stored())
				}
				_, one := g.preview(g.ctx(url.Values{"field": {"Delivery.Label"}}))
				if err := g.revert(one, "field", "Delivery.Label", "pending.Delivery.Label", `{"Delivery.Label.File":"/new.png","Delivery.Label.Alt":"new"}`); err != nil {
					t.Fatal(err)
				}
				want := now
				want.Label = DeliveryLabel{"/new.png", "new"}
				if got := stored(); !reflect.DeepEqual(got, want) {
					t.Errorf("by its own keys: %+v", got)
				}
				_, form = g.preview(g.ctx(nil))
			}
			// one kept, one typed, the others put back
			if err := g.revert(form, "kept.Delivery.Free", "1", "edited.Delivery.Days", "7"); err != nil {
				t.Fatal(err)
			}
			want := old
			want.Free, want.Days = false, 7
			if got := stored(); !reflect.DeepEqual(got, want) {
				t.Errorf("%+v, want %+v", got, want)
			}
		})
	}
	open, err := gadPath()
	if err != nil {
		t.Fatal(err)
	}
	type rec struct{ Data map[string]any }
	field := &presets.FieldContext{Obj: &rec{Data: map[string]any{"carrier": "globex"}}, Name: "Data"}
	n := open(field, revertCtx())
	if c := n.At("carrier"); c == nil || c.Label != "Carrier name" || c.Value != "globex" || n.At("days").Shown() == nil {
		t.Errorf("of a gad schema: %+v", c)
	}
}

// The guide shows what is here: each block of Go marked "tested" is of this file.
func TestJSONFieldGuide(t *testing.T) {
	guide, err := os.ReadFile("../docs/JSON_FIELDS.md")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("json_field_example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?s)<!-- tested -->\n```go\n(.*?)```").FindAllStringSubmatch(string(guide), -1)
	if len(blocks) == 0 {
		t.Error("no example")
	}
	for _, b := range blocks {
		if !strings.Contains(string(src), strings.TrimRight(b[1], "\n")) {
			t.Errorf("not of the example:\n%s", b[1])
		}
	}
}
