package guard

import "testing"

func TestDeliveryFlowBoundaries(t *testing.T) {
	f := DefaultDeliveryFlow()
	facts := map[string]DeliveryFact{}
	for _, k := range []string{"commit", "pull_request", "policy", "merged"} {
		facts[k] = DeliveryFact{Met: true, Actor: "bot"}
	}
	for _, phase := range []string{"before", "after"} {
		r, e := f.Evaluate(phase, facts)
		if e != nil || !r.Allowed {
			t.Fatal(r, e)
		}
	}
	for _, k := range []string{"commit", "pull_request", "policy", "merged"} {
		facts[k] = DeliveryFact{}
		r, e := f.Evaluate("after", facts)
		if e != nil || r.Allowed {
			t.Fatal(k, r, e)
		}
		facts[k] = DeliveryFact{Met: true, Actor: "bot"}
	}
	for _, change := range []func(*DeliveryFlow){
		func(f *DeliveryFlow) { f.Nodes[0].Yes = "ready" }, func(f *DeliveryFlow) { f.Nodes[0].No = "ready" },
		func(f *DeliveryFlow) { f.Nodes[1].No = f.Before }, func(f *DeliveryFlow) { f.Nodes[2].Yes = "absent" },
		func(f *DeliveryFlow) { f.Before = f.After }, func(f *DeliveryFlow) { f.After = f.Before },
		func(f *DeliveryFlow) { f.Nodes = append(f.Nodes, DeliveryNode{ID: "orphan", Kind: "block"}) },
	} {
		g := DefaultDeliveryFlow()
		change(&g)
		if g.Validate() == nil {
			t.Fatalf("invalid flow allowed: %+v", g)
		}
	}
	f.Nodes[0].Actor = "other"
	r, e := f.Evaluate("before", facts)
	if e != nil || r.Allowed {
		t.Fatal(r, e)
	}
	f.Nodes[0].Actor = "BOT"
	r, e = f.Evaluate("before", facts)
	if e != nil || !r.Allowed {
		t.Fatal(r, e)
	}
}
