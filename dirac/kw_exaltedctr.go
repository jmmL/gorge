package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// Exalted counters (CR 122.1b): each exalted counter on a permanent gives it
// an instance of exalted (CR 702.83a, 702.83b), Emissary of Soulfire's
// "put an exalted counter on target creature you control". gorge derives
// one Exalted keyword per counter KIND present, however many counters
// (Forge's keyword-counter static, cards.CounterKeyword: two exalted counters
// trigger once, exp 179 ev7 std-mh3 pair 18), and queues the derived
// instances beyond the printed lines in its keyword walk (rules/melee.go
// checkGrantedAttackPumpTriggers, exalted_granted.go), the walk a granted
// Exalted takes too: so the kernel lists one granted-exalted trigger for a
// permanent with any exalted counter, after the slot's other granted
// triggers. The trigger is the
// latent "GrantedExalted" shape kgen gives the card that puts the counter
// (kop.Ability.ExaltedTrig), wherever that card now is: the counters keep
// their meaning after it leaves.

// prepExaltCtr records the first card of the table that carries the
// exalted trigger shape.
func prepExaltCtr(g *genPrep, c *kop.CardDef, id CardID) {
	if g.exaltCtr {
		return
	}
	for j := range c.Abilities {
		if a := &c.Abilities[j]; a.ExaltedTrig && a.Kind == kop.AbTriggered {
			g.exaltCtr, g.exaltCard, g.exaltAb = true, id, uint8(j)
			return
		}
	}
}

// exaltCtrHosts adds to m the battlefield permanents that hold an exalted
// counter: listeners of the attack event.
func (s *State) exaltCtrHosts(k *prep, m slotMask) slotMask {
	for x := s.occ; x.any(); x = x.rest() {
		if sl := x.first(); s.perms[sl].ctrN(s, int(kop.CtrExalted)) > 0 {
			m = m.with(sl)
		}
	}
	return m
}

// exaltCtrTriggers lists the slot's exalted-counter instance (one, whatever
// the count). A loss of all abilities takes it only when the effect is newer
// than the exalted counter (CR 613.7, gorge appendNewerCounterKeywords: the
// counter's grant has the counter's timestamp, so a counter put on after an
// Aura's "loses all abilities" keeps its exalted; exp 179 ev7 std-mh3 pair
// 740, Utter Insignificance).
func (s *State) exaltCtrTriggers(k *prep, sl Slot, ev func(a *kop.Ability) bool, f func(l trigListener, a *kop.Ability)) {
	p := &s.perms[sl]
	if p.ctrN(s, int(kop.CtrExalted)) <= 0 {
		return
	}
	if s.genLost(k, sl) {
		if ts, lost := s.lossAt(k, sl); lost && !s.exaltCtrNewer(p, ts) {
			return
		}
	}
	g := k.gen
	a := &k.t.Cards[g.exaltCard].Abilities[g.exaltAb]
	if !ev(a) {
		return
	}
	f(trigListener{obj: p.obj, sl: sl, ctrl: p.ctrl, card: g.exaltCard, ab: g.exaltAb}, a)
}

// exaltCtrNewer reports whether p holds an exalted counter put on after
// timestamp ts (ctrKwNewer's read, for the one kind).
func (s *State) exaltCtrNewer(p *perm, ts uint16) bool {
	for i := range p.ck {
		if p.ck[i] == uint16(kop.CtrExalted) && p.cn[i] != 0 && p.cs[i] > ts {
			return true
		}
	}
	for _, e := range s.ctrOverOf(p.obj, 0) {
		if e.kind == uint16(kop.CtrExalted) && e.n != 0 && e.ts > ts {
			return true
		}
	}
	return false
}
