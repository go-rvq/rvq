package client

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/go-rvq/rvq/x/packages/backup"
	"gopkg.in/yaml.v3"
)

// The configuration of a copy of a backup and of the application it is of.
const (
	AppYML       = "app.yml"
	AppBackupYML = "app.backup.yml"
)

// RestoreOptions are what RestoreDB does.
type RestoreOptions struct {
	// Dest is the directory of the copy (its manifest, its dump, its
	// app.backup.yml).
	Dest string
	// NoClean keeps what the database has (pg_restore without --clean).
	NoClean bool
	// PgRestore is the program (PG_RESTORE, else pg_restore).
	PgRestore string
	Out, Err  io.Writer
}

// RestoreDB loads the dump of the copy (its source's <source>.dump, a
// pg_dump-custom) into the database of its app.backup.yml (DB_PARAMS) —
// never the one of its app.yml, production's: refused —, by pg_restore.
func RestoreDB(ctx context.Context, o RestoreOptions) error {
	if o.Out == nil {
		o.Out = io.Discard
	}
	if o.Err == nil {
		o.Err = io.Discard
	}
	dest, err := filepath.Abs(o.Dest)
	if err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(dest, Dir, ManifestFile))
	if err != nil {
		return fmt.Errorf("backup restore-db: %s is not a copy of a backup (no %s/%s): %w", dest, Dir, ManifestFile, err)
	}
	m, err := backup.ReadManifest(f)
	f.Close()
	if err != nil {
		return err
	}
	dump, err := dumpOf(m)
	if err != nil {
		return err
	}
	if !safePath(dump) {
		return fmt.Errorf("backup restore-db: the dump %q: %w", dump, ErrNotSafe)
	}
	dumpFile := filepath.Join(dest, filepath.FromSlash(dump))
	if fi, err := os.Lstat(dumpFile); err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("backup restore-db: the dump %s: not in the copy (backup pull first)", dumpFile)
	}

	// the configuration of the copy is the client's own: never one the state
	// brought (the server would choose where the dump goes), never a link
	if inManifest(m, AppBackupYML) {
		return fmt.Errorf("backup restore-db: the state has an %s: refused (the configuration of the copy is yours, not the server's)", AppBackupYML)
	}
	if fi, err := os.Lstat(filepath.Join(dest, AppBackupYML)); err == nil && !fi.Mode().IsRegular() {
		return fmt.Errorf("backup restore-db: %s is not a file: refused", AppBackupYML)
	}
	// nor one the pull wrote by another name (the same file)
	for _, e := range m.Entries {
		if e.Type == backup.TypeFile && protected(dest, filepath.Join(dest, filepath.FromSlash(e.Path))) {
			return fmt.Errorf("backup restore-db: %s is a file of the state (%s): refused", AppBackupYML, e.Path)
		}
	}
	copyDB, err := dbParamsOf(filepath.Join(dest, AppBackupYML))
	if err != nil {
		return fmt.Errorf("backup restore-db: %s: %w (the database of the copy — never production's)", AppBackupYML, err)
	}
	if prodDB, err := dbParamsOf(filepath.Join(dest, AppYML)); err == nil && sameDB(copyDB, prodDB) {
		return fmt.Errorf("backup restore-db: the database of %s is the one of %s (production's): refused", AppBackupYML, AppYML)
	}

	prog := o.PgRestore
	if prog == "" {
		if prog = os.Getenv("PG_RESTORE"); prog == "" {
			prog = "pg_restore"
		}
	}
	args := []string{"--no-owner", "--no-privileges", "--exit-on-error"}
	if !o.NoClean {
		args = append(args, "--clean", "--if-exists")
	}
	args = append(args, "--dbname", libpqParams(copyDB), dumpFile)
	fmt.Fprintf(o.Out, "restoring %s into the database of %s (%s)\n", dump, AppBackupYML, describeDB(copyDB))
	cmd := exec.CommandContext(ctx, prog, args...)
	cmd.Stdout, cmd.Stderr = o.Out, o.Err
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("backup restore-db: %s: %w", prog, err)
	}
	fmt.Fprintln(o.Out, "the database restored")
	return nil
}

// dumpOf is the dump of the state: the "<source>.dump" whose
// "<source>.format" is pg_dump-custom.
func dumpOf(m *backup.Manifest) (string, error) {
	for k, v := range m.Header.Meta {
		src, ok := strings.CutSuffix(k, ".dump")
		if !ok {
			continue
		}
		if f := m.Header.Meta[src+".format"]; f != "pg_dump-custom" {
			return "", fmt.Errorf("backup restore-db: the dump of %s is %q, not pg_dump-custom", src, f)
		}
		return v, nil
	}
	return "", errors.New("backup restore-db: the state has no dump of a database")
}

