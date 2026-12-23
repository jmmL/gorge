package dirac

import "github.com/adams-shaun/gorge/dirac/kop"

// StallCopyExceptRebase: a permanent enters as a copy with exceptions
// (OpBecomeCopy with exception overrides: Cursed Mirror's "except it has
// haste") of a card whose own as-enters replacement is a copy-layer self-Clone
// choice (an OpOverride marked OvSelfClone: Corrupted Shapeshifter). gorge
// applies the inherited choice after re-basing the entering copy onto the named
// card's printed face (engine/rules/replacement_updated.go
// rebaseInheritedEntryCopy), which drops the copier's exceptions; the kernel
// keeps them. The game stops when such a copy is made (becomeCopyEnter), so two
// decks that hold the cards play on until one copies the other.
const StallCopyExceptRebase = 23

func init() { stallNames[StallCopyExceptRebase] = "copyexceptrebase" }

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
