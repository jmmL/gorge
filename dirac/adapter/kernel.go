package adapter

import (
	"github.com/adams-shaun/gorge/dirac"
	"github.com/adams-shaun/gorge/dirac/cardset"
	"github.com/adams-shaun/gorge/dirac/kop"
	"github.com/adams-shaun/gorge/engine/cards"
)

// Kernel access for a seat that plays the kernel's own steps (an a-line bot, organic/arena.go): it walks an answer
// pick by pick with Picks, reads each step's position with PickPosition, and submits the folded answer as any seat
// does, so the log, undo and replay see an ordinary intent.

// ExtraDecks are decks whose cards every two-seat game's table also holds, read by New: a closed list of decks a
// seat's search deals the opponent's hidden cards from needs those cards in the game's table. The game itself plays
// only its own two decks. A table the extra cards' matchup guards refuse is built without them.
var ExtraDecks [][]cardset.Entry

// matchupExtra builds s's table for two decks and the extra decks' cards.
func matchupExtra(s cardset.Set, decks [][]*cards.Card, extra [][]cardset.Entry) (*kop.Table, error) {
	es := [][]cardset.Entry{entries(s, decks[0]), entries(s, decks[1])}
	es = append(es, extra...)
	tbl, _, err := s.MatchupN(es)
	return tbl, err
}

// PickPosition is the scratch position and kernel step the last Picks call stopped at (the pending step when it was
// handed no picks). It is the whole position, hidden cards included: a seat reads only its own player's view of it.
// Valid until the next call on g.
func (g *Game) PickPosition() (*dirac.State, *dirac.Decision) { return g.ws, &g.wd }
