// Package mediaguard checks the files a user sends — an image, an SVG, an
// archive (a .zip, a .docx, an .odt, a .tar, a .tar.gz) — before they are
// kept: the same rules on the server and, compiled to WebAssembly (wasm/), in
// the browser, where a file refused is never sent.
//
// An SVG is XML that may carry a script: it is refused with a script, an
// event (on*), a foreignObject, a reference out of itself (an href but to an
// anchor or a data: image, a url() or an @import of a style), a DOCTYPE or an
// entity; too many elements, too deep, too big to draw (its width × height)
// refused too. One accepted is kept rewritten (Report.Clean): its elements
// and attributes allowed only, never its bytes as sent.
//
// An archive is checked by its index first (how many files, how big they say
// they are) and its entries read with a ceiling (one may say less than it
// holds); the SVGs and the images in it, checked as one sent alone.
//
// The browser's check is a convenience: who sends a file another way skips
// it. The server checks every file it receives, always (Check); a verdict is
// kept by the SHA-256 of the bytes the server read (Verdicts), never by
// anything the browser says.
package mediaguard
