package client

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
)

// RunIfAsked runs `NAME backup pull|restore-db|verify|keygen|sign …` (args, as os.Args)
// before the application is built: no boot — the client only. Called
// first in main; handled false when args are not such a run.
func RunIfAsked(args []string) (handled bool, code int) {
	if len(args) < 3 || args[1] != "backup" {
		return false, 0
	}
	run := map[string]func(ctx context.Context, name string, args []string, out, errOut io.Writer) error{
		"pull": RunPull, "restore-db": RunRestore, "verify": RunVerify,
		"keygen": RunKeygen, "sign": RunSign,
	}[args[2]]
	if run == nil {
		return false, 0
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, args[0], args[3:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		return true, 1
	}
	return true, 0
}

// RunPull is the command `backup pull` (args its flags): the base by --from
// or BACKUP_URL, the access key by BACKUP_KEY only (never a flag: it would
// be seen in the processes, kept in the history).
func RunPull(ctx context.Context, name string, args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet(name+" backup pull", flag.ContinueOnError)
	fs.SetOutput(errOut)
	from := fs.String("from", os.Getenv("BACKUP_URL"), "the address of the backup as this machine reaches it (BACKUP_URL)")
	state := fs.String("state", "", "the state to bring (none: the newest ready and whole)")
	dest := fs.String("dest", ".", "the directory of the copy")
	workers := fs.Int("workers", 6, "the downloads at a time")
	insecure := fs.Bool("insecure-http", false, "take an http address of another machine (the key and the data without TLS)")
	quiet := fs.Bool("quiet", false, "say only the summary")
	self := fs.Bool("self-update", false, "update this program to the binary of the state first, and run again (https only: the binary is run)")
	fs.Usage = func() {
		fmt.Fprintf(errOut, "usage: BACKUP_KEY=… %s backup pull [flags]\n\n"+
			"Brings a state of the backup into a directory: only what is missing or differs, a file moved\n"+
			"copied locally, what is out of the state kept in %s/trash; run again, it resumes.\n\n", name, Dir)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if *from == "" {
		return fmt.Errorf("the address of the backup: --from or BACKUP_URL")
	}
	key := os.Getenv("BACKUP_KEY")
	if key == "" {
		return fmt.Errorf("the access key: BACKUP_KEY")
	}
	o := Options{Base: *from, Key: key, State: *state, Dest: *dest, Workers: *workers, Insecure: *insecure,
		SelfUpdate: *self}
	if !*quiet {
		o.Log = func(format string, a ...any) { fmt.Fprintf(errOut, format+"\n", a...) }
	}
	r, err := Pull(ctx, o)
	var u *Updated
	if errors.As(err, &u) {
		// the program the binary of the state: run again, the same
		// arguments (no update again to it)
		fmt.Fprintf(errOut, "updated to the binary of the state: running again\n")
		return reexec(u)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "state %s: downloaded %d (%d bytes), copied here %d, mode or time %d, already here %d, checked out %d, to the trash %d, changed since the state %d, left out %d\n",
		r.State, r.Downloaded, r.Bytes, r.Copied, r.Fixed, r.Kept, r.CheckedOut, r.Trashed, r.Changed, r.Skipped)
	return nil
}
