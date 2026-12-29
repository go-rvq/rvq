package web

import (
	"net/http"
	"net/url"
	"strings"
)

// formUnixLines ends by \n the lines of the values of r's form, parsed
// (its Form, its PostForm, its MultipartForm; never its files): a browser
// posts a text's by \r\n, and a field is never saved with them — the
// convention of every text kept (CLAUDE.md, "Lines end by \n"). In place:
// what decodes the form and what reads a value of it after (FormValue) see
// the same.
func formUnixLines(r *http.Request) {
	if r == nil {
		return
	}
	unixLines(r.Form)
	unixLines(r.PostForm)
	if r.MultipartForm != nil {
		unixLines(r.MultipartForm.Value)
	}
}

func unixLines(values url.Values) {
	for _, vs := range values {
		for i, v := range vs {
			if strings.Contains(v, "\r\n") {
				vs[i] = strings.ReplaceAll(v, "\r\n", "\n")
			}
		}
	}
}
