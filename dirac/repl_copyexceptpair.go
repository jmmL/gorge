package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// StallCopyExceptRebase as a pair refusal (kop.PairGuard): a copy with
// exceptions made as a permanent enters (OpBecomeCopy with exception
// overrides: Cursed Mirror's "except it has haste") beside a card whose own
// as-enters replacement is a copy-layer self-Clone choice (an OpOverride
// marked OvSelfClone: Corrupted Shapeshifter). When the copier copies that
// card, gorge applies the inherited choice after re-basing the entering copy
// onto the named card's printed face (engine/rules/replacement_updated.go
// rebaseInheritedEntryCopy), which drops the copier's exceptions; the kernel
// keeps them. Exp 179's ev5 lost three games to it (the Mirror's haste). The
// matchup is refused at its start until the two agree.
const StallCopyExceptRebase = 23

func init() { stallNames[StallCopyExceptRebase] = "copyexceptrebase" }

// copyExceptPairOn: t holds both halves (prep.copyExceptPair).
func copyExceptPairOn(t *kop.Table) bool {
	return cardsWith(t, copyExceptCard) && cardsWith(t, selfCloneEntryCard)
}

// copyExceptCard: c enters as a copy with exceptions.
func copyExceptCard(c *kop.CardDef) bool {
	return progAnyOn(c, func(in *kop.Instr) bool { return in.Op == kop.OpBecomeCopy && in.C>>1 != 0 })
}

// selfCloneEntryCard: c has an as-enters self-Clone choice.
func selfCloneEntryCard(c *kop.CardDef) bool {
	return progAnyOn(c, func(in *kop.Instr) bool {
		return in.Op == kop.OpOverride && in.B.K == kop.VConst && in.B.N == kop.OvSelfClone
	})
}

// progAnyOn: some instruction of some ability program of c satisfies pred.
func progAnyOn(c *kop.CardDef, pred func(*kop.Instr) bool) bool {
	for j := range c.Abilities {
		for i := range c.Abilities[j].Prog {
			if pred(&c.Abilities[j].Prog[i]) {
				return true
			}
		}
	}
	return false
}
