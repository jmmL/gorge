<script lang="ts">
  import type { CardView } from '../protocol';
  import { images } from '../lib/images';
  import { oracle, type OracleCard } from '../lib/oracle';
  import ManaSymbols from './ManaSymbols.svelte';
  import OracleText from './OracleText.svelte';
  import KeywordIcons from './KeywordIcons.svelte';
  import { cardFrame, normaliseManaCost } from '../lib/cardframe';

  /**
   * Renders a card's Scryfall image when the lookup resolves, else the card
   * typeset as a blank: name and cost on the title line, the type line under
   * it, power/toughness in the corner a printed card puts it. This component
   * has no rules knowledge: it only displays fields already on `card` and asks
   * `images` to resolve `card.printing.name`.
   *
   * The blank is the NORMAL state, not a failure state. cmd/gorged ships no
   * catalog and a machine with no route to Scryfall resolves nothing, so the
   * blank is what most players will actually look at most of the time. It is
   * therefore drawn as a card — warm felt ground, a title rule, the corner
   * where the numbers live — and not as an error placeholder. The one thing
   * that does say something went wrong is the backed-off marker, and it is
   * the quietest mark on the face: twenty copies of the word "offline" across
   * a board is noise, and the fact is the same fact twenty times.
   *
   * `fallback="none"` suppresses the blank entirely, for a caller that is
   * already typesetting the card itself and would only duplicate it (the
   * hover inspector). `pt={false}` suppresses just the blank's corner
   * numbers, for a caller that overlays the CURRENT ones in the same corner
   * (the board tile) — printing both put two different 5/5s on one card.
   *
   * Width comes from --card-w / --card-w-large so a caller can scale a row of
   * tiles without this component needing to know about board layout.
   */
  let { card, size = 'tile', fallback = 'text', pt = true, artOnly = false, forceLegacy = false, onresolved, onartcrop }: {
    card: CardView;
    size?: 'tile' | 'large';
    fallback?: 'text' | 'none';
    pt?: boolean;
    /** Prefer Scryfall's native art_crop when available (used by battlefield tiles). */
    artOnly?: boolean;
    /** Render the legacy full-card scan image (used for side-by-side comparison). */
    forceLegacy?: boolean;
    /** Lets a detail surface choose its layout only after real art resolves. */
    onresolved?: (resolved: boolean) => void;
    /** Reports whether the displayed image is a native art_crop (no CSS zoom needed). */
    onartcrop?: (native: boolean) => void;
  } = $props();

  let url = $state<string | null>(null);
  let artCrop = $state<string | null>(null);
  let orc = $state<OracleCard | null>(null);
  let offline = $state(false);

  $effect(() => {
    const name = card.printing.name;
    let cancelled = false;
    url = null;
    artCrop = null;
    orc = null;
    onresolved?.(false);
    onartcrop?.(false);
    // Fetch crisp printed rules text (sans flavor text) for non-battlefield
    // vector cards so Hand, Stack, Mulligan, and CardDetail stay sharp at any DPI.
    if (!artOnly) {
      Promise.resolve(oracle.text(card.name)).then((res) => { if (!cancelled) orc = res; });
    }
    const tokenFacts = card.is_token
      ? { isToken: true, types: card.types, pt: `${card.power}/${card.toughness}`, printedPt: card.printed_pt }
      : undefined;
    images
      .url(
        name,
        // A token's display name is not a card name (its art resolves by
        // search over the stripped base name, lib/images.ts): send the wire
        // facts the server's deterministic pick reads.
        tokenFacts,
      )
      .then((u) => {
      if (!cancelled) {
        url = u;
        const native = images.artUrl(name, tokenFacts);
        artCrop = native;
        onartcrop?.(native !== null);
        onresolved?.(u !== null || native !== null);
      }
    });
    offline = images.offline();
    const poll = setInterval(() => (offline = images.offline()), 1000);
    return () => {
      cancelled = true;
      clearInterval(poll);
    };
  });

  const isCreature = $derived(card.types.includes('Creature'));
  const isPlaneswalker = $derived(card.types.includes('Planeswalker'));
  const loyaltyVal = $derived(
    card.counters?.['LOYALTY'] !== undefined ? String(card.counters['LOYALTY']) : null,
  );
  const costText = $derived(card.mana_cost || orc?.mana_cost || '');
  // ManaSymbols parses space-separated Forge notation ("1 U B"); Scryfall
  // oracle JSON uses braces ("{1}{U}{B}"). Normalise so pips always render.
  const pipCost = $derived(normaliseManaCost(costText));
  const typeText = $derived(orc?.type_line || card.types);
  const rulesText = $derived(orc?.oracle_text ?? '');
  // Strip parenthetical reminder text on vector card faces (full reminder text
  // stays available on hover in CardDetail), freeing room for larger text.
  const rulesLines = $derived(
    rulesText
      .split('\n')
      .map((l) => l.replace(/\s*\([^)]*\)/g, '').replace(/\s{2,}/g, ' ').trim())
      .filter((l) => l.length > 0),
  );
  const displayLen = $derived(rulesLines.join('\n').length);
  const rulesSizeClass = $derived(
    rulesLines.length <= 1 && displayLen <= 45
      ? 'text-xl'
      : displayLen <= 125 && rulesLines.length <= 3
        ? 'text-lg'
        : displayLen <= 175 && rulesLines.length <= 3
          ? 'text-sm'
          : 'text-xs',
  );
  const showVector = $derived(!artOnly && !forceLegacy && artCrop !== null);
  const ptText = $derived(
    card.power !== undefined && card.power !== null
      ? `${card.power}/${card.toughness}`
      : orc?.power !== undefined
        ? `${orc.power}/${orc.toughness}`
        : null,
  );
  const LAND_COLOR: Record<string, string> = {
    Plains: 'W',
    Island: 'U',
    Swamp: 'B',
    Mountain: 'R',
    Forest: 'G',
  };
  const isDevoid = $derived(
    rulesLines.some((l) => /^devoid\b/i.test(l)) ||
      (card.keywords ?? []).some((k) => /^devoid\b/i.test(k)),
  );
  // Full-card colour identity (border, header, type bar, AND body background)
  // so every card colour — including multicolour splits & Devoid — reads at a glance.
  const frame = $derived(cardFrame(costText, typeText, card.name, isDevoid));
  const frameStyle = $derived(frame.vectorStyle);
  const isMulti = $derived(frame.isMulti);
  const basicPip = $derived.by(() => {
    if (!typeText.includes('Basic') || !typeText.includes('Land')) return null;
    for (const [land, col] of Object.entries(LAND_COLOR)) {
      if (typeText.includes(land) || card.name.includes(land)) return col;
    }
    return null;
  });
  const kwList = $derived(card.keywords ?? []);
  const hasFoot = $derived(
    kwList.length > 0 || (isCreature && pt && ptText !== null) || (isPlaneswalker && loyaltyVal !== null),
  );

  // Dynamically size vector rules text to the largest font that fits the
  // actual rendered .vec__rules box without clipping (binary search over
  // scrollHeight <= clientHeight), re-fitting whenever the card resizes or
  // oracle text arrives.
  let rulesEl = $state<HTMLElement | null>(null);
  function fitRulesText(el: HTMLElement): void {
    const h = el.clientHeight;
    const w = el.clientWidth;
    if (h <= 0 || w <= 0) return;
    const maxPx =
      rulesLines.length === 1 && displayLen <= 30
        ? Math.min(16, w * 0.095)
        : displayLen <= 80
          ? Math.min(13.5, w * 0.076)
          : Math.min(12.2, w * 0.07);
    const minPx = Math.max(5.4, w * 0.032);
    // Measure with flex-start so overflow always increases scrollHeight.
    el.style.justifyContent = 'flex-start';
    let lo = minPx;
    let hi = Math.max(minPx, maxPx);
    let best = minPx;
    for (let step = 0; step < 8; step++) {
      const mid = (lo + hi) / 2;
      el.style.fontSize = `${mid.toFixed(2)}px`;
      if (el.scrollHeight <= h + 0.5 && el.scrollWidth <= w + 0.5) {
        best = mid;
        lo = mid;
      } else {
        hi = mid;
      }
    }
    // Slight safety floor so descenders never clip on subpixel rounding.
    const finalPx = Math.max(minPx, Math.floor(best * 10) / 10);
    el.style.fontSize = `${finalPx}px`;
    el.style.justifyContent = el.scrollHeight <= h * 0.88 ? 'center' : 'flex-start';
  }

  $effect(() => {
    const el = rulesEl;
    // Track reactive inputs so text arrival or card changes trigger a re-fit.
    const lines = rulesLines;
    const isBasic = basicPip !== null;
    if (!el || !showVector || isBasic || lines.length === 0) {
      if (el) {
        el.style.fontSize = '';
        el.style.justifyContent = '';
      }
      return;
    }
    let raf = requestAnimationFrame(() => fitRulesText(el));
    const ro = typeof ResizeObserver !== 'undefined'
      ? new ResizeObserver(() => {
          cancelAnimationFrame(raf);
          raf = requestAnimationFrame(() => fitRulesText(el));
        })
      : null;
    ro?.observe(el);
    return () => {
      cancelAnimationFrame(raf);
      ro?.disconnect();
    };
  });
