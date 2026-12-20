package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// The player arm of Ext RemoveCounterAny: "remove a counter from another
// target permanent or opponent" (Etched Slith). gorge's removeCounterAny
// (effects/removecounter.go) lists the player's counter kinds; with one kind
// and no UpTo$ it removes that kind unasked, as the permanent arm does
// (CR 122.8). A player holding two or more kinds is asked the kind, an ask
// the kernel does not model for players: that game stalls
// (StallPlrCtrKind). A removed energy counter is energy lost (CR 107.14):
// the turn tally reads it (value_energypaid.go).

// StallPlrCtrKind: a remove-any-counter on a player holding two or more
// counter kinds (gorge's counter-kind ask), or a kind other than energy and
// poison.
const StallPlrCtrKind = 196

func init() { stallNames[StallPlrCtrKind] = "plrctrkind" }

// rcaPlayer removes up to B counters of player p's one counter kind.
func (s *State) rcaPlayer(k *prep, in *kop.Instr, p uint8) {
	n := s.value(k, in.B)
	if n <= 0 || p >= MaxSeats {
		return
	}
	kinds := 0
	en, poison := s.g.energy[p], s.g.poison[p]
	if en > 0 {
		kinds++
	}
	if poison > 0 {
		kinds++
	}
	exp := 0
	if c := s.plCtrPtr(p, kop.PlCtrExperience); c != nil {
		exp = int(*c)
	}
	if exp > 0 || s.contracts(p) > 0 || s.Rad(p) > 0 {
		kinds = 2 // a kind this arm does not remove: stall rather than guess
	}
	switch {
	case kinds == 0:
	case kinds > 1:
		s.capFull(StallPlrCtrKind)
	case en > 0:
		s.loseEnergy(p, uint8(min(n, 255)))
	default:
		s.g.poison[p] -= min(s.g.poison[p], uint8(min(n, 255)))
	}
}
