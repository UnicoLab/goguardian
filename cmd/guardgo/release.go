package main

import (
	"flag"
	"fmt"
	"github.com/UnicoLab/goguardian/internal/guard"
	"io"
	"os"
	"path/filepath"
)

func releaseCommand(args []string, out, errOut io.Writer) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "GuardGo:", e); return 2 }
	cmd := args[0]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(errOut)
	dir := f.String("dir", "dist", "asset directory")
	manifest := f.String("manifest", "SHA256SUMS", "checksum manifest basename")
	key := f.String("key", "", "key file; private for sign, pinned public for verify")
	signature := f.String("signature", "SHA256SUMS.sig", "signature basename")
	if e := f.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *key == "" || filepath.Base(*manifest) != *manifest || filepath.Base(*signature) != *signature || f.NArg() != 0 {
		return fail(fmt.Errorf("--key required; manifest/signature must be basenames"))
	}
	raw, e := os.ReadFile(filepath.Join(*dir, *manifest))
	if e != nil {
		return fail(e)
	}
	k, e := os.ReadFile(*key)
	if e != nil {
		return fail(e)
	}
	if cmd == "release-sign" {
		v, e := guard.SignRelease(*dir, raw, string(k))
		if e != nil {
			return fail(e)
		}
		if e = writeNew(filepath.Join(*dir, *signature), []byte(v+"\n")); e != nil {
			return fail(e)
		}
		fmt.Fprintln(out, "Signed checksum manifest")
		return 0
	}
	sig, e := os.ReadFile(filepath.Join(*dir, *signature))
	if e != nil {
		return fail(e)
	}
	if e = guard.VerifyRelease(*dir, raw, string(k), string(sig)); e != nil {
		return fail(e)
	}
	fmt.Fprintln(out, "Verified signature and all listed assets")
	return 0
}
