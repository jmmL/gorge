package kop

// MayGuardMoveExw: the OpMayAsk guard of an Optional$ ChangeZone over
// Defined$ ExiledWith (The Creation of Avacyn's "you may put the exiled card
// onto the battlefield"): gorge's changeZoneOptionalConfirm asks once per
// object the move would move, so the guard asks when the next op's
// exiled-with set holds a card in exile; kgen lowers it only where the set
// holds at most one card (a single ChangeNum$ 1 exile feeds it).
const MayGuardMoveExw = 14
