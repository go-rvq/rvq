package vuetifyx

// The annotations of a text in vx-tiptap-editor (go-rvq/rvq#30): marks on
// it — a note at a point, a highlight of a passage —, each its author's
// colour, never in its HTML; their panel beside the editor. The
// application keeps them: it gives them (Annotations, AnnotationsVar) and
// does what the editor tells (OnAnnotation: its event "annotation", an
// AnnotationEvent as $event).

// TipTapAnchor is where an annotation is (W3C Web Annotation: a position and
// a quote with its context): From == To, a point.
type TipTapAnchor struct {
	From     int    `json:"from"`
	To       int    `json:"to"`
	Quote    string `json:"quote"`
	Prefix   string `json:"prefix"`
	Suffix   string `json:"suffix"`
	Revision string `json:"revision,omitempty"`
}

// TipTapAnnotationAuthor is who wrote an annotation: its colour, theirs.
type TipTapAnnotationAuthor struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// TipTapAnnotation is an annotation of a text: its kind (note, highlight),
// its anchor, its author, its state (open, resolved, rejected), its note
// (plain text), how many replies it has.
type TipTapAnnotation struct {
	ID     string                 `json:"id"`
	Kind   string                 `json:"kind"`
	Anchor TipTapAnchor           `json:"anchor"`
	Author TipTapAnnotationAuthor `json:"author"`
	Status string                 `json:"status"`
	Text   string                 `json:"text,omitempty"`
	// Suggestion is the text an insertion, a replacement suggests
	Suggestion string `json:"suggestion,omitempty"`
	Replies    int    `json:"replies,omitempty"`
	// CreatedAt is when it was made (RFC 3339): the filter of the period
	CreatedAt string `json:"createdAt,omitempty"`
}

// TipTapAnnotationsCan are what who reads may do: annotate, resolve (and
// reopen) any, reply (the application has the conversations: the event
// "open" of one).
type TipTapAnnotationsCan struct {
	Annotate bool `json:"annotate,omitempty"`
	Resolve  bool `json:"resolve,omitempty"`
	Reply    bool `json:"reply,omitempty"`
}

// TipTapAnnotations are the annotations of a text as the editor gets them:
// who reads (their own are theirs), what they may do, the revision of the
// text (the anchors made of it, found by it), Only: annotate only — the
// text not changed.
type TipTapAnnotations struct {
	Items    []TipTapAnnotation     `json:"items"`
	User     TipTapAnnotationAuthor `json:"user"`
	Can      TipTapAnnotationsCan   `json:"can"`
	Revision string                 `json:"revision,omitempty"`
	Only     bool                   `json:"only,omitempty"`
	// AuthorPicker, when given, chooses the authors of the filter by the
	// listing of a model (a RecordPickerConfig, as a listing's filter):
	// else among the authors there are
	AuthorPicker *RecordPickerConfig `json:"authorPicker,omitempty"`
}

// TipTapAnnotationEvent is what the editor tells (its event "annotation"):
// Action create (Kind, Anchor, Text, Suggestion), delete, resolve, reopen,
// open (its conversation), accept (its change applied in the editor),
// reject of ID; anchors, where each is now (the text edited); list, the
// annotations again.
type TipTapAnnotationEvent struct {
	Action     string                  `json:"action"`
	ID         string                  `json:"id,omitempty"`
	Kind       string                  `json:"kind,omitempty"`
	Anchor     *TipTapAnchor           `json:"anchor,omitempty"`
	Text       string                  `json:"text,omitempty"`
	Suggestion string                  `json:"suggestion,omitempty"`
	Anchors    map[string]TipTapAnchor `json:"anchors,omitempty"`
}

// Annotations are the annotations of the text (the plugin annotations: its
// marks and its panel).
func (b *VXTipTapEditorBuilder) Annotations(a *TipTapAnnotations) *VXTipTapEditorBuilder {
	if a.Items == nil {
		a.Items = []TipTapAnnotation{}
	}
	return b.Attr(":annotations", a)
}

// AnnotationsVar are the annotations of the text as the expression expr of
// the page gives them (locals.annotations: what an event of the application
// changes again).
func (b *VXTipTapEditorBuilder) AnnotationsVar(expr string) *VXTipTapEditorBuilder {
	return b.Attr(":annotations", expr)
}

// OnAnnotation is the script of the event "annotation" ($event a
// TipTapAnnotationEvent): an event of the application, which keeps it.
func (b *VXTipTapEditorBuilder) OnAnnotation(script string) *VXTipTapEditorBuilder {
	return b.Attr("@annotation", script)
}

// CitationTitle is the name of the key of a citation as the application
// resolves it (go-rvq/rvq#31): drawn in the editor in place of its code;
// State "unavailable" in red, Hint its tooltip (why).
type CitationTitle struct {
	Title string `json:"title"`
	State string `json:"state,omitempty"`
	Hint  string `json:"hint,omitempty"`
}

// CitationTitlesVar are the names of the keys of the citations as the
// expression expr of the page gives them (locals.citationTitles: what the
// event of OnCitations fills).
func (b *VXTipTapEditorBuilder) CitationTitlesVar(expr string) *VXTipTapEditorBuilder {
	return b.Attr(":citation-titles", expr)
}

// CitationPrefixes are the prefixes of the keys that, typed or pasted as
// text ([@pub:…], @sec:x), become citations (besides the references').
func (b *VXTipTapEditorBuilder) CitationPrefixes(prefixes ...string) *VXTipTapEditorBuilder {
	if prefixes == nil {
		prefixes = []string{}
	}
	return b.Attr(":citation-prefixes", prefixes)
}

// OnCitations is the script of the event "citations" ($event the keys with
// no name): an event of the application, which answers their names
// (CitationTitle by key) into the expression of CitationTitlesVar.
func (b *VXTipTapEditorBuilder) OnCitations(script string) *VXTipTapEditorBuilder {
	return b.Attr("@citations", script)
}

// CitationSource is a source of citations of the application — a tab of the
// dialog of a citation: its name, label, icon, the prefixes of its keys —;
// its event (URL, Event, more of its Query) answers, for the search q at
// the path (the nexts opened, a JSON list), CitationSourceItems.
type CitationSource struct {
	Name     string            `json:"name"`
	Label    string            `json:"label"`
	Icon     string            `json:"icon,omitempty"`
	Prefixes []string          `json:"prefixes"`
	URL      string            `json:"url"`
	Event    string            `json:"event"`
	Query    map[string]string `json:"query,omitempty"`
}

// CitationSourceItem is an item of a source: Key, chosen; Next, opened (the
// next level: its items at the path with Next).
type CitationSourceItem struct {
	Key      string `json:"key,omitempty"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Next     string `json:"next,omitempty"`
	Icon     string `json:"icon,omitempty"`
}

// CitationSourceItems are what the event of a source answers (its Data).
type CitationSourceItems struct {
	Items []CitationSourceItem `json:"items"`
}

// CitationSources are the sources of citations of the application: tabs of
// the dialog of a citation (their keys' prefixes, typed as text, become
// citations too).
func (b *VXTipTapEditorBuilder) CitationSources(sources ...CitationSource) *VXTipTapEditorBuilder {
	if sources == nil {
		sources = []CitationSource{}
	}
	return b.Attr(":citation-sources", sources)
}
