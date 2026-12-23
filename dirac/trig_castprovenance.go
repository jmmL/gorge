package dirac

import (
	"github.com/adams-shaun/gorge/dirac/kop"
)

// Cast provenance. A spell's stack entry carries the zone it
// was cast from and the creatures that convoked it (stackEntry.prov,
// recorded only for a table with a reader: genPrep.anyCastProv). The
// readers see it while the cast is still on the stack or resolving:
//
//   - Tf2CastFromHand on SpellCast: the spell was cast from its owner's
//     hand by the trigger's controller (gorge wasCastFromYourHandByYou;
//     Jodah, the Unifier's line);
//   - Tf2CastFromHand on a TfSelf ETB: the source entered as the resolving
//     spell its controller cast from their hand (Soulhunter Rakshasa:
//     gorge matches ValidCard$ as the event happens, so the enters check,
//     run inside the resolution, is the only read);
//   - Tf2Convoked on a TfSelf ETB: the trigger amount is the number of
//     creatures that convoked the spell, bound as it triggers (gorge
//     Convoked$Amount; Knight-Errant of Eos).
//
// A spell copy has no provenance (copy_gen.go clears prov: it was never
// cast).

// provHand: entry e was cast from its owner's hand by player p.
func (s *State) castFromHandBy(e *stackEntry, p uint8) bool {
	return e.kind == seSpell && kop.Zone(e.prov&7) == kop.ZoneHand && e.ctrl == p && s.objs[e.obj].owner() == p
}

// resSpellOf is the resolving spell's entry when o is the permanent it is
// becoming (the enters checks run inside the resolution), else nil.
func (s *State) resSpellOf(o Obj) *stackEntry {
	if s.res.active && s.res.e.kind == seSpell && s.res.e.obj == o {
		return &s.res.e
	}
	return nil
}

// bindTrigProv binds the pending trigger just queued: its X (Tf2XBound,
// or the entering spell's spend for Tf2SpentBound, trig_xpaid.go)
// and its convoke count (Tf2Convoked, into the amount).
//
//go:noinline
func (s *State) bindTrigProv(a *kop.Ability, tobj Obj) {
	if a.Trig.Flags2&kop.Tf2XBound != 0 && a.Trig.Event == kop.TrigTurnFaceUp {
		// CR 107.3m: the X announced for the turn-up rides the event's amount
		if s.npend > 0 && s.pend[s.npend-1].trigObj == tobj && tobj != NoObj {
			s.pend[s.npend-1].x = objWord(max(0, min(255, int(s.pend[s.npend-1].trigAmt))))
		}
	} else if a.Trig.Flags2&(kop.Tf2XBound|kop.Tf2SpentBound) != 0 {
		s.bindTrigX(tobj, a.Trig.Flags2&kop.Tf2SpentBound != 0)
	}
	if a.Trig.Flags2&kop.Tf2Convoked != 0 && s.npend > 0 && s.pend[s.npend-1].trigObj == tobj && tobj != NoObj {
		n := int16(0)
		if e := s.resSpellOf(tobj); e != nil {
			n = int16(e.prov >> 3)
		}
		s.pend[s.npend-1].trigAmt = n
	}
}

// bindTrigCastHand binds the pending trigger just queued
// (kop.Tf6CastHandBound): its x is 1 when tobj entered as the resolving spell
// ctrl cast from their own hand, else 0 (Amped Raptor's "then if you cast it
// from your hand"; gorge reads the permanent's kept CastInfo as the node
// resolves, the same answer). The body's condition reads x.
//
//go:noinline
func (s *State) bindTrigCastHand(tobj Obj, ctrl uint8) {
	if s.npend == 0 || s.pend[s.npend-1].trigObj != tobj || tobj == NoObj {
		return
	}
	v := objWord(0)
	if e := s.resSpellOf(tobj); e != nil && s.castFromHandBy(e, ctrl) {
		v = 1
	}
	s.pend[s.npend-1].x = v
}

// unbindTrigCastHandGone clears a Tf6CastHandBound trigger's bound x when
// its source is no longer the permanent that entered: gorge reads
// TriggeredCard's CastInfo as the node resolves, and a permanent that left
// the battlefield is a new object with no cast history (CR 400.7), so
// Amped Raptor sacrificed in response exiles nothing (exp 179 ev9 fx-mh3
// pair 469).
func (s *State) unbindTrigCastHandGone(k *prep, e *stackEntry) {
	if e.kind != seTrigger || e.ab >= abCascade || s.res.e.x == 0 {
		return
	}
	if k.t.Cards[e.card].Abilities[e.ab].Trig.Flags6&kop.Tf6CastHandBound == 0 {
		return
	}
	if ob := &s.objs[e.obj]; ob.zone != kop.ZoneBattlefield || ob.ver != e.srcVer {
		s.res.e.x = 0
	}
}
