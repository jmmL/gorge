package kgen

import "strings"

// playEnergyCost reads a Play's PlayCost$ PayEnergy<ConvertedManaCost>
// (Amped Raptor: "you may cast that card by paying an amount of {E} equal to
// its mana value rather than paying its mana cost"). gorge's beginPlay prices
// the token per chosen card (pricePlayCost: the card face's mana value) and
// replaces the mana cost with it, additional costs and cost modifiers riding
// as on any cast (CR 118.9, 601.2f); a YES its energy cannot cover is declined
// with a Note, the card left where it is. The kernel casts the pick as a free
// cast whose payment also takes that much energy (OpCastFree B bit 0,
// dirac/cast_freeenergy.go). Any other PlayCost$ is left for play's refusal.
func playEnergyCost(ps *params) (bool, error) {
	v, ok := ps.get("PlayCost")
	if !ok || !strings.EqualFold(strings.TrimSpace(v), "PayEnergy<ConvertedManaCost>") {
		return false, nil
	}
	if ps.is("WithoutManaCost", "True") {
		return false, refuse("Play PlayCost$ beside WithoutManaCost$ True")
	}
	ps.consume("PlayCost")
	return true, nil
}
