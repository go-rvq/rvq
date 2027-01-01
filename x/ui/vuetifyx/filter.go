package vuetifyx

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	v "github.com/go-rvq/rvq/x/ui/vuetify"

	"github.com/go-rvq/rvq/web"

	h "github.com/go-rvq/htmlgo"
)

type VXFilterBuilder struct {
	v.VTagBuilder[*VXFilterBuilder]
	internalValue    FilterData
	updateModelValue interface{}
}

func VXFilter(value FilterData) (r *VXFilterBuilder) {
	return v.VTag(&VXFilterBuilder{
		internalValue: value,
	}, "vx-filter")
}

// Translations change the filter's words: given only to change them — they
// are the page's vue-i18n's (vx: Messages, merged by the admin's layout once
// a page, in the user's language); the keys left empty keep theirs.
func (b *VXFilterBuilder) Translations(v FilterTranslations) (r *VXFilterBuilder) {
	b.Attr(":translations", h.JSONString(v))
	return b
}

func (b *VXFilterBuilder) InternalValue(v FilterData) (r *VXFilterBuilder) {
	b.Attr(":internal-value", v)
	return b
}

func (b *VXFilterBuilder) UpdateModelValue(v interface{}) (r *VXFilterBuilder) {
	b.updateModelValue = v
	return b
}

func (b *VXFilterBuilder) Write(ctx *h.Context) (err error) {
	var visibleFilterData FilterData
	for _, v := range b.internalValue {
		if !v.Invisible {
			visibleFilterData = append(visibleFilterData, v)
		}
	}

	if b.updateModelValue == nil {
		//	$plaid().stringLocation(qs).mergeQueryWithoutParams(keysInFilterData).url(window.location.href).pushState(true).go()
		b.updateModelValue = web.GET().
			StringQuery(web.Var("$event.encodedFilterData")).
			Query("page", 1).
			ClearMergeQuery(web.Var("$event.filterKeys")).
			PushState(true).
			Go()
	}

	b = b.InternalValue(visibleFilterData).Attr("@update:model-value", b.updateModelValue)

	return b.VTagBuilder.Write(ctx)
}

/*
	translations: {
		type: Object,
		default: () => {
			return {
				date: {
					to: 'to',
				},
				number: {
					equals: 'is equal to',
					between: 'between',
					greaterThan: 'is greater than',
					lessThan: 'is less than',
					and: 'and',
				},
				string: {
					equals: 'is equal to',
					contains: 'contains',
				},
				clear: 'Clear',
				filters: 'Filters',
				filter: 'Filter',
				done: 'Done',
			};
		},
*/
type FilterTranslations struct {
	Clear    string `json:"clear,omitempty"`
	ClearAll string `json:"clearAll,omitempty"`
	Add      string `json:"add,omitempty"`
	Apply    string `json:"apply,omitempty"`
	To       string `json:"to,omitempty"`

	Month struct {
		Month      string                    `json:"month,omitempty"`
		Year       string                    `json:"year,omitempty"`
		MonthNames [time.December + 1]string `json:"monthNames,omitempty"`
	} `json:"month,omitempty"`

	Number struct {
		Equals      string `json:"equals,omitempty"`
		Between     string `json:"between,omitempty"`
		GreaterThan string `json:"greaterThan,omitempty"`
		LessThan    string `json:"lessThan,omitempty"`
		And         string `json:"and,omitempty"`
	} `json:"number,omitempty"`

	String struct {
		Equals   string `json:"equals,omitempty"`
		Contains string `json:"contains,omitempty"`
	} `json:"string,omitempty"`

	MultipleSelect struct {
		In    string `json:"in,omitempty"`
		NotIn string `json:"notIn,omitempty"`
	} `json:"multipleSelect,omitempty"`
}

type FilterIndependentTranslations struct {
	FilterBy string `json:"filterBy,omitempty"`
}

