package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// A rolling play permission: "exile the top card of your library. You may
// play it until you exile another card with this" (Unstable Amulet, Furious
// Rise). gorge's chain exiles the previous permission's Effect (imprinted on
// the source, ChangeZone Defined$ Imprinted Origin$ Command), clears the
// source's lists, digs one card into exile and registers a permanent
// permission over it that forgets it when it leaves exile, imprinted on the
// source (Effect ImprintOnHost$ True). The kernel keeps the exiled card
// itself on the source's kept list (zone_imprint.go) and its permission as a
// while-exiled record (DurPermanent): ending the old Effect is dropping the
// record of each kept card. A source that left the battlefield keeps nothing
// for its next incarnation (impEnter), so the last card's permission stays,
// as gorge's Effect does once nothing can exile it.

// endMayImprinted is kop.ExtEndMayImprinted: drop the resolving controller's
// while-exiled records over the objects of the resolution's imprinted set.
func (s *State) endMayImprinted() {
	src := s.res.e.obj
	rolled := s.osAnyOf(1 << osRoll)
	if s.g.nimp == 0 && !rolled {
		return
	}
	ctrl := s.res.e.ctrl
	n := 0
	for i := 0; i < int(s.g.nmay); i++ {
		r := *s.mayAt(i)
		if r.dur() == kop.DurPermanent && (r.ctrl == ctrl && s.impHas(r.obj) || rolled && s.rolledBy(r.obj, src)) {
			continue
		}
		*s.mayAt(n) = r
		n++
	}
	s.g.nmay = uint8(n)
}

// gorge ends every ImprintOnHost$ Effect whose Source is the resolving
// object's id (rules EndImprintedEffects), whichever incarnation or
// controller made it: an Amulet bounced in response to its own ability, or
// activated by the opponent who took control of it, still ends the earlier
// permission at its next exile (exp 179 ev10 fx-mh3 pairs 62, 95, 1223).
// The kernel's kept imprinted list is per incarnation, so each permanent
// grant an ImpPersist source makes also notes its source in an osRoll
// record that survives the source's zone changes.

// rollNote records the permanent play grant over o made by the resolving
// ImpPersist source.
func (s *State) rollNote(k *prep, o Obj) {
	e := &s.res.e
	if k.gen == nil || !k.gen.anySrcMem || int(e.card) >= len(k.t.Cards) || !k.t.Cards[e.card].ImpPersist {
		return
	}
	s.osAddAt(osRoll, e.obj, o, s.objs[o].ver)
}

// rolledBy reports whether a grant over o was noted for source src, and
// drops the note when it was.
func (s *State) rolledBy(o, src Obj) bool {
	return s.osDrop(func(r *osRec) bool { return r.o == o && r.src == src && r.osKind() == osRoll }) > 0
}

// rollUnlink is a ClearImprinted$ on src: gorge's imprinted list is how a
// later ChangeZone Defined$ Imprinted reaches an earlier permission's Effect,
// so clearing it (the Amulet's leaves trigger) leaves that permission for
// good: an Amulet bounced and recast no longer ends it (exp 179 ev10 fx-mh3
// pair 1495), while one made after the clear still ends (pair 62).
func (s *State) rollUnlink(src Obj) {
	if src == NoObj || !s.osAnyOf(1<<osRoll) {
		return
	}
	s.osDrop(func(r *osRec) bool { return r.src == src && r.osKind() == osRoll })
}
