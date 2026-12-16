package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// Emerge (CR 702.119a, K:Emerge:<cost>), cold: reached only when the table
// has a card with the keyword (the useEmerge genPrep bit). Copied from gorge
// (rules/emerge.go, legal_walk_hand.go, cast_subcounter.go sacAsk), on the
// Offering cast's machinery (kw_offering.go):
//
//   - the hand offers the "emerged" cast under the plain cast's timing gate,
//     beside it, while some creature its caster controls leaves the emerge
//     cost payable once that creature's mana value comes off (offerEmerge).
//     The cast rides AkMayFlash (kgen refuses Emerge beside may-flash or
//     Offering) and its provenance trigPlMayFlash; the card's HasEmerge picks
//     the route.
//   - the sacrifice is posed through the casualty election stage (build.cas
//     = casElected), before the targets, as gorge's sacAsk poses a reducing
//     sacrifice: one DkChoose/ChCostSacrifice over the creatures whose own
//     reduced cost is payable (gorge emergeSacPayable), asked even with one
//     candidate. The pick is a pkSac pick, settled at payment.
//   - buildCost charges EmergeCost in place of the mana cost, less the
//     picked creature's mana value from the generic part only (gorge
//     reduceGeneric: coloured pips stay), before the cost statics (CR
//     601.2f).
//   - a paid emerge queues nothing (casualtyTrigger).
//
// gorge's planner prices no "emerged" cast (potentialModeBaseCost has no
// arm), so under a gorge surface the option exists only when the floating
// pool pays, the offering cast's rule.

// DebugEmergeNoReduce prices the emerge cast at the full emerge cost
// (mutation testing only: the lockstep must catch it).
var DebugEmergeNoReduce bool

// emergeEntry reports whether e is a spell cast through its emerge cost.
func emergeEntry(k *prep, e *stackEntry) bool {
	return e.kind == seSpell && e.trigPl == trigPlMayFlash && k.t.Cards[e.card].HasEmerge
}

// emergeReduce takes n from c's generic part, floored at zero (gorge
// reduceGeneric).
func emergeReduce(c kop.ManaCost, n int) kop.ManaCost {
	if n >= int(c.Generic) {
		c.Generic = 0
	} else if n > 0 {
		c.Generic -= uint8(n)
	}
	return c
}

// emergeSacMV is permanent sl's mana value as gorge's o.Face().ManaValue()
// reads it: the printed cost offeringSacCost reads (a copy's copied cost,
// none face down).
func (s *State) emergeSacMV(k *prep, sl Slot) int {
	return s.offeringSacCost(k, sl).MV()
}

// emergeCand reports whether sl may be sacrificed for p's emerge: a creature
// p controls that can be sacrificed and is not already committed to another
// cost (gorge SacrificeCostCandidates over Sac<1/Creature>).
func (s *State) emergeCand(k *prep, p uint8, sl Slot) bool {
	return s.isCreature(k, sl) && !s.sacBlocked(k, sl) && !s.picked(s.perms[sl].obj)
}

// offerEmerge offers hand card o's emerge cast (gorge offerEmerge): once,
// when some candidate leaves the reduced cost payable.
//
//go:noinline
func (s *State) offerEmerge(k *prep, d *Decision, p uint8, o Obj, c CardID, av *avail) {
	if s.castHeldOut(o) || k.gen.anyCantCast && s.castForbidden(k, p, c, o) {
		return
	}
	if !s.spellTargetsFeasible(k, c, p) || !s.spellCostsFeasible(k, c, p, o) {
		return
	}
	gorgeSurface := s.cfg&(cfgGorgeAutopay|cfgGorgeLowering) != 0 && s.g.availX&availWalk == 0
	cd := &k.t.Cards[c]
	for m := s.ctrlM[p]; m.any(); m = m.rest() {
		sl := m.first()
		if !s.emergeCand(k, p, sl) {
			continue
		}
		cost := s.adjustCost(k, p, c, o, emergeReduce(cd.EmergeCost, s.emergeSacMV(k, sl))) // spellScope("emerged")
		if !s.castAffordsR(k, p, c, s.restrOriginOfObj(o), &cost, av) {
			continue
		}
		if gorgeSurface && !s.sneakPoolPays(k, p, c, o, &cost) {
			continue // gorge's planner prices no emerged mode
		}
		d.add(MakeAction(AkMayFlash, TCode(o), 0, 0))
		return
	}
}

// beginEmerge casts hand card o through its emerge cost: an ordinary cast,
// never lowered (castFace), marked so buildCost charges the emerge cost, with
// the sacrifice election open.
//
//go:noinline
func (s *State) beginEmerge(k *prep, o Obj) {
	s.beginCast(k, o, castFace, 0)
	s.bld().e.trigPl = trigPlMayFlash
	s.bld().cas = casElected
}

// emergeOptions poses the emerge's sacrifice (gorge sacAsk on the reducing
// Sac part): the creatures whose reduced cost stays payable, in battlefield
// order. false = none remains.
func (s *State) emergeOptions(k *prep, d *Decision) bool {
	e := &s.bld().e
	d.N = 0
	var av avail
	s.availFor(k, e.ctrl, &av)
	gorgeSurface := s.cfg&(cfgGorgeAutopay|cfgGorgeLowering) != 0
	cd := &k.t.Cards[e.card]
	for m := s.ctrlM[e.ctrl]; m.any(); m = m.rest() {
		sl := m.first()
		if !s.emergeCand(k, e.ctrl, sl) {
			continue
		}
		cost := s.adjustCost(k, e.ctrl, e.card, e.obj, emergeReduce(cd.EmergeCost, s.emergeSacMV(k, sl)))
		if s.castAffordsR(k, e.ctrl, e.card, s.restrOriginOfEntry(e), &cost, &av) && (!gorgeSurface || s.sneakPoolPays(k, e.ctrl, e.card, e.obj, &cost)) {
			d.add(MakeAction(AkChoose, TCode(s.perms[sl].obj), 0, 0))
		}
	}
	if d.N == 0 {
		s.bld().cas = 0
		return false
	}
	d.Kind, d.Sub, d.Player = DkChoose, ChCostSacrifice, e.ctrl
	return true
}

// emergeCost is buildCost's emerge arm: the emerge cost, less the picked
// creature's mana value once the election is answered.
func (s *State) emergeCost(k *prep, cd *kop.CardDef) kop.ManaCost {
	c := cd.EmergeCost
	if s.bld().cas != casPaid || DebugEmergeNoReduce {
		return c
	}
	for i := 0; i < int(s.bld().pickN); i++ {
		if s.bld().pickKs[i] != pkSac {
			continue
		}
		ob := &s.objs[s.bld().picks[i]]
		if ob.zone == kop.ZoneBattlefield {
			return emergeReduce(c, s.emergeSacMV(k, ob.slot))
		}
		return emergeReduce(c, k.t.Cards[ob.card].Cost.MV())
	}
	return c
}

// useEmerge: some card of the table has K:Emerge (CardDef.HasEmerge); a
// genPrep use bit, not a field (TestNoNewFixedStateFields).
var useEmerge = newGenUse(func(t *kop.Table) bool {
	for i := range t.Cards {
		if t.Cards[i].HasEmerge {
			return true
		}
	}
	return false
})