// dbParamsOf is the DB_PARAMS of the env: of the app.yml p, as written —
// no variable expanded (none of the environment of the client goes in it;
// libpq reads its own, PGPASSWORD…).
func dbParamsOf(p string) (string, error) {
	content, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	var doc struct {
		Env map[string]any `yaml:"env"`
	}
	if err := yaml.Unmarshal(content, &doc); err != nil {
		return "", err
	}
	v, ok := doc.Env["DB_PARAMS"]
	if !ok {
		return "", errors.New("no DB_PARAMS in its env")
	}
	s := fmt.Sprint(v)
	if strings.TrimSpace(s) == "" {
		return "", errors.New("DB_PARAMS empty")
	}
	return s, nil
}

// dbParts are the host, port and database of a DB_PARAMS (a libpq
// conninfo, key=value or a postgres:// URL).
func dbParts(params string) (host, port, name string) {
	host, port = "localhost", "5432"
	if u, err := url.Parse(params); err == nil && (u.Scheme == "postgres" || u.Scheme == "postgresql") {
		if u.Hostname() != "" {
			host = u.Hostname()
		}
		if u.Port() != "" {
			port = u.Port()
		}
		return host, port, strings.TrimPrefix(u.Path, "/")
	}
	for _, f := range strings.Fields(params) {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		v = strings.Trim(v, "'")
		switch k {
		case "host":
			host = v
		case "port":
			port = v
		case "dbname":
			name = v
		}
	}
	if host == "127.0.0.1" || host == "::1" {
		host = "localhost"
	}
	return
}

// sameDB says a and b are the same database (host, port, name).
func sameDB(a, b string) bool {
	ha, pa, na := dbParts(a)
	hb, pb, nb := dbParts(b)
	return ha == hb && pa == pb && na == nb
}

// libpqKeys are the keys of a conninfo libpq knows: the others of a
// DB_PARAMS (TimeZone, the driver's) refused by pg_restore.
var libpqKeys = map[string]bool{
	"host": true, "hostaddr": true, "port": true, "dbname": true, "user": true, "password": true,
	"passfile": true, "sslmode": true, "sslcert": true, "sslkey": true, "sslrootcert": true, "sslcrl": true,
	"sslpassword": true, "sslnegotiation": true, "connect_timeout": true, "application_name": true,
	"options": true, "target_session_attrs": true, "service": true, "channel_binding": true,
	"gssencmode": true, "require_auth": true, "keepalives": true,
}

// libpqParams is params with the keys of libpq only (a postgres:// URL as
// it is): what pg_restore takes.
func libpqParams(params string) string {
	if u, err := url.Parse(params); err == nil && (u.Scheme == "postgres" || u.Scheme == "postgresql") {
		return params
	}
	var out []string
	for _, f := range conninfoFields(params) {
		k, _, _ := strings.Cut(f, "=")
		if libpqKeys[k] {
			out = append(out, f)
		}
	}
	return strings.Join(out, " ")
}

// conninfoFields are the key=value of a conninfo, a value in single quotes
// kept whole (its spaces).
func conninfoFields(s string) (out []string) {
	var cur strings.Builder
	quoted := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s):
			cur.WriteByte(c)
			i++
			cur.WriteByte(s[i])
		case c == '\'':
			quoted = !quoted
			cur.WriteByte(c)
		case (c == ' ' || c == '\t') && !quoted:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteByte(c)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return
}

// describeDB is the database of params without its password.
func describeDB(params string) string {
	h, p, n := dbParts(params)
	return fmt.Sprintf("%s:%s/%s", h, p, n)
}

// RunRestore is the command `backup restore-db` (args its flags).
func RunRestore(ctx context.Context, name string, args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet(name+" backup restore-db", flag.ContinueOnError)
	fs.SetOutput(errOut)
	dest := fs.String("dest", ".", "the directory of the copy")
	noClean := fs.Bool("no-clean", false, "keep what the database has (pg_restore without --clean)")
	fs.Usage = func() {
		fmt.Fprintf(errOut, "usage: %s backup restore-db [flags]\n\n"+
			"Loads the dump of the copy into the database of its %s (never the one of its %s).\n\n", name, AppBackupYML, AppYML)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	return RestoreDB(ctx, RestoreOptions{Dest: *dest, NoClean: *noClean, Out: out, Err: errOut})
}

// inManifest says m has an entry that is name — its case, the dots and the
// spaces at its end aside (one file, where the file system ignores them).
func inManifest(m *backup.Manifest, name string) bool {
	for _, e := range m.Entries {
		if strings.EqualFold(fold(e.Path), name) {
			return true
		}
	}
	return false
}
