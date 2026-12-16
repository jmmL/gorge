import type { CardView, Decision, Option, View } from '../../protocol';
import { findCardAnywhere } from '../board';

/**
 * combat.ts is the attackers/blockers prompts' pure half
 * ("attackers and blockers are assigned by clicking the board, and the dock
 * summarises the assignments"). It reads the offered options and the view;
 * it decides no legality — the server validates every declaration — and the
 * quick answers it builds (attack with all, no blocks) are ordinary picks
 * the player still commits.
 */

function nameOf(view: View, obj: number | undefined): string {
  if (obj === undefined) return 'a creature';
  return findCardAnywhere(view, obj)?.name ?? `Object ${obj}`;
}

function seatName(view: View, seat: number): string {
  if (seat === view.viewer) return 'you';
  return view.players.find((p) => p.seat === seat)?.name ?? `Seat ${seat}`;
}

/** pickedOptions resolves picked wire indexes to their options, in pick order. */
function pickedOptions(d: Decision, picked: readonly number[]): Option[] {
  return picked.flatMap((i) => d.options.filter((o) => o.index === i));
}

/** attackTarget names what an attacker option attacks: the battle/planeswalker by name, else the defending player. */
function attackTarget(view: View, o: Option): string {
  if (o.battle !== undefined && o.battle !== 0) return nameOf(view, o.battle);
  return seatName(view, o.player);
}

/** attackLines summarises a declaration in progress: "Grizzly Bears → Bob", one line per picked attacker. */
export function attackLines(d: Decision, view: View, picked: readonly number[]): string[] {
  return pickedOptions(d, picked).map((o) => `${nameOf(view, o.obj)} → ${attackTarget(view, o)}`);
}

/** attackOptionText is one attacker row's words, from the option's own objects rather than the engine label. */
export function attackOptionText(d: Decision, view: View, o: Option): string {
  if (o.kind !== 'attacker') return o.label;
  return `${nameOf(view, o.obj)} → ${attackTarget(view, o)}${o.required ? ' (must attack)' : ''}${o.alone_restricted ? " (can't attack alone)" : ''}`;
}

/**
 * attackAllPicks is "attack with all": one option per creature that can
 * attack — its first offered defender, or its required pairing when one is
 * marked — capped at the decision's max. Required creatures are placed first
 * so the cap never drops one. It only SELECTS; the player confirms.
 */
export function attackAllPicks(d: Decision): number[] {
  if (d.kind !== 'attackers') return [];
  const chosen = new Map<number, Option>();
  for (const o of d.options) {
    if (o.kind !== 'attacker' || o.obj === undefined) continue;
    const had = chosen.get(o.obj);
    if (had === undefined || (o.required && !had.required)) chosen.set(o.obj, o);
  }
  const all = [...chosen.values()];
  const ordered = [...all.filter((o) => o.required), ...all.filter((o) => !o.required)];
  return ordered.slice(0, d.max).map((o) => o.index);
}

/** noBlocksAllowed reports whether the empty declaration is a legal answer the client may send: min 0 and no forced block. */
export function noBlocksAllowed(d: Decision): boolean {
  return d.kind === 'blockers' && d.min === 0 && !d.options.some((o) => o.required);
}

/** noAttackAllowed is noBlocksAllowed's attackers twin: min 0 and no creature that must attack. */
export function noAttackAllowed(d: Decision): boolean {
  return d.kind === 'attackers' && d.min === 0 && !d.options.some((o) => o.required);
}

export interface BlockLine {
  attacker: number;
  /** "Thragtusk 5/3 attacking you". */
  head: string;
  /** "Blocked by Dark Confidant" or "Unblocked". */
  detail: string;
  blocked: boolean;
}

