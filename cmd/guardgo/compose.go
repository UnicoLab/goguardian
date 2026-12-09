package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type packPaths []string

func (p *packPaths) String() string     { return fmt.Sprint([]string(*p)) }
func (p *packPaths) Set(v string) error { *p = append(*p, v); return nil }
func policyCommand(args []string, out, errOut io.Writer) int {
	fail := func(err error) int { fmt.Fprintln(errOut, "GuardGo:", err); return 2 }
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(errOut)
	name := f.String("name", "", "built-in pack name (pack command)")
	cfg := f.String("config", ".guardgo.json", "base policy path")
	var paths packPaths
	f.Var(&paths, "pack", "additive JSON rule pack (repeatable)")
	if err := f.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 {
		return fail(fmt.Errorf("unexpected arguments"))
	}
	if args[0] == "packs" || args[0] == "pack" {
		if len(paths) > 0 {
			return fail(fmt.Errorf("--pack not applicable"))
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if args[0] == "pack" {
			p, err := guard.BuiltinPack(*name)
			if err != nil {
				return fail(err)
			}
			if err = enc.Encode(p); err != nil {
				return fail(err)
			}
			return 0
		}
		ps, err := guard.BuiltinPacks()
		if err != nil {
			return fail(err)
		}
		rows := []map[string]any{}
		for _, p := range ps {
			rows = append(rows, map[string]any{"name": p.Name, "languages": p.Languages, "standards": len(p.Standards), "component_contracts": len(p.Components), "validation_checks": len(p.Checks)})
		}
		if err = enc.Encode(rows); err != nil {
			return fail(err)
		}
		return 0
	}
	explicit := false
	f.Visit(func(opt *flag.Flag) {
		if opt.Name == "config" {
			explicit = true
		}
	})
	if !explicit {
		root, _, err := projectRoot(".")
		if err != nil {
			return fail(err)
		}
		*cfg = filepath.Join(root, activeFile)
	}
	base, err := guard.LoadPolicy(*cfg)
	if err != nil {
		return fail(err)
	}
	if args[0] == "validate-policy" {
		if len(paths) > 0 {
			return fail(fmt.Errorf("--pack only supported by compose"))
		}
		if err = json.NewEncoder(out).Encode(map[string]any{"valid": true, "project": base.Project, "standards": len(base.Standards), "component_contracts": len(base.Components), "mandatory_validation_checks": len(base.ValidationChecks), "note": "Schema and references valid; applicability requires a repository check."}); err != nil {
			return fail(err)
		}
		return 0
	}
	if len(paths) == 0 {
		return fail(fmt.Errorf("at least one --pack required"))
	}
	var packs []guard.RulePack
	for _, path := range paths {
		if strings.HasPrefix(path, "builtin:") {
			p, err := guard.BuiltinPack(strings.TrimPrefix(path, "builtin:"))
			if err != nil {
				return fail(err)
			}
			packs = append(packs, p)
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return fail(err)
		}
		p, err := guard.DecodePack(raw)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", path, err))
		}
		packs = append(packs, p)
	}
	proposed, err := guard.ComposePolicy(base, packs)
	if err != nil {
		return fail(err)
	}
	if err = guard.WritePolicy(out, proposed); err != nil {
		return fail(err)
	}
	return 0
}
