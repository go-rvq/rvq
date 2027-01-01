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
.rvq-cal-chip:disabled { opacity: .4; }
.rvq-cal-chip.rvq-cal-marked { background: rgb(var(--v-theme-primary)) !important; color: rgb(var(--v-theme-on-primary)) !important; }
.rvq-cal-text { flex: 1 1 auto; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.rvq-cal-detail { flex-shrink: 0; white-space: nowrap; }
.rvq-cal-more { font-size: .75rem; padding: 0 5px; opacity: .7; }
.rvq-cal-muted { opacity: .5; }
.rvq-cal-dots, .rvq-cal-daylist { display: none; }
.rvq-cal-dot { width: 6px; height: 6px; border-radius: 50%; background-color: rgb(var(--v-theme-primary)); }
.rvq-cal-line { display: flex; align-items: center; gap: 8px; min-height: 36px; padding: 2px 8px; border-radius: 6px; cursor: default; }
.rvq-cal-line:hover { background: rgba(var(--v-theme-on-surface), .04); }
.rvq-cal-line:has(.rvq-cal-link) { cursor: pointer; }
.rvq-cal-blocked { opacity: .45; }
.rvq-cal-box { width: 16px; height: 16px; flex-shrink: 0; }
.rvq-cal-weekrow { display: grid; grid-template-columns: 170px minmax(0, 1fr); padding: 4px 0; border-top: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)); }
.rvq-cal-weekday { display: flex; flex-direction: column; align-items: flex-start; padding: 6px 8px !important; border-radius: 6px; }
.rvq-cal-weekrow.rvq-cal-today .rvq-cal-weekday { color: rgb(var(--v-theme-primary)); font-weight: 600; }
.rvq-cal-year { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 8px; }
.rvq-cal-monthcard { padding: 10px 12px !important; min-height: 84px; border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity)) !important; border-radius: 8px; }
.rvq-cal-monthcard > :first-child::first-letter { text-transform: uppercase; }
.rvq-cal-monthcard.rvq-cal-today { border-color: rgb(var(--v-theme-primary)) !important; }
.rvq-cal-selection { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-top: 8px; padding: 8px 12px; border-radius: 8px; background: rgba(var(--v-theme-primary), .1); }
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
