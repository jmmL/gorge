import { describe, expect, it } from 'vitest';
import { render } from 'svelte/server';
import type { CardView, PlayerView, View } from '../protocol';
import LastBotAction from './LastBotAction.svelte';

const card = (id: number, name: string): CardView => ({
  id, name, types: 'Instant', printing: { name }, token: '', tapped: false,
  power: 0, toughness: 0, damage: 0, attacking: false, controller: 1, owner: 1, summon_sick: false,
});

const player = (seat: number, battlefield: CardView[] = [], graveyard: CardView[] = []): PlayerView => ({
  seat, name: seat === 0 ? 'You' : 'Bot', life: 20, lost: false,
  spells_cast_this_turn: 0, life_gained_this_turn: 0, life_lost_this_turn: 0, tokens_created_this_turn: 0,
  library_size: 40, hand_size: 0, graveyard_size: graveyard.length, completed_dungeons: 0,
  hand: [], battlefield, graveyard, exile: [], pool: {}, command: [], commanders: [], commander_casts: [],
});

const makeView = (oppBattlefield: CardView[] = [], oppGraveyard: CardView[] = []): View => ({
  viewer: 0, visibility: 'seat', turn: 2, round: 2, step: 'main1', phase: 'main1',
  active: 1, priority: 0, over: false, draw: false, winner: null,
  players: [player(0), player(1, oppBattlefield, oppGraveyard)],
  stack: [], pending: [], decision: null,
} as View);

describe('LastBotAction', () => {
  it.each(['cast', 'play_land', 'activate', 'stack_resolve'] as const)(
    'shows latest opponent %s action with data-last-bot-action and dismiss button',
    (kind) => {
      const events = [{ event: { kind, player: 1, text: `Bot performed ${kind}` } }];
      const { html } = render(LastBotAction, { props: { view: makeView(), events, viewerSeat: 0 } });
      expect(html).toContain('data-last-bot-action');
      expect(html).toContain(`Bot performed ${kind}`);
      expect(html).toContain('aria-label="Dismiss"');
    },
  );

  it('ignores viewer own events and shows the previous opponent action', () => {
    const events = [
      { event: { kind: 'cast', player: 1, text: 'Bot casts Murder' } },
      { event: { kind: 'cast', player: 0, text: 'You cast Opt' } },
    ];
    const { html } = render(LastBotAction, { props: { view: makeView(), events, viewerSeat: 0 } });
    expect(html).toContain('Bot casts Murder');
    expect(html).not.toContain('You cast Opt');
  });

  it('returns nothing when only viewer events exist', () => {
    const events = [{ event: { kind: 'play_land', player: 0, text: 'You play Island' } }];
    const { html } = render(LastBotAction, { props: { view: makeView(), events, viewerSeat: 0 } });
    expect(html).not.toContain('data-last-bot-action');
  });

  it('stops scanning at a turn boundary', () => {
    const events = [
      { event: { kind: 'cast', player: 1, text: 'Old turn cast' } },
      { event: { kind: 'turn', player: 0, text: 'Turn 3' } },
    ];
    const { html } = render(LastBotAction, { props: { view: makeView(), events, viewerSeat: 0 } });
    expect(html).not.toContain('data-last-bot-action');
    expect(html).not.toContain('Old turn cast');
  });

  it('falls back to card name when ev.text is empty and card is found in view', () => {
    const bolt = card(42, 'Lightning Bolt');
    const events = [{ event: { kind: 'cast', player: 1, obj: 42, text: '' } }];
    const { html } = render(LastBotAction, {
      props: { view: makeView([], [bolt]), events, viewerSeat: 0 },
    });
    expect(html).toContain('data-last-bot-action');
    expect(html).toContain('Lightning Bolt');
  });

  it('falls back to event kind when ev.text is empty and card is not in view', () => {
    const events = [{ event: { kind: 'activate', player: 1, obj: 999, text: '' } }];
    const { html } = render(LastBotAction, { props: { view: makeView(), events, viewerSeat: 0 } });
    expect(html).toContain('data-last-bot-action');
    expect(html).toContain('>activate</span>');
  });
});