</script>

{#if showVector}
  <div class="card-image card-image--{size} card-image--vector" class:multi={isMulti} style={frameStyle}>
    <div class="vec">
      <div class="vec__head">
        <span class="vec__name">{card.name}</span>
        {#if pipCost}<span class="vec__cost"><ManaSymbols cost={pipCost} size="inline" /></span>{/if}
      </div>
      <div class="vec__art">
        <img src={artCrop} alt={card.name} loading="lazy" draggable="false" />
      </div>
      <div class="vec__type">{typeText}</div>
      <div class="vec__body" class:vec__body--basic={basicPip !== null}>
        <div class="vec__rules {rulesSizeClass}" class:vec__rules--basic={basicPip !== null} bind:this={rulesEl}>
          {#if basicPip !== null}
            <span class="vec__basic-pip"><ManaSymbols cost={basicPip} /></span>
          {:else}
            {#each rulesLines as line, i (i)}
              <p class="vec__line"><OracleText text={line} /></p>
            {/each}
          {/if}
        </div>
        {#if hasFoot}
          <div class="vec__foot">
            <div class="vec__kws">
              {#if kwList.length}
                <KeywordIcons keywords={kwList} cap={3} size={12} />
              {/if}
            </div>
            {#if isCreature && pt && ptText}
              <span class="vec__pt data">{ptText}</span>
            {:else if isPlaneswalker && loyaltyVal !== null}
              <span class="vec__loyalty data" title="Loyalty">{loyaltyVal}</span>
            {/if}
          </div>
        {/if}
      </div>
    </div>
  </div>
{:else if (artOnly && artCrop) || url}
  <div class="card-image card-image--{size}" class:card-image--crop={artOnly && artCrop !== null}>
    <img src={(artOnly && artCrop) ? artCrop : url} alt={card.name} loading="lazy" draggable="false" />
  </div>
{:else if fallback === 'text'}
  <div class="card-image card-image--{size}" class:card-image--crop={artOnly}>
    <div class="blank">
      <div class="blank__title">
        <span class="blank__name">{card.name}</span>
        {#if pipCost}<ManaSymbols cost={pipCost} size="inline" />{/if}
      </div>
      <div class="blank__well" aria-hidden="true">
        {#if offline}<span class="blank__offline" title="Card art unavailable: the image source is backed off."></span>{/if}
      </div>
      {#if !artOnly}
        <div class="blank__types">{card.types}</div>
        <div class="blank__foot">
          {#if isCreature && pt}<span class="blank__pt data">{card.power}/{card.toughness}</span>{/if}
        </div>
      {/if}
    </div>
  </div>
{/if}

<style>
  .card-image {
    display: inline-flex;
    flex: none;
    aspect-ratio: 63 / 88;
    border-radius: var(--card-radius, var(--radius-card));
    overflow: hidden;
  }
  .card-image--tile {
    width: var(--card-w, 90px);
    --face-t: var(--t-10);
  }
  /* Battlefield native art_crop keeps Scryfall's natural landscape ratio
     instead of clipping the sides into a tall portrait rectangle. */
  .card-image--crop {
    aspect-ratio: 626 / 457;
  }
  .card-image--large {
    width: var(--card-w-large, 220px);
    --face-t: var(--t-12);
  }
  .card-image img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    user-select: none;
    -webkit-user-drag: none;
  }

  /* Crisp vector card frame (MTG Arena style): rich colour / multicolour
     split border, name top-left, mana pips top-right, native art_crop,
     rules text (no flavor text), keyword icons bottom-left, P/T or Loyalty
     bottom-right. */
  .card-image--vector {
    container-type: inline-size;
    padding: 2.5px;
    box-sizing: border-box;
    background: var(--frame-bg, #6e727c);
  }
  .card-image--vector.multi {
    box-shadow: inset 0 0 0 1px var(--frame-gold, #cfa756);
  }

  .vec {
    position: relative;
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    padding: 2px;
    gap: 2px;
    box-sizing: border-box;
    border-radius: calc(var(--card-radius, var(--radius-card)) - 2px);
    background: var(--body-bg, #1c1e24);
    color: #f4f1ea;
    font-family: var(--font-ui);
    text-align: left;
    line-height: 1.25;
  }
  .vec__head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 4px;
    padding: 2px 5px;
    border-radius: 3px;
    background: var(--head-bg, #282c36);
    border: 1px solid color-mix(in srgb, var(--frame-gold, #888) 70%, transparent);
    flex: none;
  }
  .vec__name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 700;
    font-size: clamp(8.5px, 5.4cqw, 12.5px);
    color: #faf7f0;
    text-shadow: 0 1px 2px rgb(0 0 0 / 0.7);
  }
  .vec__cost {
    flex: none;
    display: inline-flex;
    align-items: center;
    margin-left: auto;
    font-size: clamp(8.5px, 5.8cqw, 12.5px);
  }
  .vec__art {
    flex: none;
    width: 100%;
    height: auto;
    aspect-ratio: 626 / 457;
    min-height: 0;
    overflow: hidden;
    border-radius: 2px;
    border: 1px solid color-mix(in srgb, var(--frame-a, #555963) 70%, transparent);
    background: #0f1014;
  }
  .vec__art img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    display: block;
  }
  .vec__type {
    flex: none;
    padding: 1px 5px;
    font-size: clamp(8px, 5.2cqw, 11.5px);
    font-weight: 600;
    color: #e4dfd4;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    background: linear-gradient(
      90deg,
      color-mix(in srgb, var(--frame-a, #555963) 34%, #1a1d24) 0%,
      color-mix(in srgb, var(--frame-b, #555963) 34%, #1a1d24) 100%
    );
    border-radius: 2px;
  }
  .vec__body {
    flex: 1 1 auto;
    min-height: 0;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    background: color-mix(in srgb, var(--body-bg, #1c1e24) 75%, #0c0d11);
    border: 1px solid color-mix(in srgb, var(--frame-a, #555963) 45%, transparent);
    border-radius: 2px;
  }
  .vec__body--basic {
    justify-content: center;
  }
  /* Rules region stops strictly above the in-flow footer so long rules text
     can never paint behind keyword icons or P/T / Loyalty badges. */
  .vec__rules {
    flex: 1 1 auto;
    min-height: 0;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 2px 5px;
    font-size: clamp(7.2px, 4.2cqw, 9.6px);
    line-height: 1.18;
    color: #f2eee6;
    --pip-inline-size: 1.3em;
    --pip-inline-svg: 0.94em;
    --pip-inline-font: 0.85em;
  }
  .vec__rules--basic {
    width: 100%;
    align-items: center;
    justify-content: center;
    padding: 0;
    overflow: visible;
  }
  .vec__basic-pip {
    display: inline-flex;
    transform: scale(2.6);
  }
  .vec__rules.text-lg {
    font-size: clamp(8.2px, 4.85cqw, 10.8px);
    line-height: 1.2;
  }
  .vec__rules.text-xl {
    font-size: clamp(10.5px, 7.6cqw, 15px);
    line-height: 1.32;
    --pip-inline-size: 1.15em;
    --pip-inline-svg: 0.84em;
  }
  .vec__rules.text-sm {
    justify-content: flex-start;
    font-size: clamp(6.6px, 3.7cqw, 8.6px);
    line-height: 1.15;
    padding: 2px 4px 1px;
  }
  .vec__rules.text-xs {
    justify-content: flex-start;
    font-size: clamp(5.7px, 3.3cqw, 7.8px);
    line-height: 1.12;
    padding: 2px 4px 1px;
  }
  .vec__rules :global(.vec__line) {
    margin: 0 0 0.3em;
  }
  .vec__rules.text-sm :global(.vec__line) {
    margin: 0 0 0.2em;
  }
  .vec__rules.text-xs :global(.vec__line) {
    margin: 0 0 0.14em;
  }
  .vec__rules :global(.vec__line:last-child) {
    margin-bottom: 0;
  }
  .vec__foot {
    flex: none;
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 4px;
    padding: 1px 3px 2px;
    pointer-events: none;
  }
  .vec__kws {
    display: inline-flex;
    align-items: center;
  }
  .vec__pt,
  .vec__loyalty {
    margin-left: auto;
    padding: 1px 5px;
    border-radius: 4px;
    background: color-mix(in srgb, var(--frame-a, #555963) 45%, #16181f);
    border: 1.5px solid color-mix(in srgb, var(--frame-gold, #ccc) 85%, #fff);
    font-size: clamp(9px, 6.2cqw, 13.5px);
    font-weight: 700;
    line-height: 1.1;
    color: #fffdf8;
    box-shadow: 0 1px 4px rgb(0 0 0 / 0.6);
  }
  .vec__loyalty {
    border-radius: 4px 4px 9px 9px;
  }

  /* A card blank, not a grey box: warm felt ground in the board's own
     register, an inset rule standing in for the printed border, and the three
     things a player needs off a face they cannot see the art of. */
  .blank {
    position: relative;
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    gap: 0.3em;
    padding: 0.5em;
    box-sizing: border-box;
    /* A card is an object lying ON the felt, so the blank's ground is one step
       above the board it sits on — at --felt-raised it read as a hole cut in
       the quadrant rather than a card placed on it — with a lit edge for the
       card's own rim. */
    background: var(--edge-felt);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ink-faint) 40%, transparent);
    color: var(--ink);
    font-size: var(--face-t, var(--t-10));
    line-height: 1.25;
  }
  .blank__title {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 0.4em;
    padding-bottom: 0.35em;
    border-bottom: 1px solid color-mix(in srgb, var(--ink-faint) 30%, transparent);
  }
  .blank__name {
    font-weight: 600;
    /* Two lines of name, then clip: a long name must not push the type line
       off a 90px face. */
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    overflow: hidden;
  }
  /* The art window, empty. A card blank has a place where the art goes, and
     drawing that place is what stops the middle of the face reading as a
     rendering failure: the well is recessed, so the eye takes it as part of
     the blank rather than as something that did not load. */
  .blank__well {
    position: relative;
    flex: 1;
    min-height: 0;
    background: var(--felt-sunk);
    box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--felt) 70%, transparent);
    border-radius: 1px;
  }
  /* A printed card puts the type line under the art and the numbers in the
     bottom corner, with the text box between them. The blank keeps that
     skeleton, and the empty strip at the foot is the text box: it is also
     exactly where a board tile lays its own current-state band, so the two
     do not fight over the same pixels. */
  .blank__types {
    min-width: 0;
    padding-top: 0.35em;
    border-top: 1px solid color-mix(in srgb, var(--ink-faint) 30%, transparent);
    color: var(--ink-dim);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .blank__foot {
    display: flex;
    align-items: flex-end;
    justify-content: flex-end;
    min-height: 1.5em;
  }
  .blank__pt {
    flex: none;
    font-size: 1.15em;
    font-weight: 500;
    color: var(--ink);
  }
  /* The whole marker is one dim dot in the corner of the empty well. */
  .blank__offline {
    position: absolute;
    right: 0.35em;
    bottom: 0.35em;
    width: 0.35em;
    height: 0.35em;
    border-radius: 999px;
    background: var(--ink-faint);
  }
</style>
