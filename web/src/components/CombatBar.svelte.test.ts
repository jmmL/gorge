import { describe, expect, it, vi } from 'vitest';
import { render } from 'svelte/server';
import type { CardView, Decision, PlayerView, View } from '../protocol';
import { SeatPanelState } from '../lib/seatpanel.svelte';
import CombatBar from './CombatBar.svelte';

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  postIntent: vi.fn(),
  fetchPending: vi.fn(),
}));

const ctx = { seat: 0, token: 'tok' };

const creature = (id: number, name: string, power: number, toughness: number, over: Partial<CardView> = {}): CardView => ({
  id, name, types: 'Creature', printing: { name }, token: '', tapped: false,
  power, toughness, damage: 0, attacking: false, controller: 0, owner: 0, summon_sick: false,
  ...over,
});

const player = (seat: number, battlefield: CardView[], life = 20): PlayerView => ({
  seat, name: seat === 0 ? 'You' : 'Bot', life, lost: false,
  spells_cast_this_turn: 0, life_gained_this_turn: 0, life_lost_this_turn: 0, tokens_created_this_turn: 0,
  library_size: 40, hand_size: 0, graveyard_size: 0, completed_dungeons: 0,
  hand: [], battlefield, graveyard: [], exile: [], pool: {}, command: [], commanders: [], commander_casts: [],
});

const makeView = (d: Decision, myBoard: CardView[] = [], oppBoard: CardView[] = []): View => ({
  viewer: 0, visibility: 'seat', turn: 4, round: 4, step: 'declare_attackers', phase: 'combat',
  active: 0, priority: 0, over: false, draw: false, winner: null,
  players: [player(0, myBoard, 17), player(1, oppBoard, 20)],
  stack: [], pending: [], decision: d,
} as View);

const attackersDecision: Decision = {
  seq: 10, player: 0, kind: 'attackers', prompt: 'Declare attackers', min: 0, max: 2,
  options: [
    { index: 0, player: 1, kind: 'attacker', obj: 11, label: 'Grizzly Bears' },
    { index: 1, player: 1, kind: 'attacker', obj: 12, label: 'Hill Giant' },
  ],
};

const blockersDecision: Decision = {
  seq: 20, player: 0, kind: 'blockers', prompt: 'Declare blockers', min: 0, max: 1,
  options: [
    { index: 0, player: 0, kind: 'block', obj: 21, attacker: 31, label: 'Elvish Mystic blocks Thragtusk' },
  ],
};

describe('CombatBar', () => {
  it('attackers mode: shows title, empty state, All, No attack, and submit button', () => {
    const logic = new SeatPanelState('t1', 1, ctx, null, null);
    logic.adoptView(attackersDecision);
    const view = makeView(attackersDecision, [
      creature(11, 'Grizzly Bears', 2, 2),
      creature(12, 'Hill Giant', 3, 3),
    ]);
    const { html } = render(CombatBar, { props: { decision: attackersDecision, view, logic } });
    expect(html).toContain('data-combat-bar');
    expect(html).toContain('Declare attackers');
    expect(html).toContain('No attackers chosen');
    expect(html).toContain('data-attack-all');
    expect(html).toContain('>All</button>');
    expect(html).toContain('data-no-attack');
    expect(html).toContain('>No attack</button>');
    expect(html).toContain('data-submit');
  });

  it('attackers mode: shows "N attacking" when attackers are picked', () => {
    const logic = new SeatPanelState('t1', 1, ctx, null, null);
    logic.adoptView(attackersDecision);
    logic.picked = [0, 1];
    const view = makeView(attackersDecision, [
      creature(11, 'Grizzly Bears', 2, 2),
      creature(12, 'Hill Giant', 3, 3),
    ]);
    const { html } = render(CombatBar, { props: { decision: attackersDecision, view, logic } });
    expect(html).toContain('2 attacking');
  });

  it('blockers mode: shows title, blocked count, unblocked damage text, No blocks, and submit button', () => {
    const logic = new SeatPanelState('t1', 1, ctx, null, null);
    logic.adoptView(blockersDecision);
    const view = makeView(
      blockersDecision,
      [creature(21, 'Elvish Mystic', 1, 1)],
      [creature(31, 'Thragtusk', 5, 3, { controller: 1, owner: 1, attacking: true, attacking_player: 0 })],
    );
    const { html } = render(CombatBar, { props: { decision: blockersDecision, view, logic } });
    expect(html).toContain('Declare blockers');
    expect(html).toContain('0 of 1 blocked');
    expect(html).toContain("you'd take 5 (17 → 12)");
    expect(html).toContain('data-no-blocks');
    expect(html).toContain('>No blocks</button>');
    expect(html).toContain('data-submit');
    expect(html).not.toContain('data-attack-all');
  });

  it('blockers mode: shows "you take no damage" when all attackers are blocked', () => {
    const logic = new SeatPanelState('t1', 1, ctx, null, null);
    logic.adoptView(blockersDecision);
    logic.picked = [0];
    const view = makeView(
      blockersDecision,
      [creature(21, 'Elvish Mystic', 1, 1)],
      [creature(31, 'Thragtusk', 5, 3, { controller: 1, owner: 1, attacking: true, attacking_player: 0 })],
    );
    const { html } = render(CombatBar, { props: { decision: blockersDecision, view, logic } });
    expect(html).toContain('1 of 1 blocked');
    expect(html).toContain('you take no damage');
  });

  it('displays error alert when logic.error is set and disables buttons when logic.busy is true', () => {
    const logic = new SeatPanelState('t1', 1, ctx, null, null);
    logic.adoptView(attackersDecision);
    logic.error = 'Server rejected declaration';
    logic.busy = true;
    const view = makeView(attackersDecision, [creature(11, 'Grizzly Bears', 2, 2)]);
    const { html } = render(CombatBar, { props: { decision: attackersDecision, view, logic } });
    expect(html).toContain('role="alert"');
    expect(html).toContain('Server rejected declaration');
    const disabledCount = (html.match(/\sdisabled(?:=""|\b)/g) ?? []).length;
    expect(disabledCount).toBe(3); // All, No attack, submit
  });
});