type FilterItemType string

const (
	ItemTypeDatetimeRange  FilterItemType = "DatetimeRangeItem"
	ItemTypeDateRange      FilterItemType = "DateRangeItem"
	ItemTypeMonthRange     FilterItemType = "MonthRangeItem"
	ItemTypeMonth          FilterItemType = "MonthItem"
	ItemTypeDate           FilterItemType = "DateItem"
	ItemTypeSelect         FilterItemType = "SelectItem"
	ItemTypeMultipleSelect FilterItemType = "MultipleSelectItem"
	ItemTypeLinkageSelect  FilterItemType = "LinkageSelectItem"
	ItemTypeNumber         FilterItemType = "NumberItem"
	ItemTypeString         FilterItemType = "StringItem"
	// ItemTypeTreeSelect is a tree of checkbox-selectable options. The options
	// are flat paths (e.g. "PageOptions.Layout", "Tags[0].Name"); the component
	// builds the tree from them. The selected values are the chosen paths.
	ItemTypeTreeSelect FilterItemType = "TreeSelectItem"
	// ItemTypeRecordPicker filters by records of a model chosen in a dialog
	// (the AdvancedSelect's): the search is the records event of the model's
	// listing (RecordPickerConfig, its Config). The value goes as a list —
	// key.in=a,b —, one record or many; Options are the records chosen
	// (their labels).
	ItemTypeRecordPicker FilterItemType = "RecordPickerItem"
)

// the Config of a record picker (of a select) survives a FilterData.Clone
// (gob)
func init() {
	gob.Register(&RecordPickerConfig{})
	gob.Register(&SelectItemConfig{})
}

// SelectItemConfig is the Config of an ItemTypeSelect or an
// ItemTypeMultipleSelect filter item.
type SelectItemConfig struct {
	// Chips: its options as chips (one, or several marked), not a select —
	// a few values fixed (a state, a type)
	Chips bool `json:"chips,omitempty"`
	// Months: a month of any year too (yyyy-MM, a value as the options'),
	// walked by month and year under the chips. Its condition is the item's
	// SQLCondition, as of an ItemTypeMonth ("due {op} ?"): in the month. Of
	// an ItemTypeMultipleSelect with Chips.
	Months bool `json:"months,omitempty"`
}

// RecordPickerConfig is the Config of an ItemTypeRecordPicker filter item.
type RecordPickerConfig struct {
	// URL of the model's listing: its records event (Event, none:
	// presets_ListData) answers the search, with keyword and page.
	URL   string `json:"url"`
	Event string `json:"event,omitempty"`
	// Query is more of the query of the search (the encoder of the titles).
	Query     map[string]string `json:"query,omitempty"`
	ItemValue string            `json:"itemValue,omitempty"`
	ItemText  string            `json:"itemText,omitempty"`
	// Many: more than one record may be chosen.
	Many  bool              `json:"many,omitempty"`
	Texts RecordPickerTexts `json:"texts,omitempty"`
	// Selection, when given, is the choice by the listing of the model (rvq
	// helper RecordSelection, its JSON) in place of the dialog of the
	// search: its views, its filters, the tab of the ones chosen.
	Selection json.RawMessage `json:"selection,omitempty"`
	// Menu: the chip of the filter opens its menu (the picker, Apply) —
	// with a Selection, by default, it opens the choice at once: what is
	// chosen applied (go-rvq/rvq#42).
	Menu bool `json:"menu,omitempty"`
}

// RecordPickerTexts are the texts of the dialog of a record picker.
type RecordPickerTexts struct {
	Select  string `json:"select,omitempty"`
	Change  string `json:"change,omitempty"`
	Search  string `json:"search,omitempty"`
	NoItems string `json:"noItems,omitempty"`
	Close   string `json:"close,omitempty"`
}

type FilterItemModifier string

