package calendar

import (
	h "github.com/go-rvq/htmlgo"
)

// style is the look of the calendar. Narrow is its own width (a container),
// not the screen's: a widget of half a page is narrow on a wide one.
var style = h.Tag("component").Attr(":is", "'style'").Children(h.Text(`
.rvq-cal { container-type: inline-size; }
.rvq-cal button { font: inherit; color: inherit; background: none; border: 0; text-align: start; }
.rvq-cal button:not(:disabled) { cursor: pointer; }
.rvq-cal .v-btn { text-align: center; font-size: .8125rem; }
.rvq-cal-bar { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; margin-bottom: 8px; }
.rvq-cal-title { font-weight: 600; }
.rvq-cal-title::first-letter { text-transform: uppercase; }
.rvq-cal-totals { display: flex; flex-wrap: wrap; gap: 0 10px; font-size: .8125rem; }
.rvq-cal-month { border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); border-radius: 8px; overflow: hidden; }
.rvq-cal-row { display: grid; grid-template-columns: repeat(7, minmax(0, 1fr)); }
.rvq-cal-row + .rvq-cal-row { border-top: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); }
.rvq-cal-head { font-size: .75rem; text-align: center; padding: 4px 0; opacity: .7; }
.rvq-cal-cell { min-height: 92px; padding: 4px; cursor: pointer; }
.rvq-cal-cell + .rvq-cal-cell { border-inline-start: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); }
.rvq-cal-cell:hover:not(.rvq-cal-off) { background: rgba(var(--v-theme-on-surface), .03); }
.rvq-cal :focus-visible { outline: 2px solid rgb(var(--v-theme-primary)); outline-offset: -2px; }
.rvq-cal-num { font-size: .75rem; width: 22px; height: 22px; line-height: 22px; text-align: center; border-radius: 50%; }
.rvq-cal-cell.rvq-cal-today .rvq-cal-num { background: rgb(var(--v-theme-primary)); color: rgb(var(--v-theme-on-primary)); }
.rvq-cal-other .rvq-cal-num { opacity: .5; }
.rvq-cal-off { background: rgba(var(--v-theme-on-surface), .05); opacity: .55; cursor: default; }
.rvq-cal-items { display: flex; flex-direction: column; gap: 2px; }
.rvq-cal-chip { display: flex; align-items: center; gap: 4px; width: 100%; padding: 1px 5px; border-radius: 4px; font-size: .75rem !important; background: rgba(var(--v-theme-on-surface), .06) !important; }
.rvq-cal-of:not(.rvq-cal-dot) { background: color-mix(in srgb, var(--rvq-cal-c) 16%, transparent) !important; border-inline-start: 3px solid var(--rvq-cal-c) !important; }
.rvq-cal-tint { color: var(--rvq-cal-c); }
.rvq-cal-chip:disabled { opacity: .4; }
.rvq-cal-chip.rvq-cal-marked { background: rgb(var(--v-theme-primary)) !important; color: rgb(var(--v-theme-on-primary)) !important; }
.rvq-cal .rvq-cal-chip.rvq-cal-marked :is(.rvq-cal-detail, .v-icon) { color: inherit !important; }
.rvq-cal-text { flex: 1 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rvq-cal-detail { flex-shrink: 0; white-space: nowrap; }
.rvq-cal-more { font-size: .75rem; padding: 0 5px; opacity: .7; }
.rvq-cal-muted { opacity: .5; }
.rvq-cal-dots, .rvq-cal-daylist { display: none; }
.rvq-cal-dot { width: 6px; height: 6px; border-radius: 50%; background-color: rgb(var(--v-theme-primary)); }
.rvq-cal-dot.rvq-cal-of { display: inline-block; flex-shrink: 0; width: 8px; height: 8px; background-color: var(--rvq-cal-c); }
.rvq-cal-cardlayer { display: flex; align-items: center; gap: 6px; }
.rvq-cal-counts { display: flex; flex-wrap: wrap; gap: 0 10px; }
.rvq-cal-counts > span { display: inline-flex; align-items: center; gap: 4px; }
.rvq-cal-with { display: flex; align-items: flex-start; gap: 16px; }
.rvq-cal-main { flex: 1 1 auto; min-width: 0; }
.rvq-cal-layers { flex: 0 0 210px; min-width: 0; font-size: .875rem; }
.rvq-cal-layers.rvq-cal-closed { display: none; }
.rvq-cal-layers-head { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.rvq-cal-layers-group { font-size: .75rem; opacity: .7; margin-top: 8px; }
.rvq-cal .rvq-cal-layers-do { font-size: .75rem; color: rgb(var(--v-theme-primary)); }
.rvq-cal-layers-do:hover { text-decoration: underline; }
.rvq-cal-layer { display: flex; flex-wrap: wrap; align-items: center; gap: 0 8px; padding: 3px 4px; border-radius: 4px; }
.rvq-cal-layer:hover { background: rgba(var(--v-theme-on-surface), .04); }
.rvq-cal-layer label { display: flex; flex: 1 1 0; min-width: 0; align-items: center; gap: 8px; cursor: pointer; }
.rvq-cal-layer .rvq-cal-box { accent-color: var(--rvq-cal-c); outline: 2px solid var(--rvq-cal-c); outline-offset: -1px; border-radius: 3px; }
.rvq-cal-layer .rvq-cal-box:focus-visible { outline: 2px solid rgb(var(--v-theme-primary)); outline-offset: 2px; }
.rvq-cal-layer-count { font-size: .75rem; opacity: .7; }
.rvq-cal .rvq-cal-only { opacity: 0; }
.rvq-cal-layer:hover .rvq-cal-only, .rvq-cal-only:focus-visible { opacity: 1; }
.rvq-cal-layer-totals { flex-basis: 100%; padding-inline-start: 24px; font-size: .75rem; }
@media (hover: none) { .rvq-cal .rvq-cal-only { opacity: 1; } }
.rvq-cal-line { display: flex; align-items: center; gap: 8px; min-height: 36px; padding: 2px 8px; border-radius: 6px; cursor: default; }
.rvq-cal-line:hover { background: rgba(var(--v-theme-on-surface), .04); }
.rvq-cal-line:has(.rvq-cal-link) { cursor: pointer; }
.rvq-cal-blocked { opacity: .45; }
.rvq-cal-box { width: 16px; height: 16px; flex-shrink: 0; }
.rvq-cal-weekrow { display: grid; grid-template-columns: 170px minmax(0, 1fr); padding: 4px 0; border-top: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); }
.rvq-cal-weekday { display: flex; flex-direction: column; align-items: flex-start; padding: 6px 8px !important; border-radius: 6px; }
.rvq-cal-weekrow.rvq-cal-today .rvq-cal-weekday { color: rgb(var(--v-theme-primary)); font-weight: 600; }
.rvq-cal-levels { display: flex; flex-wrap: wrap; }
.rvq-cal-listday { padding: 10px 8px 2px; font-size: .8125rem; font-weight: 600; }
.rvq-cal-listday::first-letter { text-transform: uppercase; }
.rvq-cal-listday.rvq-cal-today { color: rgb(var(--v-theme-primary)); }
.rvq-cal-table { overflow-x: auto; }
.rvq-cal-table .rvq-cal-lead { width: 1px; white-space: nowrap; }
.rvq-cal-year { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 8px; }
.rvq-cal-monthcard { padding: 10px 12px !important; min-height: 84px; border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)) !important; border-radius: 8px; }
.rvq-cal-monthcard > :first-child::first-letter { text-transform: uppercase; }
.rvq-cal-monthcard.rvq-cal-today { border-color: rgb(var(--v-theme-primary)) !important; }
.rvq-cal-selection { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-top: 8px; padding: 8px 12px; border-radius: 8px; background: rgba(var(--v-theme-primary), .1); }
@container (max-width: 799.98px) {
  .rvq-cal-with { flex-direction: column; align-items: stretch; gap: 8px; }
  .rvq-cal-layers { display: none; flex-basis: auto; }
  .rvq-cal-layers.rvq-cal-open { display: block; }
}
@container (max-width: 900px) {
  .rvq-cal-chip .v-icon { display: none; }
  .rvq-cal-chip .rvq-cal-text { flex-basis: 40%; }
  .rvq-cal-chip .rvq-cal-detail { flex-shrink: 1; overflow: hidden; text-overflow: ellipsis; }
}
@container (max-width: 559.98px) {
  .rvq-cal-cell { min-height: 46px; padding: 2px; }
  .rvq-cal-num { margin: 0 auto; }
  .rvq-cal-items { display: none; }
  .rvq-cal-dots { display: flex; justify-content: center; gap: 2px; }
  .rvq-cal-daylist { display: block; }
  .rvq-cal-at { background: rgba(var(--v-theme-primary), .12); }
  .rvq-cal-weekrow { grid-template-columns: minmax(0, 1fr); }
  .rvq-cal-weekday { flex-direction: row; gap: 10px; width: 100%; }
}
`))
