package vuetifyx

import (
	h "github.com/go-rvq/htmlgo"
	v "github.com/go-rvq/rvq/x/ui/vuetify"
)

// VXDynamicSheetBuilder is the dynamic mode of a Sheet (vx-dynamic-sheet,
// go-rvq/rvq#38): what its writer tells of a table given — its header
// rewritten (a tree of groups over the columns by their names; a column
// out of it hidden), calculated columns, rows before and after the data,
// the style of its formulas —, the JSON of its v-model (x/sheet/dynamic's
// Overrides). The rows are the host's: never edited here.
type VXDynamicSheetBuilder struct {
	v.VTagBuilder[*VXDynamicSheetBuilder]
}

// VXDynamicSheet is the editor of the overrides of a dynamic Sheet.
func VXDynamicSheet(children ...h.HTMLComponent) *VXDynamicSheetBuilder {
	return v.VTag(&VXDynamicSheetBuilder{}, "vx-dynamic-sheet", children...)
}

// Columns are the columns of the export: [{name, title, hint}].
func (b *VXDynamicSheetBuilder) Columns(v interface{}) *VXDynamicSheetBuilder {
	return b.Attr(":columns", h.JSONString(v))
}

// Header is the header of the export (x/sheet/dynamic's Nodes); none, its
// columns.
func (b *VXDynamicSheetBuilder) Header(v interface{}) *VXDynamicSheetBuilder {
	return b.Attr(":header", h.JSONString(v))
}

// Problems are the formulas that failed (x/sheet/dynamic's Problems of its
// Table), each marked where it is written, until it is written again: a slice
// of them, or the variable of the page that holds them (web.Var).
func (b *VXDynamicSheetBuilder) Problems(v any) *VXDynamicSheetBuilder {
	return b.Attr(":problems", varOrJSON(v))
}

// Labels are its words, by key (header, addGroup, addColumn, restore,
// missing, title, hint, hide, group, ungroup, computed, addComputed,
// computedHint, name, formula, remove, before, after, addRow, rowsHint,
// styleSheet, styleGad, tableName, place); a key not given, English.
func (b *VXDynamicSheetBuilder) Labels(v map[string]string) *VXDynamicSheetBuilder {
	return b.Attr(":labels", h.JSONString(v))
}
