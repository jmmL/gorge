<script lang="ts">
  import type { CardView, View } from '../protocol';
  import { findCardAnywhere } from '../lib/board';
  import CardImage from './CardImage.svelte';
  import CardDetail from './CardDetail.svelte';
  import { HoverCard, type AnchorRect } from '../lib/carddetail.svelte';

  /**
   * Compact, non-blocking on-board readout for the opponent's most recent
   * spell/ability/land play when the side rail is hidden. Stays visible until
   * dismissed, replaced by a newer opponent action, or the next turn begins.
   */
  let {
    view,
    events,
    viewerSeat,
  }: {
    view: View;
    events: readonly { event: { kind: string; player?: number; obj?: number; text?: string } }[];
    viewerSeat: number;
  } = $props();

  let dismissedKey = $state<string | null>(null);
  const hover = new HoverCard();
  let anchor = $state<AnchorRect | null>(null);

  const WATCH = new Set(['cast', 'play_land', 'activate', 'stack_resolve']);

  const latest = $derived.by(() => {
    for (let i = events.length - 1; i >= 0; i--) {
      const ev = events[i]?.event;
      if (!ev) continue;
      if (ev.kind === 'turn') break;
      if (!WATCH.has(ev.kind)) continue;
      if (ev.player === undefined || ev.player === viewerSeat) continue;
      const key = `${i}:${ev.kind}:${ev.obj ?? ''}:${ev.text ?? ''}`;
      const card: CardView | null = ev.obj !== undefined ? findCardAnywhere(view, ev.obj) : null;
      const text = ev.text || (card ? card.name : ev.kind);
      return { key, kind: ev.kind, card, text };
    }
    return null;
  });

  const shown = $derived(latest && latest.key !== dismissedKey ? latest : null);

  $effect(() => {
    hover.superviseRendering(shown?.card?.id ?? -1);
  });

  function capture(el: HTMLElement): void {
    const r = el.getBoundingClientRect();
    anchor = { left: r.left, top: r.top, right: r.right };
  }
</script>

{#if shown}
  <aside
    class="last-bot"
    data-last-bot-action
    aria-label="Last opponent action"
    onpointerenter={(e) => shown.card && hover.arm(shown.card.id, () => capture(e.currentTarget))}
    onpointerleave={() => hover.close()}
  >
    {#if shown.card}
      <div class="thumb"><CardImage card={shown.card} artOnly={true} fallback="none" /></div>
    {/if}
    <div class="body">
      <span class="t">{shown.text}</span>
    </div>
    <button type="button" class="close" aria-label="Dismiss" onclick={() => (dismissedKey = shown.key)}>×</button>
    {#if shown.card && hover.show && anchor}
      <CardDetail card={shown.card} {anchor} />
    {/if}
  </aside>
{/if}

<style>
  .last-bot {
    position: absolute;
    right: 2.25rem;
    top: 0.4rem;
    z-index: 12;
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 19rem;
    padding: 5px 8px 5px 6px;
    border-radius: 6px;
    border: 1px solid var(--edge-inst);
    background: var(--instrument);
    box-shadow: 0 4px 12px rgb(0 0 0 / 0.45);
    color: var(--ink-inst);
  }
  .thumb {
    flex: none;
    width: 44px;
    --card-w: 44px;
    aspect-ratio: 626 / 457;
    border-radius: 3px;
    overflow: hidden;
    line-height: 0;
  }
  .body {
    min-width: 0;
    display: flex;
    align-items: center;
  }
  .t {
    font: 500 var(--t-12)/1.25 var(--font-ui);
    color: var(--ink);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .close {
    flex: none;
    border: 0;
    background: none;
    color: var(--ink-dim);
    font: 700 0.9rem/1 var(--font-ui);
    cursor: pointer;
    padding: 2px 4px;
  }
  .close:hover {
    color: var(--ink);
  }
</style>
