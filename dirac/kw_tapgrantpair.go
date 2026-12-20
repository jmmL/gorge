package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// StallStackKwGrant as a pair refusal (kop.PairGuard): a granted convoke or
// improvise (a StatStackKw static, printed or in an emblem: Archway of
// Innovation's "the next spell you cast this turn has improvise") beside a
// card cast by a route whose convoke/improvise announcement the kernel has not
// verified against gorge's (grantRouteStalls: emerge, offering, plot, warp,
// sneak, web-slinging, may-flash, mayhem, harmonize). A game that reached such
// a cast stalled mid-game (kw_convoke.go convokeOptions): Twisted Riddlekeeper
// emerged with an Archway grant live stalled six of exp 179's ev4 games. The
// matchup is refused at its start instead.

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

// tapGrantRouteCard: c has a cast route grantRouteStalls stalls under a grant.
func tapGrantRouteCard(c *kop.CardDef) bool {
	return c.HasPlot || c.HasSneak || c.HasWarp || c.Mayhem || c.HasWebSling || c.HasMayFlash ||
		c.HasOffering || c.HasEmerge || c.Harmonize
}
