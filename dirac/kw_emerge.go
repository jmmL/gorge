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
//   - under a gorge surface the cast is also one of gorge's potential plays
//     (potentialModeBaseCostEmerged, exp 281): offered when a witness pays
//     the largest candidate's reduced cost and leaves a creature to sacrifice
//     (emergePlanPays), and lowered by tapping that witness before the
//     sacrifice ask (lowerEmergeWitness). Before exp 281 gorge's planner had no "emerged"
//     arm and the option existed only when the floating pool paid it.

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
	if s.emergeGrantStop(k, p, c, o, av) {
		return // kw_tapgrantpair.go
	}
	cd := &k.t.Cards[c]
	gorgeSurface := s.cfg&(cfgGorgeAutopay|cfgGorgeLowering) != 0 && s.g.availX&availWalk == 0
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
			continue // the real walk's offer reads the floating pool; the planner's below
		}
		d.add(MakeAction(AkMayFlash, TCode(o), 0, 0))
		return
	}
	if gorgeSurface && s.emergePlanPays(k, p, c, o, av) {
		// gorge's potential play (potentialModeBaseCostEmerged), lowered
		d.add(MakeAction(AkMayFlash, TCode(o), 0, 0))
	}
}

// emergeWitnessCost is gorge's planned emerge price (potentialModeBaseCost's
// "emerged" row): the emerge cost less the largest mana value among the
// creatures p may sacrifice, with the cost statics. ok is false when p has no
// candidate.
func (s *State) emergeWitnessCost(k *prep, p uint8, c CardID, o Obj) (kop.ManaCost, bool) {
	best := -1
	for m := s.ctrlM[p]; m.any(); m = m.rest() {
		if sl := m.first(); s.emergeCand(k, p, sl) {
			if mv := s.emergeSacMV(k, sl); mv > best {
				best = mv
			}
		}
	}
	if best < 0 {
		return kop.ManaCost{}, false
	}
	return s.adjustCost(k, p, c, o, emergeReduce(k.t.Cards[c].EmergeCost, best)), true
}

// emergeWitnessKept is gorge's planReserving for the emerge cast's
// Sac<1/Creature> part (CR 601.2g-h): the witness for cost with nothing
// reserved when it leaves some candidate creature unsacrificed, else the first
// candidate, in battlefield order, whose reservation (planner.kept: it may
// still tap for mana, but its sacrifice alternative is withheld) leaves a
// witness. An Eldrazi Spawn that is the only creature cannot pay {C} by its
// sacrifice and be the emerge sacrifice too. ok is false when no plan pays.
func (s *State) emergeWitnessKept(k *prep, p uint8, c CardID, o Obj, cost *kop.ManaCost) (kept slotMask, ok bool) {
	var cands [MaxPerm]Slot
	nc := 0
	for m := s.ctrlM[p]; m.any(); m = m.rest() {
		if x := m.first(); s.emergeCand(k, p, x) {
			cands[nc] = x
			nc++
		}
	}
	for i := 1; i < nc; i++ {
		for j := i; j > 0 && s.perms[cands[j]].ts < s.perms[cands[j-1]].ts; j-- {
			cands[j], cands[j-1] = cands[j-1], cands[j]
		}
	}
	if nc == 0 {
		return slotMask{}, false
	}
	// the probe runs before the cast's build: it prices the spell's own
	// payment, so a restricted source the spell may spend counts (Sage of
	// the Unknowable's {C} for a colourless spell; planner.rd)
	rd := payDesc{class: pdSpell, card: c, src: NoSlot, og: s.restrOriginOfObj(o), instant: k.cards[c].instant || s.castFlash(k, p, c)}
	pk := planner{dry: true, try: true, rd: rd, rdSet: true}
	pc := *cost
	s.tapForPK(k, p, &pc, 0, NoObj, false, false, &pk)
	if !pk.found {
		return slotMask{}, false
	}
	if s.sacLeft(&pk, &cands, nc) >= 1 {
		return slotMask{}, true
	}
	for i := 0; i < nc && i < planReservationLimit; i++ {
		r := planner{dry: true, try: true, rd: rd, rdSet: true}
		r.kept.set(cands[i])
		pc := *cost
		s.tapForPK(k, p, &pc, 0, NoObj, false, false, &r)
		if r.found && s.sacLeft(&r, &cands, nc) >= 1 {
			return r.kept, true
		}
	}
	return slotMask{}, false
}

// emergePlanPays reports whether gorge's potential planner finds a witness
// for the emerge cast: the witness price is payable from p's sources and a
// plan leaves a creature to sacrifice (emergeWitnessKept).
func (s *State) emergePlanPays(k *prep, p uint8, c CardID, o Obj, av *avail) bool {
	cost, ok := s.emergeWitnessCost(k, p, c, o)
	if !ok || !s.castAffordsR(k, p, c, s.restrOriginOfObj(o), &cost, av) {
		return false
	}
	_, ok = s.emergeWitnessKept(k, p, c, o, &cost)
	return ok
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
	if s.cfg&(cfgGorgeAutopay|cfgGorgeLowering) != 0 {
		s.lowerEmergeWitness(k, o)
	}
}

// lowerEmergeWitness taps the sources of gorge's planned emerge cast when the
// floating pool does not pay it: the oracle lowers the potential play
// (potentialModeBaseCostEmerged) by activating the witness's mana abilities
// at priority, then casts from the pool, so the sacrifice ask sees the
// floated mana (gorge emergeSacPayable reads the pool). The witness is the
// emerge cost less the largest mana value among the creatures the caster may
// sacrifice (emergeOfferCost with every candidate admitted), composed with
// the cost statics, as the kicked cast's witness is (cast.go).
func (s *State) lowerEmergeWitness(k *prep, o Obj) {
	e := &s.bld().e
	p, c := e.ctrl, e.card
	cost, ok := s.emergeWitnessCost(k, p, c, o)
	if !ok || s.sneakPoolPays(k, p, c, o, &cost) {
		return // the pool pays: gorge's walk offers the cast itself, nothing is lowered
	}
	n0 := s.npend
	if kept, ok := s.emergeWitnessKept(k, p, c, o, &cost); ok && kept.any() {
		// the witness keeps the creature the sacrifice needs (planReserving)
		w := planner{kept: kept}
		s.tapForPK(k, p, &cost, 0, NoObj, false, false, &w)
	} else {
		s.tapFor(k, p, &cost, 0, NoObj)
	}
	if s.npend > n0 {
		s.resolveLowerCounterTriggers(k, n0, k.cards[c].instant || s.castFlash(k, p, c))
	}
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
