package backup

import (
	"strings"
)

// The ways of downloading a state, shown in its detail (downloadSection):
// the client of the application, a Bash script (curl) and a Python one (its
// standard library) — each with the address and the state filled, the
// access key in the environment (BACKUP_KEY), never in the text. The scripts
// download only what is missing or differs (the sha256 of the manifest),
// resume a file begun, ask each with If-Match (a file changed since the
// state: 412, left out), set its mode and its time, and refuse a path
// absolute, with "..", quoted (the client reads those) or written through a
// link.

// shellQuote is s in single quotes for the shell.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// pyQuote is s as a Python string literal.
func pyQuote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`)
	return "'" + r.Replace(s) + "'"
}

// clientCommand is the command of the client of the application.
func clientCommand(base, id string) string {
	return "BACKUP_KEY=… app backup pull --from " + shellQuote(base) + " --state " + shellQuote(id) + " --dest ./backup\n"
}

// bashScript is the script in Bash (curl, gzip, sha256sum, base64, od) that
// downloads the state id of base into the directory of its argument (".").
func bashScript(base, id string) string {
	return strings.NewReplacer("@BASE@", shellQuote(base), "@STATE@", shellQuote(id)).Replace(bashTemplate)
}

// pythonScript is the script in Python 3 (its standard library) that
// downloads the state id of base into the directory of its argument (".").
func pythonScript(base, id string) string {
	return strings.NewReplacer("@BASE@", pyQuote(base), "@STATE@", pyQuote(id)).Replace(pythonTemplate)
}

const bashTemplate = `#!/usr/bin/env bash
# Downloads the backup state into the directory given (the current one by
# default): only what is missing or differs; run again, it resumes.
# The access key in the environment: BACKUP_KEY=… ./backup.sh /path/to/copy
set -euo pipefail
BASE=@BASE@
STATE=@STATE@
DEST="${1:-.}"
: "${BACKUP_KEY:?set BACKUP_KEY to the access key}"
mkdir -p "$DEST"
cd "$DEST"

