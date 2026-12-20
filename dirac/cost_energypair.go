package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// StallEnergyKickMana as a pair refusal (kop.PairGuard): an energy-paid
// repeated or kicker payment (Reiterating Bolt's Replicate PayEnergy<3>)
// beside a mana ability that pays energy (Solar Transformer's any colour for
// {E}). The kernel's kicked offer prices the energy part and the energy mana
// source each against the whole energy count; gorge's offer does not take a
// kicked cast that both need (exp 179 ev5 pairs 1417, 1160, 1312: the kernel
// offered the replicated Bolt, gorge did not). Refused at the start until the
// offer prices them jointly.
const StallEnergyKickMana = 24

func init() { stallNames[StallEnergyKickMana] = "energykickmana" }

// energyKickPairOn: t holds both halves (prep.energyKickPair).
func energyKickPairOn(t *kop.Table) bool {
	return cardsWith(t, energyKickCard) && cardsWith(t, energyManaCard)
}

// energyKickCard: c's kicker or repeated payment pays energy.
func energyKickCard(c *kop.CardDef) bool {
	return c.KickerCost.Flags&kop.CostPayEnergy != 0 || c.Repeated.Flags&kop.CostPayEnergy != 0
}

// energyManaCard: c has a mana ability that pays energy.
func energyManaCard(c *kop.CardDef) bool {
	for j := range c.Abilities {
		if a := &c.Abilities[j]; a.Kind == kop.AbMana && a.Cost.Flags&kop.CostPayEnergy != 0 {
			return true
		}
	}
	return false
}
