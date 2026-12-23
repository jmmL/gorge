import { describe, expect, it } from 'vitest';
import { cardColours, cardFrame, normaliseManaCost } from './cardframe';

describe('cardframe', () => {
  it('parses both Forge space-separated and Scryfall braced mana costs', () => {
    expect(normaliseManaCost('{1}{U}{B}')).toBe('1 U B');
    expect(cardColours('1 U B', 'Creature', 'Dreadwing Scavenger')).toEqual(['U', 'B']);
    expect(cardColours('{2}{W}{U}{B}', 'Legendary Creature', 'Arna Kennerüd, Skycaptain')).toEqual(['W', 'U', 'B']);
    expect(cardColours('2 C', 'Creature', 'Glaring Fleshraker')).toEqual([]);
  });

  it('infers basic land colours and hybrid colours', () => {
    expect(cardColours('', 'Basic Land — Island', 'Island')).toEqual(['U']);
    expect(cardColours('W/U', 'Creature', 'Hybrid Test')).toEqual(['W', 'U']);
  });

  it('gives Devoid cards a coloured top fading into colourless Eldrazi slate', () => {
    const f = cardFrame('2 R G', 'Creature — Eldrazi Drone', 'Writhing Chrysalis', true);
    expect(f.colours).toEqual(['R', 'G']);
    expect(f.isMulti).toBe(false);
    expect(f.vectorStyle).toContain('#747984');
    expect(f.tileBorder).toContain('#747984');
  });
});