const (
	ModifierEquals      FilterItemModifier = "equals"      // String, Number
	ModifierBetween     FilterItemModifier = "between"     // DatetimeRange, Number
	ModifierGreaterThan FilterItemModifier = "greaterThan" // Number
	ModifierLessThan    FilterItemModifier = "lessThan"    // Number
	ModifierContains    FilterItemModifier = "contains"    // String
	ModifierIn          FilterItemModifier = "in"          // String
	ModifierNotIn       FilterItemModifier = "notIn"       // String
)

type FilterItemInTheLastUnit string

type FilterData []*FilterItem

type SelectItem struct {
	Text  string `json:"text,omitempty"`
	Value string `json:"value,omitempty"`
	// Unknown marks an option of nothing the form has any more — a field a
	// record still holds, taken out of its class —: a tree filter shows it
	// warned (ItemTypeTreeSelect).
	Unknown          bool                                                            `json:"unknown,omitempty"`
	SQLCondition     string                                                          `gorm:"-" json:"-"`
	SQLConditionFunc func(val, mod string) (rawQuery bool, query string, args []any) `gorm:"-" json:"-"`
}

type FilterLinkageSelectData struct {
	Items            [][]*LinkageSelectItem `json:"items,omitempty"`
	Labels           []string               `json:"labels,omitempty"`
	SelectOutOfOrder bool                   `json:"selectOutOfOrder,omitempty"`
	SQLConditions    []string               `json:"-"`
}

type ItemTypeStringConfig struct {
	ModifierDisabled bool   `json:"modifierDisabled,omitempty"`
	Rows             int    `json:"rows,omitempty"`
	Hint             string `json:"hint,omitempty"`
	Width            any    `json:"width,omitempty"`
	MaxWidth         any    `json:"maxWidth,omitempty"`
	Many             bool   `json:"many,omitempty"`
}

type FilterItem struct {
	Key               string                                                          `json:"key,omitempty"`
	Label             string                                                          `json:"label,omitempty"`
	Folded            bool                                                            `json:"folded,omitempty"`
	ItemType          FilterItemType                                                  `json:"itemType,omitempty"`
	Selected          bool                                                            `json:"selected,omitempty"`
	Modifier          FilterItemModifier                                              `json:"modifier,omitempty"`
	ValueIs           string                                                          `json:"valueIs,omitempty"`
	ValuesAre         []string                                                        `json:"valuesAre"`
	ValueFrom         string                                                          `json:"valueFrom,omitempty"`
	ValueTo           string                                                          `json:"valueTo,omitempty"`
	SQLCondition      string                                                          `json:"-"`
	SQLConditionFunc  func(val, mod string) (rawQuery bool, query string, args []any) `json:"-"`
	Options           []*SelectItem                                                   `json:"options,omitempty"`
	LinkageSelectData FilterLinkageSelectData                                         `json:"linkageSelectData,omitempty"`
	Invisible         bool                                                            `json:"invisible,omitempty"`
	// Locked: fixed (by the URL of the listing, presets f_!key): shown, never
	// cleared nor changed
	Locked                 bool                          `json:"locked,omitempty"`
	AutocompleteDataSource *AutocompleteDataSource       `json:"autocompleteDataSource,omitempty"`
	Translations           FilterIndependentTranslations `json:"translations,omitempty"`
	Config                 any                           `json:"config,omitempty"`
}

func (fd FilterData) Clone() (r FilterData) {
	buf := bytes.NewBuffer(nil)
	enc := gob.NewEncoder(buf)
	err := enc.Encode(fd)
	if err != nil {
		panic(err)
	}
	dec := gob.NewDecoder(buf)
	err = dec.Decode(&r)
	if err != nil {
		panic(err)
	}
	return
}

