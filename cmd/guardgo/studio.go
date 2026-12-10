package main

import (
	"embed"
	"html/template"
	"io"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type StudioModel struct {
	DefaultFlow     guard.DeliveryFlow         `json:"default_flow"`
	Preview         *guard.Report              `json:"preview,omitempty"`
	Live            *liveInfo                  `json:"live,omitempty"`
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
	return studioPage(out, p, d, source, sha, nil)
}
func studioPage(out io.Writer, p guard.Policy, d guard.Discovery, source, sha string, live *liveInfo, previews ...*guard.Report) error {
	return renderStudio(out, "studio.html", p, d, source, sha, live, previews...)
}

func renderStudio(out io.Writer, name string, p guard.Policy, d guard.Discovery, source, sha string, live *liveInfo, previews ...*guard.Report) error {
	var preview *guard.Report
	if len(previews) > 0 {
		preview = previews[0]
	}
	packs, e := guard.BuiltinPacks()
	if e != nil {
		return e
	}
	return uiTemplates.ExecuteTemplate(out, name, StudioModel{DefaultFlow: guard.DefaultDeliveryFlow(), Preview: preview, Live: live, Recipes: guard.Recipes(), Policy: p, Inventory: d, Packs: packs, Recommendations: guard.RecommendPacks(d), Source: source, PolicySHA: sha, Version: displayVersion()})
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
	"css":             func() template.CSS { return template.CSS(asset("workspace.css")) },
	"studioScript":    func() template.JS { return template.JS(asset("studio.js")) },
	"flowScript":      func() template.JS { return template.JS(asset("flow.js")) },
	"composerScript":  func() template.JS { return template.JS(asset("composer.js")) },
	"guideScript":     func() template.JS { return template.JS(asset("guide.js")) },
	"structureModel":  func() template.JS { return template.JS(asset("structure-model.js")) },
	"structureScript": func() template.JS { return template.JS(asset("structure.js")) },
	"structureCSS":    func() template.CSS { return template.CSS(asset("structure.css")) },
	"wbCSS":           func() template.CSS { return template.CSS(asset("workbench.css")) },
	"wbCatalog":       func() template.JS { return template.JS(asset("workbench-catalog.js")) },
	"wbFields":        func() template.JS { return template.JS(asset("workbench-fields.js")) },
	"wbScript":        func() template.JS { return template.JS(asset("workbench.js")) },
	"wbTools":         func() template.JS { return template.JS(asset("workbench-tools.js")) },
	"reviewScript":    func() template.JS { return template.JS(asset("review.js")) },
	"status":          statusFor,
}).ParseFS(uiFiles, "ui/*.html"))