# a session: a token of the state (renewed before it ends)
TOKEN=""
STARTED=0
session() {
  local auth="${TOKEN:-$BACKUP_KEY}"
  TOKEN=$(curl -fsS -X POST -H "Authorization: Bearer $auth" "$BASE/$STATE/session" |
    sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
  [ -n "$TOKEN" ] || { echo "the session was refused" >&2; exit 1; }
  STARTED=$SECONDS
}
token() { [ $((SECONDS - STARTED)) -lt 1800 ] || session; }
session

# the sha256 of the manifest (base64url) in hexadecimal, as sha256sum says it
hexsum() {
  local s
  s=$(printf '%s' "$1" | tr '_-' '/+')
  case $(( ${#s} % 4 )) in 2) s="$s==" ;; 3) s="$s=" ;; esac
  printf '%s' "$s" | base64 -d | od -An -tx1 | tr -d ' \n'
}
# a path for the URL: each byte not plain, %XX
urlpath() {
  local LC_ALL=C s="$1" out="" c i
  for ((i = 0; i < ${#s}; i++)); do
    c=${s:i:1}
    case "$c" in [a-zA-Z0-9.~_/-]) out+="$c" ;; *) printf -v c '%%%02X' "'$c"; out+="$c" ;; esac
  done
  printf '%s' "$out"
}
# a path that is safe: relative, no "..", no link on the way
safe() {
  case "$1" in /* | '"'*) return 1 ;; esac
  case "/$1/" in */../*) return 1 ;; esac
  local d
  d=$(dirname -- "$1")
  while [ "$d" != "." ] && [ "$d" != "/" ]; do
    [ -L "$d" ] && return 1
    d=$(dirname -- "$d")
  done
  return 0
}

MANIFEST=$(mktemp)
trap 'rm -f "$MANIFEST"' EXIT
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/$STATE/manifest" | gzip -dc >"$MANIFEST"

got=0 kept=0 skipped=0
while IFS=$'\t' read -r sum mode mtime size type path target; do
  case "$sum" in '#'*) continue ;; esac
  if ! safe "$path"; then
    echo "left out (use the client): $path" >&2
    skipped=$((skipped + 1))
    continue
  fi
  case "$type" in
  d) mkdir -p -- "$path" && chmod "$mode" -- "$path" ;;
  l)
    mkdir -p -- "$(dirname -- "$path")"
    ln -sfn -- "$target" "$path"
    ;;
  f)
    want=$(hexsum "$sum")
    if [ -f "$path" ] && [ ! -L "$path" ] && [ "$(sha256sum -- "$path" | cut -d' ' -f1)" = "$want" ]; then
      kept=$((kept + 1))
    else
      mkdir -p -- "$(dirname -- "$path")"
      part="$path.part"
      have=0
      [ -f "$part" ] && have=$(stat -c %s -- "$part")
      if [ "$have" -lt "$size" ] || [ "$size" -eq 0 ]; then
        token
        code=$(curl -sS -C - -o "$part" -w '%{http_code}' -H "Authorization: Bearer $TOKEN" \
          -H "If-Match: \"$sum\"" "$BASE/$STATE/files/$(urlpath "$path")") || true
        case "$code" in
        200 | 206) ;;
        412)
          echo "changed since the state, left out: $path" >&2
          rm -f -- "$part"
          skipped=$((skipped + 1))
          continue
          ;;
        *)
          echo "failed ($code): $path" >&2
          exit 1
          ;;
        esac
      fi
      [ -f "$part" ] || : >"$part"
      if [ "$(sha256sum -- "$part" | cut -d' ' -f1)" != "$want" ]; then
        echo "a wrong sum, downloaded again next time: $path" >&2
        rm -f -- "$part"
        exit 1
      fi
      mv -f -- "$part" "$path"
      got=$((got + 1))
    fi
    chmod "$mode" -- "$path"
    touch -m -d "@$((mtime / 1000000000))" -- "$path"
    ;;
  esac
done <"$MANIFEST"
echo "downloaded $got, already here $kept, left out $skipped"
`

const pythonTemplate = `#!/usr/bin/env python3
# Downloads the backup state into the directory given (the current one by
# default): only what is missing or differs, several at a time; run again,
# it resumes. Its standard library only.
# The access key in the environment: BACKUP_KEY=… python3 backup.py /path/to/copy
import ast, base64, concurrent.futures, gzip, hashlib, json, os, sys, threading, time
import urllib.error, urllib.parse, urllib.request

BASE = @BASE@
STATE = @STATE@
DEST = os.path.abspath(sys.argv[1] if len(sys.argv) > 1 else '.')
KEY = os.environ.get('BACKUP_KEY')
if not KEY:
    sys.exit('set BACKUP_KEY to the access key')
WORKERS = 6

lock = threading.Lock()
session = {'token': None, 'at': 0.0}


def token():
    with lock:
        if session['token'] and time.time() - session['at'] < 1800:
            return session['token']
        auth = session['token'] or KEY
        req = urllib.request.Request(f'{BASE}/{STATE}/session', method='POST',
                                     headers={'Authorization': 'Bearer ' + auth})
        with urllib.request.urlopen(req) as r:
            session['token'] = json.load(r)['token']
        session['at'] = time.time()
        return session['token']


def get(url, headers=None):
    h = {'Authorization': 'Bearer ' + token()}
    h.update(headers or {})
    return urllib.request.urlopen(urllib.request.Request(url, headers=h))


def unquote(s):
    # a path quoted as Go quotes it
    return ast.literal_eval(s) if s.startswith('"') else s


def b64sum(path):
    h = hashlib.sha256()
    with open(path, 'rb') as f:
        for chunk in iter(lambda: f.read(1 << 20), b''):
            h.update(chunk)
    return base64.urlsafe_b64encode(h.digest()).rstrip(b'=').decode()


def safe(rel):
    # relative, no "..", no link on the way (nothing written through one)
    if not rel or os.path.isabs(rel) or '..' in rel.split('/'):
        return None
    full = os.path.join(DEST, rel)
    d = os.path.dirname(full)
    while d != DEST and d.startswith(DEST + os.sep):
        if os.path.islink(d):
            return None
        d = os.path.dirname(d)
    return full


def fetch(sum_, rel, full, size):
    part = full + '.part'
    have = os.path.getsize(part) if os.path.exists(part) else 0
    if have < size or size == 0:
        headers = {'If-Match': f'"{sum_}"'}
        if have:
            headers.update({'Range': f'bytes={have}-', 'If-Range': f'"{sum_}"'})
        url = f'{BASE}/{STATE}/files/' + urllib.parse.quote(rel)
        try:
            with get(url, headers) as r, open(part, 'ab' if r.status == 206 else 'wb') as out:
                while chunk := r.read(1 << 20):
                    out.write(chunk)
        except urllib.error.HTTPError as e:
            if e.code == 412:
                if os.path.exists(part):
                    os.remove(part)
                return 'changed'
            raise
    if not os.path.exists(part):
        open(part, 'wb').close()
    if b64sum(part) != sum_:
        os.remove(part)
        raise RuntimeError('a wrong sum, downloaded again next time: ' + rel)
    os.replace(part, full)
    return 'got'


def main():
    os.makedirs(DEST, exist_ok=True)
    with get(f'{BASE}/{STATE}/manifest') as r:
        lines = gzip.decompress(r.read()).decode().splitlines()
    files, done = [], {'got': 0, 'kept': 0, 'skipped': 0}
    for line in lines:
        if line.startswith('#'):
            continue
        f = line.split('\t')
        sum_, mode, mtime, size, kind, rel = f[0], int(f[1], 8), int(f[2]), int(f[3]), f[4], unquote(f[5])
        full = safe(rel)
        if full is None:
            print('left out:', rel, file=sys.stderr)
            done['skipped'] += 1
            continue
        if kind == 'd':
            os.makedirs(full, exist_ok=True)
            os.chmod(full, mode)
        elif kind == 'l':
            os.makedirs(os.path.dirname(full), exist_ok=True)
            if os.path.lexists(full):
                os.remove(full)
            os.symlink(unquote(f[6]), full)
        elif kind == 'f':
            os.makedirs(os.path.dirname(full), exist_ok=True)
            if os.path.isfile(full) and not os.path.islink(full) and b64sum(full) == sum_:
                done['kept'] += 1
                os.chmod(full, mode)
                os.utime(full, ns=(mtime, mtime))
            else:
                files.append((sum_, rel, full, size, mode, mtime))
    with concurrent.futures.ThreadPoolExecutor(WORKERS) as pool:
        jobs = {pool.submit(fetch, s, rel, full, size): (rel, full, mode, mtime) for s, rel, full, size, mode, mtime in files}
        for job in concurrent.futures.as_completed(jobs):
            rel, full, mode, mtime = jobs[job]
            if job.result() == 'changed':
                print('changed since the state, left out:', rel, file=sys.stderr)
                done['skipped'] += 1
                continue
            os.chmod(full, mode)
            os.utime(full, ns=(mtime, mtime))
            done['got'] += 1
    print('downloaded {got}, already here {kept}, left out {skipped}'.format(**done))


main()
`