func (fd FilterData) getSQLCondition(key string, val, mod string) (rawQuery bool, query string, args []any) {
	it := fd.getFilterItem(key)
	if it == nil {
		return
	}

	// If item type is ItemTypeSelect and value is not nil, we use option's SQLCondition instead of item SQLCondition if option's SQLCondition present.
	if it.ItemType == ItemTypeSelect && val != "" {
		for _, option := range it.Options {
			if option.Value == val {
				if option.SQLCondition != "" {
					return false, option.SQLCondition, nil
				} else if option.SQLConditionFunc != nil {
					return option.SQLConditionFunc(val, mod)
				}
			}
		}
	}

	if it.SQLConditionFunc != nil {
		return it.SQLConditionFunc(val, mod)
	}
	return false, it.SQLCondition, nil
}

// multipleOptionsCondition is the condition of the options vals (a, b) of a
// select of several (ItemTypeMultipleSelect) when one of them has a
// condition of its own (SelectItem.SQLCondition, SQLConditionFunc: a type
// by the sign of a value, say): one of them — their conditions joined by OR
// (in), none of them (notIn); an option of none, the item's with its value.
// A month (SelectItemConfig.Months) is its days, in loc.
// ok false: none has one (the item's condition, of the list of values).
func multipleOptionsCondition(it *FilterItem, val, mod string, loc *time.Location) (cond string, args []any, ok bool) {
	if it.ItemType != ItemTypeMultipleSelect || (mod != "in" && mod != "notIn") || val == "" {
		return
	}
	options := map[string]*SelectItem{}
	cfg, _ := it.Config.(*SelectItemConfig)
	months := cfg != nil && cfg.Months && it.SQLCondition != ""
	own := months
	for _, o := range it.Options {
		options[o.Value] = o
		if o.SQLCondition != "" || o.SQLConditionFunc != nil {
			own = true
		}
	}
	if !own {
		return
	}
	var parts []string
	for _, v := range strings.Split(val, ",") {
		o := options[v]
		switch {
		case o == nil:
			if m, err := time.ParseInLocation("2006-01", v, loc); months && err == nil {
				parts = append(parts, "("+sqlcToCond(it.SQLCondition, "gte")+" AND "+sqlcToCond(it.SQLCondition, "lt")+")")
				args = append(args, m, m.AddDate(0, 1, 0))
			}
			continue
		case o.SQLCondition != "":
			parts = append(parts, "("+o.SQLCondition+")")
		case o.SQLConditionFunc != nil:
			_, q, a := o.SQLConditionFunc(v, "")
			parts = append(parts, "("+q+")")
			args = append(args, a...)
		case it.SQLCondition != "":
			parts = append(parts, "("+sqlcToCond(it.SQLCondition, "")+")")
			args = append(args, v)
		}
	}
	if len(parts) == 0 {
		return
	}
	cond = "(" + strings.Join(parts, " OR ") + ")"
	if mod == "notIn" {
		cond = "NOT " + cond
	}
	return cond, args, true
}

func (fd FilterData) getFilterItem(key string) *FilterItem {
	for _, it := range fd {
		if it.Key == key {
			return it
		}
	}

	return nil
}

var sqlOps = map[string]string{
	"":      "=",
	"gte":   ">=",
	"lte":   "<=",
	"gt":    ">",
	"lt":    "<",
	"ilike": "ILIKE",
	"in":    "IN",
	"notIn": "NOT IN",
}

const SQLOperatorPlaceholder = "{op}"

// SetByQueryString is SetByQueryStringIn in the local time zone.
func (fd FilterData) SetByQueryString(qs string) (sqlCondition string, sqlArgs []interface{}) {
	return fd.SetByQueryStringIn(qs, time.Local)
}