/** attackersAt lists the creatures attacking the viewer (or a permanent of theirs), plus any attacker a block option names. */
function attackersFacing(d: Decision, view: View): CardView[] {
  const out = new Map<number, CardView>();
  for (const p of view.players) {
    for (const c of p.battlefield) {
      if (c.attacking && c.attacking_player === view.viewer) out.set(c.id, c);
    }
  }
  for (const o of d.options) {
    if (o.attacker === undefined || out.has(o.attacker)) continue;
    const c = findCardAnywhere(view, o.attacker);
    if (c) out.set(c.id, c);
  }
  return [...out.values()].sort((a, b) => a.id - b.id);
}

/** blockLines summarises a block declaration in progress, one line per attacker facing the viewer. */
export function blockLines(d: Decision, view: View, picked: readonly number[]): BlockLine[] {
  const chosen = pickedOptions(d, picked);
  return attackersFacing(d, view).map((a) => {
    const by = chosen.filter((o) => o.attacker === a.id).map((o) => nameOf(view, o.obj));
    const target = a.attacking_player === view.viewer ? 'you' : a.attacking_player != null ? seatName(view, a.attacking_player) : 'you';
    return {
      attacker: a.id,
      head: `${a.name} ${a.power}/${a.toughness} attacking ${target}`,
      detail: by.length > 0 ? `Blocked by ${by.join(' and ')}` : 'Unblocked',
      blocked: by.length > 0,
    };
  });
}

/** blockOptionText is one block row's words: "Dark Confidant blocks Thragtusk". */
export function blockOptionText(d: Decision, view: View, o: Option): string {
  if (o.kind !== 'block' || o.attacker === undefined) return o.label;
  return `${nameOf(view, o.obj)} blocks ${nameOf(view, o.attacker)}${o.required ? ' (must block)' : ''}${o.alone_restricted ? " (can't block alone)" : ''}`;
}

/**
 * unblockedDamage is the footer's "you'd take N (17 → 12)": the printed
 * power of every attacker aimed at the viewer that no picked block covers.
 * It is an estimate from power alone (no trample, first strike or
 * prevention), which the footer says by rounding nothing and claiming no
 * more than "you'd take". Null when nothing unblocked is aimed at the viewer.
 */
export function unblockedDamage(d: Decision, view: View, picked: readonly number[]): { damage: number; life: number } | null {
  const chosen = pickedOptions(d, picked);
  const me = view.players.find((p) => p.seat === view.viewer);
  if (!me) return null;
  let damage = 0;
  for (const a of attackersFacing(d, view)) {
    if (a.attacking_player !== view.viewer) continue;
    if (chosen.some((o) => o.attacker === a.id)) continue;
    damage += Math.max(0, a.power);
  }
  return damage > 0 ? { damage, life: me.life } : null;
}

/** damageText renders unblockedDamage in words. */
export function damageText(x: { damage: number; life: number } | null): string | null {
  return x === null ? null : `you'd take ${x.damage} (${x.life} → ${x.life - x.damage})`;
}

/**
 * BOARD BLOCKING: click an attacker, then the creature that blocks it (or the
 * other way round). blockClick is the pure decision for one board click
 * during a blockers decision; the table owns the armed state and posts the
 * picks through the seat's ordinary click path, so the server still
 * validates every declaration.
 */
export type BlockClick =
  | { kind: 'arm-attacker'; id: number }
  | { kind: 'arm-blocker'; id: number }
  | { kind: 'toggle'; index: number; keep: 'attacker' | 'none' }
  | { kind: 'disarm' }
  | null;

