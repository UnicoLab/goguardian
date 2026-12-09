package main

import (
	_ "embed"
	"html/template"
	"io"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type StudioModel struct {
	Policy          guard.Policy               `json:"policy"`
	Inventory       guard.Discovery            `json:"inventory"`
	Packs           []guard.RulePack           `json:"packs"`
	Recommendations []guard.PackRecommendation `json:"recommendations"`
	Source          string                     `json:"source"`
	PolicySHA       string                     `json:"policy_sha256,omitempty"`
	Version         string                     `json:"version"`
}

func writeStudio(out io.Writer, p guard.Policy, d guard.Discovery, source, sha string) error {
	packs, e := guard.BuiltinPacks()
	if e != nil {
		return e
	}
	return studioTemplate.Execute(out, StudioModel{Policy: p, Inventory: d, Packs: packs, Recommendations: guard.RecommendPacks(d), Source: source, PolicySHA: sha, Version: version})
}

//go:embed ui/studio.html
var studioHTML string

var studioTemplate = template.Must(template.New("studio").Parse(studioHTML))