// SetByQueryStringIn sets the filter from the query string qs and makes its
// SQL condition; the dates and times of it are of the time zone loc.
func (fd FilterData) SetByQueryStringIn(qs string, loc *time.Location) (sqlCondition string, sqlArgs []interface{}) {
	queryMap, err := url.ParseQuery(qs)
	if err != nil {
		panic(err)
	}

	var conds []string

	keys := make([]string, len(queryMap))
	i := 0
	for k := range queryMap {
		keys[i] = k
		i++
	}
	sort.Strings(keys)

	keyModValueMap := map[string]map[string]string{}
	for _, k := range keys {
		v := queryMap[k]
		segs := strings.Split(k, ".")

		mod := ""
		key := k
		val := v[0]
		if len(segs) > 1 {
			key = segs[0]
			mod = segs[1]
		}
		it := fd.getFilterItem(key)
		if it == nil {
			continue
		}

		if _, ok := keyModValueMap[key]; !ok {
			keyModValueMap[key] = map[string]string{}
		}

		keyModValueMap[key][mod] = v[0]

		if it.ItemType == ItemTypeLinkageSelect {
			vals := strings.Split(val, ",")
			for i, v := range vals {
				if v != "" {
					conds = append(conds, it.LinkageSelectData.SQLConditions[i])
					sqlArgs = append(sqlArgs, v)
				}
			}
		} else if cond, args, ok := multipleOptionsCondition(it, val, mod, loc); ok {
			// several options of a select, of conditions of their own
			conds = append(conds, cond)
			sqlArgs = append(sqlArgs, args...)
		} else {
			rawQuery, sqlc, args := fd.getSQLCondition(key, v[0], mod)

			if len(sqlc) > 0 {
				if rawQuery {
					conds = append(conds, sqlc)
					sqlArgs = append(sqlArgs, args...)
					continue
				}

				var ival interface{} = val
				if it.ItemType == ItemTypeDatetimeRange {
					var err error
					ival, err = time.ParseInLocation("2006-01-02 15:04", val, loc)
					if err != nil {
						continue
					}
				} else if it.ItemType == ItemTypeDate || it.ItemType == ItemTypeDateRange {
					var err error
					ival, err = time.ParseInLocation("2006-01-02", val, loc)
					if err != nil {
						continue
					}
				} else if it.ItemType == ItemTypeMonth || it.ItemType == ItemTypeMonthRange {
					var err error
					ival, err = time.ParseInLocation("2006-01", val, loc)
					if err != nil {
						continue
					}
				}

				if it.ItemType == ItemTypeMonth {
					conds = append(conds, sqlcToCond(sqlc, "gte"), sqlcToCond(sqlc, "lt"))
					sqlArgs = append(sqlArgs, ival, ival.(time.Time).AddDate(0, 1, 0))
				} else if it.ItemType == ItemTypeMonthRange {
					if mod == "gte" {
						conds = append(conds, sqlcToCond(sqlc, "gte"))
						sqlArgs = append(sqlArgs, ival)
					}
					if mod == "lte" {
						conds = append(conds, sqlcToCond(sqlc, "lt"))
						sqlArgs = append(sqlArgs, ival.(time.Time).AddDate(0, 1, 0))
					}
				} else if it.ItemType == ItemTypeDate {
					conds = append(conds, sqlcToCond(sqlc, "gte"), sqlcToCond(sqlc, "lt"))
					sqlArgs = append(sqlArgs, ival, ival.(time.Time).Add(24*time.Hour))
				} else if it.ItemType == ItemTypeDateRange {
					if mod == "gte" {
						conds = append(conds, sqlcToCond(sqlc, "gte"))
						sqlArgs = append(sqlArgs, ival)
					}
					if mod == "lte" {
						conds = append(conds, sqlcToCond(sqlc, "lt"))
						sqlArgs = append(sqlArgs, ival.(time.Time).Add(24*time.Hour))
					}
				} else {
					conds = append(conds, sqlcToCond(sqlc, mod))

					// Prepare value Args for sql condition.
					// e.g.  assume value is "1"
					// "source_b = ?"                           ==>   []interface{}{"1"}
					// "source_b = ? OR source_c = ?"           ==>   []interface{}{"1", "1"}
					// "source_b ilike ? OR source_c ilike ?"   ==>   []interface{}{"%1%", "%1%"}
					valCount := strings.Count(sqlc, "?")
					for i := 0; i < valCount; i++ {
						switch mod {
						case "ilike":
							sqlArgs = append(sqlArgs, fmt.Sprintf("%%%s%%", val))
						case "in", "notIn":
							sqlArgs = append(sqlArgs, strings.Split(val, ","))
						default:
							sqlArgs = append(sqlArgs, ival)
						}
					}
				}
			}
		}
	}
	sqlCondition = strings.Join(conds, " AND ")

	for k, mv := range keyModValueMap {
		for _, it := range fd {
			if it.Key != k {
				continue
			}

			if len(mv) == 2 {
				it.Selected = true
				it.Modifier = ModifierBetween
				if it.ItemType == ItemTypeDatetimeRange {
					it.ValueFrom = mv["gte"]
					it.ValueTo = mv["lt"]
				}

				if it.ItemType == ItemTypeNumber || it.ItemType == ItemTypeDateRange {
					it.ValueFrom = mv["gte"]
					it.ValueTo = mv["lte"]
				}

			} else if len(mv) == 1 {
				it.Selected = true
				for mod, v := range mv {
					if mod == "" {
						it.Modifier = ModifierEquals
					}

					if it.ItemType == ItemTypeMultipleSelect || it.ItemType == ItemTypeTreeSelect || it.ItemType == ItemTypeRecordPicker {
						switch mod {
						case "in":
							it.Modifier = ModifierIn
						case "notIn":
							it.Modifier = ModifierNotIn
						default:
							it.Modifier = ModifierIn
						}
						if v != "" {
							it.ValuesAre = strings.Split(v, ",")
						}
						continue
					}

					if it.ItemType == ItemTypeLinkageSelect {
						if v != "" {
							it.ValuesAre = strings.Split(v, ",")
						}
						continue
					}

					if it.ItemType == ItemTypeDatetimeRange {
						it.ValueIs = v
						if mod == "gte" {
							it.ValueFrom = mv["gte"]
						}
						if mod == "lt" {
							it.ValueTo = mv["lt"]
						}
						continue
					}

					if it.ItemType == ItemTypeDateRange {
						it.ValueIs = v
						if mod == "gte" {
							it.ValueFrom = mv["gte"]
						}
						if mod == "lte" {
							it.ValueTo = mv["lte"]
						}
						continue
					}

					it.ValueIs = v
					if it.ItemType == ItemTypeNumber {
						if mod == "gte" {
							it.Modifier = ModifierBetween
							it.ValueFrom = v
						}
						if mod == "lte" {
							it.Modifier = ModifierBetween
							it.ValueTo = v
						}
						if mod == "gt" {
							it.Modifier = ModifierGreaterThan
							it.ValueFrom = v
						}
						if mod == "lt" {
							it.Modifier = ModifierLessThan
							it.ValueTo = v
						}
						continue
					}

					if it.ItemType == ItemTypeString {
						if mod == "ilike" {
							it.Modifier = ModifierContains
						}
						continue
					}

				}
			}
		}
	}

	return
}

func sqlcToCond(sqlc string, mod string) string {
	// Compose operator into sql condition. If you want to use multiple operators you have to use {op}, '%s' is not supported
	// e.g.
	// "source_b %s ?"                        ==> "source_b = ?"
	// "source_b {op} ?"                      ==> "source_b = ?"
	// "source_b {op} ? AND source_c {op} ?"  ==> "source_b = ? AND source_c = ?"
	if strings.Contains(sqlc, "%s") {
		// This is for backward compatibility
		return fmt.Sprintf(sqlc, sqlOps[mod])
	}
	return strings.NewReplacer(SQLOperatorPlaceholder, sqlOps[mod]).Replace(sqlc)
}
