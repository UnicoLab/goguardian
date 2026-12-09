package guard

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// RulePack is additive. It cannot change existing rules, exclusions, exceptions,
// policy versions or severity. Use a reviewed new policy for those changes.
type RulePack struct {
	Version           int                 `json:"version"`
	Name              string              `json:"name"`
	Languages         []string            `json:"languages,omitempty"`
	PythonRoots       []string            `json:"python_roots,omitempty"`
	TypeScriptAliases map[string]string   `json:"typescript_aliases,omitempty"`
	Standards         []Standard          `json:"standards,omitempty"`
	Components        []ComponentContract `json:"component_contracts,omitempty"`
	Checks            []ValidationCheck   `json:"validation_checks,omitempty"`
	Protected         []string            `json:"protected_paths,omitempty"`
	Dependencies      []string            `json:"dependency_files,omitempty"`
	ProtectedTests    []string            `json:"protected_test_paths,omitempty"`
	RequiredPaths     []string            `json:"required_paths,omitempty"`
	Layers            []Layer             `json:"layers,omitempty"`
	RequireLayer      []string            `json:"require_layer_for,omitempty"`
	FileRules         []FileRule          `json:"file_rules,omitempty"`
	TextRules         []TextRule          `json:"text_rules,omitempty"`
	NewTextRules      []TextRule          `json:"new_text_rules,omitempty"`
}

func DecodePack(raw []byte) (RulePack, error) {
	var p RulePack
	if err := strictJSON(raw, &p); err != nil {
		return p, err
	}
	if p.Version != 1 || strings.TrimSpace(p.Name) == "" {
		return p, fmt.Errorf("pack needs version 1 and name")
	}
	return p, nil
}
func appendUnique(dst []string, src ...string) []string {
	for _, v := range src {
		if !containsString(dst, v) {
			dst = append(dst, v)
		}
	}
	return dst
}
func ComposePolicy(base Policy, packs []RulePack) (Policy, error) {
	// Deep copy avoids mutating caller policy/maps even if composition fails.
	raw, err := json.Marshal(base)
	if err != nil {
		return Policy{}, err
	}
	var p Policy
	if err = json.Unmarshal(raw, &p); err != nil {
		return p, err
	}
	for _, pack := range packs {
		if pack.Version != 1 || strings.TrimSpace(pack.Name) == "" {
			return Policy{}, fmt.Errorf("invalid pack")
		}
		p.Analysis.Languages = appendUnique(p.Analysis.Languages, pack.Languages...)
		p.Analysis.PythonRoots = appendUnique(p.Analysis.PythonRoots, pack.PythonRoots...)
		if len(pack.TypeScriptAliases) > 0 && p.Analysis.TypeScriptAliases == nil {
			p.Analysis.TypeScriptAliases = map[string]string{}
		}
		for k, v := range pack.TypeScriptAliases {
			if old, ok := p.Analysis.TypeScriptAliases[k]; ok && old != v {
				return Policy{}, fmt.Errorf("pack %s conflicts with TypeScript alias %s", pack.Name, k)
			}
			p.Analysis.TypeScriptAliases[k] = v
		}
		p.Standards = append(p.Standards, pack.Standards...)
		p.Components = append(p.Components, pack.Components...)
		p.ValidationChecks = append(p.ValidationChecks, pack.Checks...)
		p.Protected = appendUnique(p.Protected, pack.Protected...)
		p.Dependencies = appendUnique(p.Dependencies, pack.Dependencies...)
		p.ProtectedTests = appendUnique(p.ProtectedTests, pack.ProtectedTests...)
		p.RequiredPaths = appendUnique(p.RequiredPaths, pack.RequiredPaths...)
		p.RequireLayer = appendUnique(p.RequireLayer, pack.RequireLayer...)
		p.Layers = append(p.Layers, pack.Layers...)
		p.FileRules = append(p.FileRules, pack.FileRules...)
		p.TextRules = append(p.TextRules, pack.TextRules...)
		p.NewTextRules = append(p.NewTextRules, pack.NewTextRules...)
	}
	if err = p.Validate(); err != nil {
		return Policy{}, err
	}
	return p, nil
}
func WritePolicy(w io.Writer, p Policy) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}

//go:embed presets/*.json
var presetFiles embed.FS

func BuiltinPacks() ([]RulePack, error) {
	entries, err := presetFiles.ReadDir("presets")
	if err != nil {
		return nil, err
	}
	out := make([]RulePack, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		p, err := BuiltinPack(strings.TrimSuffix(entry.Name(), ".json"))
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}
func BuiltinPack(name string) (RulePack, error) {
	if !regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`).MatchString(name) {
		return RulePack{}, fmt.Errorf("invalid builtin pack name")
	}
	raw, err := presetFiles.ReadFile("presets/" + name + ".json")
	if err != nil {
		return RulePack{}, fmt.Errorf("unknown builtin pack %q", name)
	}
	return DecodePack(raw)
}
