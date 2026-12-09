package guard

import (
	"fmt"
	"regexp"
	"strings"
)

// Delivery decisions read facts from a verified provider. Simulation supplies
// separate hypothetical facts and never creates delivery evidence.
type DeliveryNode struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Actor string `json:"actor,omitempty"`
	Yes   string `json:"yes,omitempty"`
	No    string `json:"no,omitempty"`
}
type DeliveryFlow struct {
	Before string         `json:"before_merge"`
	After  string         `json:"after_merge"`
	Nodes  []DeliveryNode `json:"nodes"`
}
type DeliveryFact struct {
	Met    bool   `json:"met"`
	Actor  string `json:"actor,omitempty"`
	Detail string `json:"detail"`
}
type DeliveryStep struct {
	Node   string `json:"node"`
	Kind   string `json:"kind"`
	Met    bool   `json:"met"`
	Detail string `json:"detail"`
	Next   string `json:"next,omitempty"`
}
type DeliveryTrace struct {
	Allowed bool           `json:"allowed"`
	Phase   string         `json:"phase"`
	Steps   []DeliveryStep `json:"steps"`
	Reason  string         `json:"reason"`
}

func DefaultDeliveryFlow() DeliveryFlow {
	return DeliveryFlow{Before: "commit", After: "merged", Nodes: []DeliveryNode{
		{ID: "commit", Kind: "commit", Yes: "pull-request", No: "hold"},
		{ID: "pull-request", Kind: "pull_request", Yes: "project-rules", No: "hold"},
		{ID: "project-rules", Kind: "policy", Yes: "ready", No: "hold"},
		{ID: "merged", Kind: "merged", Yes: "commit", No: "hold"}, {ID: "ready", Kind: "allow"}, {ID: "hold", Kind: "block"},
	}}
}

var flowID = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,47}$`)

func (f DeliveryFlow) Validate() error {
	if len(f.Nodes) < 3 || len(f.Nodes) > 32 {
		return fmt.Errorf("delivery flow needs 3 to 32 nodes")
	}
	nodes := map[string]DeliveryNode{}
	for _, n := range f.Nodes {
		if !flowID.MatchString(n.ID) || nodes[n.ID].ID != "" {
			return fmt.Errorf("invalid or duplicate delivery node %q", n.ID)
		}
		nodes[n.ID] = n
		switch n.Kind {
		case "commit", "pull_request", "merged", "policy", "ready_for_review", "signed_commit":
			if n.Yes == "" || n.No == "" {
				return fmt.Errorf("connect both Yes and No on %s", n.ID)
			}
		case "allow", "block":
			if n.Yes != "" || n.No != "" {
				return fmt.Errorf("terminal node %s cannot have outgoing edges", n.ID)
			}
		default:
			return fmt.Errorf("unknown delivery decision %q", n.Kind)
		}
		if n.Actor != "" && (n.Kind != "commit" && n.Kind != "pull_request" && n.Kind != "merged" || len(n.Actor) > 100 || strings.ContainsAny(n.Actor, " \t\r\n/")) {
			return fmt.Errorf("invalid GitHub actor on %s", n.ID)
		}
	}
	// Bound work by (node,phase,known-positive facts). Require successful paths
	// to prove each core fact so a rewired No branch cannot approve a delivery.
	reach := map[string]bool{}
	for _, phase := range []string{"before", "after"} {
		start := f.Before
		if phase == "after" {
			start = f.After
		}
		vis := map[string]bool{}
		done := map[string]bool{}
		canPass := false
		var walk func(string, int) error
		walk = func(id string, mask int) error {
			n, ok := nodes[id]
			if !ok {
				return fmt.Errorf("delivery flow points to missing node %q", id)
			}
			if vis[id] {
				return fmt.Errorf("delivery flow cycle at %s", id)
			}
			k := fmt.Sprintf("%s/%d", id, mask)
			if done[k] {
				return nil
			}
			done[k] = true
			reach[id] = true
			if n.Kind == "block" {
				return nil
			}
			if n.Kind == "allow" {
				need := 7
				if phase == "after" {
					need = 15
				}
				if mask&need != need {
					return fmt.Errorf("the %s-merge route can allow delivery without confirming the commit, pull request, project rules%s", phase, map[bool]string{true: " and merge"}[phase == "after"])
				}
				canPass = true
				return nil
			}
			if phase == "before" && n.Kind == "merged" {
				return fmt.Errorf("use the merge decision only on the after-merge route")
			}
			vis[id] = true
			defer delete(vis, id)
			bit := map[string]int{"commit": 1, "pull_request": 2, "policy": 4, "merged": 8}[n.Kind]
			if e := walk(n.Yes, mask|bit); e != nil {
				return e
			}
			return walk(n.No, mask&^bit)
		}
		if e := walk(start, 0); e != nil {
			return e
		}
		if !canPass {
			return fmt.Errorf("%s-merge route needs a path to an Allow node", phase)
		}
	}
	if len(reach) != len(nodes) {
		return fmt.Errorf("connect or remove unreachable delivery nodes")
	}
	return nil
}
func (f DeliveryFlow) Evaluate(phase string, facts map[string]DeliveryFact) (DeliveryTrace, error) {
	r := DeliveryTrace{Phase: phase, Steps: []DeliveryStep{}}
	if e := f.Validate(); e != nil {
		return r, e
	}
	id := f.Before
	if phase == "after" {
		id = f.After
	} else if phase != "before" {
		return r, fmt.Errorf("choose before or after")
	}
	nodes := map[string]DeliveryNode{}
	for _, n := range f.Nodes {
		nodes[n.ID] = n
	}
	for range f.Nodes {
		n := nodes[id]
		if n.Kind == "allow" || n.Kind == "block" {
			r.Allowed = n.Kind == "allow"
			r.Steps = append(r.Steps, DeliveryStep{Node: id, Kind: n.Kind, Met: r.Allowed, Detail: n.Kind})
			if r.Allowed {
				r.Reason = "All decisions on this route passed."
			} else if r.Reason == "" {
				r.Reason = "The flow reached a Hold decision."
			}
			return r, nil
		}
		fact := facts[n.Kind]
		met := fact.Met
		detail := fact.Detail
		if detail == "" {
			detail = "No evidence for " + n.Kind
		}
		if n.Actor != "" && !strings.EqualFold(n.Actor, fact.Actor) {
			met = false
			detail = fmt.Sprintf("%s · expected GitHub account %s, observed %q", detail, n.Actor, fact.Actor)
		}
		next := n.No
		if met {
			next = n.Yes
		} else {
			r.Reason = detail
		}
		r.Steps = append(r.Steps, DeliveryStep{Node: id, Kind: n.Kind, Met: met, Detail: detail, Next: next})
		id = next
	}
	return r, fmt.Errorf("delivery flow did not terminate")
}
