package mediaguard

import (
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"strings"
	"sync"
)

// Verdicts keep the reports of the files the server checked, by the SHA-256
// of the bytes it read (and the extension of their name, which says how they
// are checked) — the same content sent again, not checked again. The key is
// never anything the browser says: the server's own hash, of what it
// received. Its newest Size kept (an LRU).
type Verdicts struct {
	mu    sync.Mutex
	size  int
	order *list.List
	byKey map[string]*list.Element
}

type verdict struct {
	key    string
	report Report
}

// NewVerdicts keeps the size newest verdicts (4096 when 0).
func NewVerdicts(size int) *Verdicts {
	if size <= 0 {
		size = 4096
	}
	return &Verdicts{size: size, order: list.New(), byKey: map[string]*list.Element{}}
}

// Check is Check of the file name of data, its verdict kept: one of the same
// bytes and extension checked before, its report (Name the one asked).
func (v *Verdicts) Check(name string, data []byte, l Limits) *Report {
	sum := sha256.Sum256(data)
	key := hex.EncodeToString(sum[:]) + "\x00" + strings.ToLower(path.Ext(name))
	v.mu.Lock()
	if e, ok := v.byKey[key]; ok {
		v.order.MoveToFront(e)
		r := e.Value.(*verdict).report
		v.mu.Unlock()
		r.Name = name
		r.Problems = append([]Problem(nil), r.Problems...)
		return &r
	}
	v.mu.Unlock()
	r := Check(name, data, l)
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, ok := v.byKey[key]; !ok {
		v.byKey[key] = v.order.PushFront(&verdict{key: key, report: *r})
		for v.order.Len() > v.size {
			old := v.order.Back()
			v.order.Remove(old)
			delete(v.byKey, old.Value.(*verdict).key)
		}
	}
	return r
}
