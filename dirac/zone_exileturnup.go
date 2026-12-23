package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// exileTurnUpExwExt is ExtExileTurnUpExw: SetState TurnFaceUp over Defined$
// ExiledWith (The Creation of Avacyn). gorge's effSetState turns each
// face-down card in exile among the source's exiled-with cards face up
// (setStateExileTurnUp, events.ExileTurnFaceUp); its fold clears FaceDown
// and keeps the ExiledWith link and the looker. The kernel clears the face
// bits of each such osExw record and keeps the record (zone_exilefacedown.go).
//
//kmanifest:ext ExtExileTurnUpExw
func (s *State) exileTurnUpExwExt(_ *prep, _ *kop.Instr) (ok, done bool) {
	e := &s.res.e
	r := s.cold.objSets
	for i := range r {
		if r[i].kind == 0 {
			break
		}
		rec := &r[i]
		if rec.osKind() != osExw || rec.kind&exwFace == 0 || s.objs[rec.o].zone != kop.ZoneExile {
			continue
		}
		if s.exwHas(rec.o, e.obj, e.kind == seTrigger, e.srcVer) {
			rec.kind &^= exwFace | exwLook1
		}
	}
	return true, true
}

// exwInExile is the MayGuardMoveExw guard: some card in exile is exiled with
// the resolving source (gorge changeZoneOptionalConfirm asks for each object
// its Defined$ ExiledWith set holds; kgen keeps that set to one card).
func (s *State) exwInExile() bool {
	e := &s.res.e
	r := s.cold.objSets
	for i := range r {
		if r[i].kind == 0 {
			break
		}
		rec := &r[i]
		if rec.osKind() == osExw && s.objs[rec.o].zone == kop.ZoneExile && s.exwHas(rec.o, e.obj, e.kind == seTrigger, e.srcVer) {
			return true
		}
	}
	return false
}

// The Optional$ move of Defined$ ExiledWith asks once per card (gorge
// changeZoneOptionalConfirm over exiledWithSet: seat 0's exile, then seat
// 1's, each in zone order) and then moves the cards answered yes together.
// The Creation of Avacyn's set holds two cards when a lore counter is
// removed and put back, so chapter I triggers again (CR 714.2b; exp 179 ev10
// fx-mh3 pair 1019). With more than one card the MayGuardMoveExw ask lists
// the set in res.peek (peekN cards, peekI asked, peekSel the yes bits) and
// marks the pick with restSel 0xFF outside a scry's rest phase (a scry sets
// rfRestPh; no other op reads restSel); each answer re-poses the ask until
// every card is answered, then the move runs over the yes cards only
// (exwCard), or is skipped when there are none. The pick ends with the move.

const exwPickMark = 0xFF

// exwPicking reports whether a per-card exiled-with pick is in progress.
func (s *State) exwPicking() bool {
	r := &s.res
	return r.restSel == exwPickMark && r.flags&rfRestPh == 0 && r.peekN > 0
}

// exwPickStart lists the exiled-with set on the first ask of the pick.
func (s *State) exwPickStart() {
	if s.exwPicking() {
		return
	}
	r := &s.res
	e := &r.e
	n := 0
	for p := 0; p < MaxSeats; p++ {
		pl := &s.pl[p]
		for _, o := range pl.exile[:pl.exileN] {
			if s.exwHas(o, e.obj, e.kind == seTrigger, e.srcVer) && n < len(r.peek) {
				r.peek[n] = o
				n++
			}
		}
	}
	if n < 2 {
		return
	}
	r.peekN, r.peekI, r.peekSel, r.restSel = uint8(n), 0, 0, exwPickMark
}

// exwPickAnswer takes the answer for card peekI: the ask is posed again for
// the next card, or, after the last, the move runs over the kept cards or
// is skipped when none was kept. Always true (the answer is applied).
func (s *State) exwPickAnswer(k *prep, a Action) bool {
	r := &s.res
	if a.Mode() != 0 {
		r.peekSel |= 1 << r.peekI
	}
	r.peekI++
	if r.peekI < r.peekN {
		return true
	}
	if r.peekSel != 0 {
		s.continueRes(k, 0) // the move runs over the kept cards
		return true
	}
	s.exwPickEnd()
	s.continueRes(k, uint8(s.value(k, s.prog(k)[r.pc].A)))
	return true
}

// exwPicked reports whether o was answered yes.
func (s *State) exwPicked(o Obj) bool {
	r := &s.res
	for i := 0; i < int(r.peekN); i++ {
		if r.peek[i] == o {
			return r.peekSel&(1<<i) != 0
		}
	}
	return false
}

// exwPickEnd clears the pick.
func (s *State) exwPickEnd() {
	r := &s.res
	r.peekN, r.peekI, r.peekSel, r.restSel = 0, 0, 0, 0
}
