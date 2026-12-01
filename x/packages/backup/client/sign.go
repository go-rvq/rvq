package client

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/go-rvq/rvq/x/packages/backup"
)

// RunKeygen is the command `backup keygen` (args its flags): a new key of
// the signature of the binaries — its private key in a file of its own
// (0600, never one there already), its public key said (what the clients
// trust: TrustedKeys).
func RunKeygen(_ context.Context, name string, args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet(name+" backup keygen", flag.ContinueOnError)
	fs.SetOutput(errOut)
	file := fs.String("out", "", "the file of the private key (made, 0600; kept by who builds, never on the server)")
	fs.Usage = func() {
		fmt.Fprintf(errOut, "usage: %s backup keygen --out FILE\n\n"+
			"Makes a key of the signature of the binaries: the private key in FILE, the public one said.\n\n", name)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *file == "" || fs.NArg() > 0 {
		fs.Usage()
		return fmt.Errorf("the file of the key: --out")
	}
	priv, pub, err := backup.GenerateSigningKey()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(*file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintln(f, priv); err == nil {
		err = f.Close()
	} else {
		f.Close()
	}
	if err != nil {
		os.Remove(*file)
		return err
	}
	fmt.Fprintf(out, "the private key: %s\nthe public key (TrustedKeys): %s\n", *file, pub)
	return nil
}

// RunSign is the command `backup sign` (args its flags and the binary): the
// signature of the binary by the private key, issued now, in <binary>.sig
// (the line of another key kept).
func RunSign(_ context.Context, name string, args []string, out, errOut io.Writer) error {
	fs := flag.NewFlagSet(name+" backup sign", flag.ContinueOnError)
	fs.SetOutput(errOut)
	key := fs.String("key", os.Getenv("BACKUP_SIGN_KEY_FILE"), "the file of the private key (BACKUP_SIGN_KEY_FILE)")
	platform := fs.String("platform", runtime.GOOS+"/"+runtime.GOARCH, "the platform of the binary, GOOS/GOARCH")
	fs.Usage = func() {
		fmt.Fprintf(errOut, "usage: %s backup sign --key FILE [--platform GOOS/GOARCH] BINARY\n\n"+
			"Signs the binary: BINARY%s beside it, what a client updating itself checks.\n\n", name, backup.SigSuffix)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *key == "" || fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("the key (--key) and the binary")
	}
	priv, err := backup.ReadPrivateKey(*key)
	if err != nil {
		return err
	}
	bin := fs.Arg(0)
	fi, err := os.Stat(bin)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s: not a file", bin)
	}
	sum, err := backup.SumFile(nil, bin, fi)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(bin + backup.SigSuffix)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := writeFileAtomic(bin+backup.SigSuffix, backup.AddSignature(old, priv, sum, *platform, time.Now().Unix())); err != nil {
		return err
	}
	// the signature is public: read by the server as the binary is
	if err := os.Chmod(bin+backup.SigSuffix, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "signed: %s%s (%s)\n", bin, backup.SigSuffix, *platform)
	return nil
}
