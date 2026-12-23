package dirac

// A Play whose PlayCost$ is PayEnergy<ConvertedManaCost> (Amped Raptor: "you
// may cast that card by paying an amount of {E} equal to its mana value
// rather than paying its mana cost"). gorge's beginPlay prices the token for
// the chosen card (pricePlayCost: the face's mana value, an {X} as 0),
// declines a YES its energy cannot cover (pay.NonManaCastable, a Note, the
// card left in exile), and otherwise begins the ordinary cast with that cost
// in place of the mana cost: additional costs and cost modifiers ride as on
// any cast (CR 118.9, 601.2f), and the energy goes at the payment (CR 601.2h).
// The kernel begins the pick as a free cast (mana cost replaced by nothing,
// the same rides) whose payment also takes the energy (the builder's
// payEnergy, paid in cast.go's finish beside a may-play's energy alternative).

// beginEnergyCast begins o's energy cast for ctrl, or reports false when
// ctrl's energy cannot cover its mana value.
func (s *State) beginEnergyCast(k *prep, o Obj, ctrl uint8) bool {
	mv := payLifeOwed(k, s.objs[o].card) // the printed mana value (cast_mayplaypaylife.go)
	if mv > int(s.g.energy[ctrl]) {
		return false
	}
	holder := s.prio
	s.prio = ctrl // the caster (beginCast reads it)
	s.beginCast(k, o, castFree, 0)
	s.prio = holder
	if mv > 0 {
		s.bld().payEnergy = uint8(mv)
	}
	return true
}
