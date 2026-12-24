package media

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/go-rvq/rvq/admin/media/base"
	"github.com/go-rvq/rvq/admin/media/media_library"
	"github.com/go-rvq/rvq/admin/media/oss"
	"github.com/go-rvq/rvq/admin/mediastore"
	"github.com/go-rvq/rvq/x/mediaguard"
)

// GlobalStoreName is the media library as a store of media.
const GlobalStoreName = "global"

// globalStore is the media library as a store of media (admin/mediastore):
// its images (and SVGs), their Src their own address (/system/…, as the texts
// have them); put, kept as an upload to it is.
type globalStore struct{ b *Builder }

// GlobalStore is the media library of b as a store of media.
func GlobalStore(b *Builder) mediastore.Store { return &globalStore{b: b} }

func (s *globalStore) Name() string { return GlobalStoreName }

func (s *globalStore) Title(ctx context.Context) string { return GetMessages(ctx).GlobalStore }

func (s *globalStore) Allowed(r *http.Request, _ url.Values, write bool) bool {
	if write {
		return s.b.uploadIsAllowed(r) == nil
	}
	return s.b.model.Permissioner().ReqLister(r).Allowed()
}

func (s *globalStore) item(m *media_library.MediaLibrary) mediastore.Item {
	u := m.File.URL()
	return mediastore.Item{Path: m.ID.String(), Name: m.File.FileName, Alt: m.File.Description, Src: u, URL: u,
		Thumb: m.File.URL(media_library.QorPreviewSizeName), Width: m.File.Width, Height: m.File.Height,
		Size: int64(m.File.FileSizes["original"])}
}

// List: its images, newest first, by name or description.
func (s *globalStore) List(r *http.Request, _ url.Values, q string, offset, limit int) ([]mediastore.Item, int, error) {
	db := s.b.db.Model(&media_library.MediaLibrary{}).Where("selected_type = ?", media_library.ALLOW_TYPE_IMAGE)
	if q != "" {
		like := "%" + strings.ToLower(q) + "%"
		db = db.Where("lower(file) LIKE ?", like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var ms []media_library.MediaLibrary
	if err := db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&ms).Error; err != nil {
		return nil, 0, err
	}
	out := make([]mediastore.Item, len(ms))
	for i := range ms {
		out[i] = s.item(&ms[i])
	}
	return out, int(total), nil
}

// Put: kept as an image of the library (checked already: data an SVG's
// rewriting).
func (s *globalStore) Put(r *http.Request, _ url.Values, name string, data []byte, rep *mediaguard.Report) (mediastore.Item, error) {
	m := &media_library.MediaLibrary{SelectedType: media_library.ALLOW_TYPE_IMAGE}
	if err := m.File.Scan(base.NewFileHeader(name, func() (base.Reader, error) { return bytes.NewReader(data), nil })); err != nil {
		return mediastore.Item{}, err
	}
	if err := base.SaveUploadAndCropImage(&s.b.Config, s.b.db, m); err != nil {
		return mediastore.Item{}, err
	}
	it := s.item(m)
	it.SHA256 = rep.SHA256
	return it, nil
}

// Open: the file of the image of the id path.
func (s *globalStore) Open(ctx context.Context, _ url.Values, p string) ([]byte, string, error) {
	var m media_library.MediaLibrary
	if err := s.b.db.WithContext(ctx).Where("id = ?", p).Limit(1).Find(&m).Error; err != nil || m.File.Url == "" {
		return nil, "", mediastore.ErrNotFound
	}
	// the images of the library only (its other files are not this store's)
	ct := mime.TypeByExtension(strings.ToLower(path.Ext(m.File.Url)))
	if i := strings.IndexByte(ct, ';'); i >= 0 {
		ct = ct[:i]
	}
	if m.SelectedType != media_library.ALLOW_TYPE_IMAGE || !mediaguard.ImageType(ct) {
		return nil, "", mediastore.ErrNotFound
	}
	f, err := oss.Storage.GetStream(m.File.Url)
	if err != nil {
		return nil, "", mediastore.ErrNotFound
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, guardLimits.MaxFile+1))
	if err != nil {
		return nil, "", err
	}
	return data, ct, nil
}