export function blockClick(
  d: Decision,
  picked: readonly number[],
  armed: { attacker: number | null; blocker: number | null },
  clicked: number,
): BlockClick {
  if (d.kind !== 'blockers') return null;
  const blocks = d.options.filter((o) => o.kind === 'block' && o.obj !== undefined && o.attacker !== undefined);
  const attackers = new Set(blocks.map((o) => o.attacker!));
  const mine = blocks.filter((o) => o.obj === clicked);
  if (attackers.has(clicked) && mine.length === 0) {
    if (armed.blocker !== null) {
      const o = blocks.find((b) => b.obj === armed.blocker && b.attacker === clicked);
      if (o) return { kind: 'toggle', index: o.index, keep: 'none' };
    }
    return armed.attacker === clicked ? { kind: 'disarm' } : { kind: 'arm-attacker', id: clicked };
  }
  if (mine.length === 0) return null;
  if (armed.attacker !== null) {
    const o = mine.find((b) => b.attacker === armed.attacker);
    if (o) return { kind: 'toggle', index: o.index, keep: 'none' };
  }
  const already = mine.find((o) => picked.includes(o.index));
  if (already) return { kind: 'toggle', index: already.index, keep: 'none' };
  if (mine.length === 1) return { kind: 'toggle', index: mine[0].index, keep: 'none' };
  return armed.blocker === clicked ? { kind: 'disarm' } : { kind: 'arm-blocker', id: clicked };
}

/** attackClick is a board click during an attackers decision: a creature with one way to attack toggles it; a creature already picked is taken back. Null leaves the click to the tile's own picker (several defenders). */
export function attackClick(d: Decision, picked: readonly number[], clicked: number): number | null {
  if (d.kind !== 'attackers') return null;
  const mine = d.options.filter((o) => o.kind === 'attacker' && o.obj === clicked);
  const already = mine.find((o) => picked.includes(o.index));
  if (already) return already.index;
  return mine.length === 1 ? mine[0].index : null;
}

/** One board tile's combat badge: the attacker's letter, worn by the attacker and by every creature picked to block it. */
export interface CombatTag {
  letter: string;
  role: 'attacker' | 'blocker';
  armed: boolean;
}

const LETTERS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';

/** combatTags letters each attacker facing the viewer (by id) and tags the picked blockers with their attacker's letter. */
export function combatTags(
  d: Decision,
  view: View,
  picked: readonly number[],
  armed: { attacker: number | null; blocker: number | null },
): Map<number, CombatTag> {
  const out = new Map<number, CombatTag>();
  if (d.kind !== 'blockers') return out;
  const letterOf = new Map<number, string>();
  attackersFacing(d, view).forEach((a, i) => {
    const letter = LETTERS[i % LETTERS.length];
    letterOf.set(a.id, letter);
    out.set(a.id, { letter, role: 'attacker', armed: armed.attacker === a.id });
  });
  for (const o of pickedOptions(d, picked)) {
    if (o.kind !== 'block' || o.obj === undefined || o.attacker === undefined) continue;
    const letter = letterOf.get(o.attacker) ?? '?';
    const had = out.get(o.obj);
    out.set(o.obj, { letter: had && had.role === 'blocker' ? `${had.letter}${letter}` : letter, role: 'blocker', armed: armed.blocker === o.obj });
  }
  if (armed.blocker !== null && !out.has(armed.blocker)) out.set(armed.blocker, { letter: '?', role: 'blocker', armed: true });
  return out;
}

/** attackerLetter is the letter combatTags gives an attacker, for the dock summary. */
export function attackerLetters(d: Decision, view: View): Map<number, string> {
  const out = new Map<number, string>();
  attackersFacing(d, view).forEach((a, i) => out.set(a.id, LETTERS[i % LETTERS.length]));
  return out;
}

/** pickedCombatArrows are the not-yet-confirmed declarations as board arrows: attacker → defender, blocker → attacker. */
export function pickedCombatPairs(d: Decision, picked: readonly number[]): { attacks: { obj: number; seat: number; battle?: number }[]; blocks: { from: number; to: number }[] } {
  const attacks: { obj: number; seat: number; battle?: number }[] = [];
  const blocks: { from: number; to: number }[] = [];
  for (const o of pickedOptions(d, picked)) {
    if (o.kind === 'attacker' && o.obj !== undefined) attacks.push({ obj: o.obj, seat: o.player, ...(o.battle ? { battle: o.battle } : {}) });
    if (o.kind === 'block' && o.obj !== undefined && o.attacker !== undefined) blocks.push({ from: o.obj, to: o.attacker });
  }
  return { attacks, blocks };
}
