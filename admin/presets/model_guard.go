package presets

import "net/http"

// Guard adds f to the checks of every request of the model's pages — its
// listing, a record's detail and form, their events, its actions —, before
// any of them runs: an error refuses the request (not found). For what the
// model's permissions do not say: the record of the path an application
// reaches (the revisions of a record of a task the user sees).
func (mb *ModelBuilder) Guard(f func(r *http.Request) error) *ModelBuilder {
	mb.guards = append(mb.guards, f)
	return mb
}

// Refused is the error of the first guard (Guard) that refuses r; nil, none:
// for what shows its records on another page, r a request under their parents
// (ParentsModelID).
func (mb *ModelBuilder) Refused(r *http.Request) error {
	for _, g := range mb.guards {
		if err := g(r); err != nil {
			return err
		}
	}
	return nil
}

// guarded is hd behind the guards of the model (Guard), read when a request
// comes: a guard added after the routes are mounted counts too.
func (mb *ModelBuilder) guarded(hd http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mb.Refused(r) != nil {
			http.NotFound(w, r)
			return
		}
		hd.ServeHTTP(w, r)
	})
}
