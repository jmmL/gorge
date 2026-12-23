package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// StallStackKwGrant as a pair refusal (kop.PairGuard): a granted convoke or
// improvise (a StatStackKw static, printed or in an emblem: Archway of
// Innovation's "the next spell you cast this turn has improvise") beside a
// card cast by a route whose convoke/improvise announcement the kernel has not
// verified against gorge's (grantRouteStalls: offering, plot, warp, sneak,
// web-slinging, may-flash, mayhem, harmonize). Those matchups are refused at
// their start.
//
// Emerge is not refused: the game stops when a live grant covers a card whose
// emerge cast could be offered (emergeGrantStop), since gorge prices that offer
// with the granted keyword and the kernel does not. A grant that cannot reach
// the card (Party Thrasher's noncreature spells from exile, Twisted
// Riddlekeeper) never stops it.

// emergeGrantStop stops the game when hand card o of p has a granted convoke or
// improvise and its emerge cast could be offered: some sacrifice leaves the
// emerge cost payable with every tap the granted keyword allows credited
// (convokeCredit), which is the most either engine allows. It reports whether it
// did. Short of that neither offers the cast and the game goes on.
func (s *State) emergeGrantStop(k *prep, p uint8, c CardID, o Obj, av *avail) bool {
	if !k.gen.anyStackKw || !s.tapPays(k, p, c, o, true) {
		return false
	}
	for m := s.ctrlM[p]; m.any(); m = m.rest() {
		sl := m.first()
		if !s.emergeCand(k, p, sl) {
			continue
		}
		cost := s.convokeCredit(k, p, c, o, emergeReduce(k.t.Cards[c].EmergeCost, s.emergeSacMV(k, sl)))
		cost = s.adjustCost(k, p, c, o, cost)
		if s.castAffordsR(k, p, c, s.restrOriginOfObj(o), &cost, av) {
			s.capFull(StallStackKwGrant)
			return true
		}
	}
	return false
}

// tapGrantPairOn: t holds both halves (prep.tapGrantPair).
func tapGrantPairOn(t *kop.Table) bool {
	return tapGrantTable(t) && cardsWith(t, tapGrantRouteCard)
}

// tapGrantTable: some card of t carries a convoke or improvise grant.
func tapGrantTable(t *kop.Table) bool {
	return cardsWith(t, func(c *kop.CardDef) bool { return tapGrantCard(t, c) })
}

// tapGrantAbs: abs hold a convoke or improvise StatStackKw grant.
func tapGrantAbs(abs []kop.Ability) bool {
	for j := range abs {
		a := &abs[j]
		if a.Kind == kop.AbStatic && a.Static.Kind == kop.StatStackKw &&
			(a.Static.A == kop.StackKwImprovise || a.Static.A == kop.StackKwConvoke) {
			return true
		}
	}
	return false
}

// tapGrantCard: c's own statics hold a grant, or one of its programs makes an
// emblem that does (Archway of Innovation).
func tapGrantCard(t *kop.Table, c *kop.CardDef) bool {
	if tapGrantAbs(c.Abilities) {
		return true
	}
	for j := range c.Abilities {
		for _, in := range c.Abilities[j].Prog {
			if in.Op == kop.OpCreateEmblem && int(in.C) < len(t.Emblems) && tapGrantAbs(t.Emblems[in.C].Abilities) {
				return true
			}
		}
	}
	return false
}

// tapGrantRouteCard: c has a cast route grantRouteStalls stalls under a grant,
// emerge aside (emergeGrantStop).
func tapGrantRouteCard(c *kop.CardDef) bool {
	return c.HasPlot || c.HasSneak || c.HasWarp || c.Mayhem || c.HasWebSling || c.HasMayFlash ||
		c.HasOffering || c.Harmonize
}
