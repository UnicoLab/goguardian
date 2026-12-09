package guard

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// The browser and terminal build the same additive rule packs from these forms.
// Only tokens in the bundled recipe are expanded. User values stay literal.
type Recipe struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Section     string         `json:"section"`
	Fields      []RecipeField  `json:"fields"`
	Pack        map[string]any `json:"pack"`
}
type RecipeField struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Value    string   `json:"value"`
	Options  []string `json:"options,omitempty"`
	Optional bool     `json:"optional,omitempty"`
}

//go:embed recipes.json
var recipeJSON []byte

func Recipes() []Recipe {
	var result []Recipe
	if err := json.Unmarshal(recipeJSON, &result); err != nil {
		panic(err)
	}
	return result
}
func (r Recipe) Create(p Policy, values map[string]string) (Policy, error) {
	tokens := map[string]any{}
	for _, f := range r.Fields {
		v := strings.TrimSpace(values[f.Key])
		if v == "" && !f.Optional {
			return Policy{}, fmt.Errorf("%s is required", f.Label)
		}
		if len(f.Options) > 0 && !containsString(f.Options, v) {
			return Policy{}, fmt.Errorf("choose a valid %s", f.Label)
		}
		tokens["@"+f.Key] = v
	}
	list := func(s string) []string {
		a := []string{}
		for _, part := range strings.Split(s, ",") {
			if v := strings.TrimSpace(part); v != "" {
				a = append(a, v)
			}
		}
		return a
	}
	tokens["@command"] = append([]string{strings.TrimSpace(values["program"])}, list(values["args"])...)
	tokens["@importsList"] = list(values["imports"])
	tokens["@modulePattern"] = "^" + regexp.QuoteMeta(strings.TrimSpace(values["module"])) + "$"
	ids := map[string]bool{}
	for _, s := range p.Standards {
		ids[s.ID] = true
	}
	for _, c := range p.Components {
		ids[c.ID] = true
	}
	for _, c := range p.ValidationChecks {
		ids[c.ID] = true
	}
	for i := 1; ; i++ {
		id := fmt.Sprintf("custom-%d", i)
		if r.Section == "standards" {
			id = fmt.Sprintf("STD.CUSTOM_%d", i)
		}
		if !ids[id] {
			tokens["@id"] = id
			break
		}
	}
	var expand func(any) any
	expand = func(x any) any {
		switch v := x.(type) {
		case string:
			if a, ok := tokens[v]; ok {
				return a
			}
		case []any:
			a := make([]any, len(v))
			for i, el := range v {
				a[i] = expand(el)
			}
			return a
		case map[string]any:
			a := map[string]any{}
			for k, el := range v {
				a[k] = expand(el)
			}
			return a
		}
		return x
	}
	obj := expand(r.Pack).(map[string]any)
	obj["version"] = 1
	obj["name"] = r.Title
	b, err := json.Marshal(obj)
	if err != nil {
		return Policy{}, err
	}
	pack, err := DecodePack(b)
	if err != nil {
		return Policy{}, err
	}
	return ComposePolicy(p, []RulePack{pack})
}
