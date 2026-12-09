package main

import (
	"embed"
	"html/template"
	"io"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type StudioModel struct {
	Recipes         []guard.Recipe             `json:"recipes"`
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
	return uiTemplates.ExecuteTemplate(out, "studio.html", StudioModel{Recipes: guard.Recipes(), Policy: p, Inventory: d, Packs: packs, Recommendations: guard.RecommendPacks(d), Source: source, PolicySHA: sha, Version: version})
}

//go:embed ui/*.html ui/*.css ui/*.js
var uiFiles embed.FS

// Only checked-in stylesheet and script files use these trusted template types.
// All repository data continues to pass through html/template contextual escaping.
func asset(name string) string {
	data, err := uiFiles.ReadFile("ui/" + name)
	if err != nil {
		panic(err)
	}
	return string(data)
}

var uiTemplates = template.Must(template.New("workspace").Funcs(template.FuncMap{
	"css":          func() template.CSS { return template.CSS(asset("workspace.css")) },
	"studioScript": func() template.JS { return template.JS(asset("studio.js")) },
	"reviewScript": func() template.JS { return template.JS(asset("review.js")) },
	"status":       statusFor,
}).ParseFS(uiFiles, "ui/*.html"))
