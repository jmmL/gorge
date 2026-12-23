package rules

import (
	"testing"

	"github.com/adams-shaun/gorge/engine/decision"
	"github.com/adams-shaun/gorge/engine/state"
)

// emergePotential is the potential plan of Twisted Riddlekeeper's "emerged"
// cast, or false when the planner lists none.
func emergePotential(t *testing.T, e *Engine, id state.ObjID) (PotentialPlan, bool) {
	t.Helper()
	for _, pp := range e.PotentialPaymentPlans(0) {
		if pp.Action.Kind == "cast" && pp.Action.Obj == id && pp.Action.Mode == "emerged" {
			return pp, true
		}
	}
	return PotentialPlan{}, false
}

// TestPotentialPlansPriceEmerge: the Emerge cast (CR 702.119a) is planned from
// the untapped lands like any other cast mode. Before the "emerged" row in
// potentialModeBaseCost the planner answered "shape", so a player paying from
// its lands (the autopay surface) never emerged: Twisted Riddlekeeper,
// Herigast and Crabomination were offered it only from a floating pool (exp
// 281). The row prices the emerge cost less the largest mana value among the
// creatures the caster could sacrifice (the cheapest reduced cost; the
// sacrifice ask then offers every candidate the witness still pays).
func TestPotentialPlansPriceEmerge(t *testing.T) {
	t.Parallel()
	board := func(t *testing.T, sacName string, lands ...string) (*Engine, state.ObjID, state.ObjID) {
		e := handEngine(t, corpusCard(t, "Twisted Riddlekeeper"))
		id := e.G.Zone(state.ZHand, 0)[0]
		for _, l := range lands {
			putOnBattlefield(t, e, 0, corpusCard(t, l))
		}
		sac := putOnBattlefield(t, e, 0, corpusCard(t, sacName))
		return e, id, sac
	}
	// {5}{C}{U} less Hill Giant's 4 is {1}{C}{U}: Wastes, Island, Island.
	t.Run("lands pay the reduced cost", func(t *testing.T) {
		e, id, sac := board(t, "Hill Giant", "Wastes", "Island", "Island")
		pp, ok := emergePotential(t, e, id)
		if !ok {
			t.Fatalf("no potential emerged cast: %+v", e.PotentialPaymentPlans(0))
		}
		if pp.Reason != "" || pp.Plan == nil {
			t.Fatalf("emerged cast: reason %q detail %q plan %v, want a witness", pp.Reason, pp.Detail, pp.Plan)
		}
		// Lower the witness the way the autopay surface does: float its
		// mana, then the real walk offers the emerged cast and the
		// sacrifice ask offers Hill Giant.
		for _, a := range pp.Plan.Activations {
			floatFrom(t, e, a.Source)
		}
		d := paymentPlanReask(t, e)
		opt := -1
		for _, o := range d.Options {
			if o.Kind == "cast" && o.Obj == id && o.Mode == "emerged" {
				opt = o.Index
			}
		}
		if opt < 0 {
			t.Fatalf("pool %v: the real walk offers no emerged cast after the witness: %+v", e.G.Players[0].Pool, d.Options)
		}
		if err := e.Submit(decision.Intent{Seq: d.Seq, Player: d.Player, Choices: []int{opt}}); err != nil {
			t.Fatalf("emerged cast: %v", err)
		}
		paymentPlanChooseObj(t, e, sac)
	})
	// Without the {C} source the reduced cost is unpayable.
	t.Run("no colorless source", func(t *testing.T) {
		e, id, _ := board(t, "Hill Giant", "Island", "Island", "Island")
		if pp, ok := emergePotential(t, e, id); ok && pp.Plan != nil {
			t.Fatalf("emerged cast planned without a {C} source: %+v", pp)
		}
	})
	// A prototyped creature reduces by its prototype cost's mana value (CR
	// 718.3b): Frogmyr Enforcer prototyped ({3}{R}) is 4, not its printed 7,
	// so the emerge costs {1}{C}{U} and two lands do not pay it.
	t.Run("prototyped sacrifice", func(t *testing.T) {
		e, id, sac := board(t, "Frogmyr Enforcer", "Wastes", "Island")
		e.G.Obj(sac).CastFlags |= state.FlagPrototype
		if mv := state.ManaValue(e.G, e.G.Obj(sac)); mv != 4 {
			t.Fatalf("precondition: prototyped Frogmyr Enforcer mana value %d, want 4", mv)
		}
		if pp, ok := emergePotential(t, e, id); ok && pp.Plan != nil {
			t.Fatalf("emerged cast planned at {C}{U} for a prototyped sacrifice: %+v", pp)
		}
		putOnBattlefield(t, e, 0, corpusCard(t, "Island"))
		if pp, ok := emergePotential(t, e, id); !ok || pp.Plan == nil {
			t.Fatalf("emerged cast not planned at {1}{C}{U} from three lands: %+v", pp)
		}
	})
	// A two-drop leaves {3}{C}{U}: three lands are not enough.
	t.Run("small sacrifice", func(t *testing.T) {
		e, id, _ := board(t, "Grizzly Bears", "Wastes", "Island", "Island")
		if pp, ok := emergePotential(t, e, id); ok && pp.Plan != nil {
			t.Fatalf("emerged cast planned at {3}{C}{U} from three lands: %+v", pp)
		}
	})
}
