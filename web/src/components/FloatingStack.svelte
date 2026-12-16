<script lang="ts">
  import type { View } from '../protocol';
  import StackTile from './StackTile.svelte';

  /**
   * FloatingStack shows the stack over the board's right edge while anything
   * is on it, for layouts that hide the side rail (the board then gets the
   * full width). It is the same StackTile the rail uses, top of the stack
   * first, and it renders nothing while the stack is empty.
   */
  let {
    view,
    yields = null,
    onYield = null,
    viewerSeat = null,
  }: {
    view: View;
    yields?: ReadonlySet<string> | null;
    onYield?: ((key: string) => void) | null;
    viewerSeat?: number | null;
  } = $props();

  const topFirst = $derived([...view.stack].reverse());
</script>

{#if topFirst.length > 0}
  <section class="float-stack" data-floating-stack aria-label="Stack">
    <h3>Stack <span class="count">{topFirst.length}</span>{#if topFirst.length > 1}<span class="note">top resolves first</span>{/if}</h3>
    <div class="items">
      {#each topFirst as s, i (s.id)}
        <StackTile stack={s} {view} emphasized={i === 0} dimmed={i > 0} {yields} {onYield} {viewerSeat} />
      {/each}
    </div>
  </section>
{/if}

<style>
  .float-stack {
    position: absolute;
    /* Right side of your half of the board, growing up from just above the
       hand and the Pass button: a near-table prompt sits above the centre
       lane's controls in the opponent's half, so the two never cover each
       other, and the edge tabs are higher up. */
    right: var(--sp-3);
    bottom: 11rem;
    z-index: 20;
    width: min(19rem, 34%);
    max-height: 34%;
    display: flex;
    flex-direction: column;
    background: var(--instrument);
    border: 1px solid var(--edge-inst);
    border-left: 3px solid var(--initiative, #d4ad62);
    border-radius: var(--radius);
    box-shadow: 0 10px 28px rgb(0 0 0 / 0.45);
    color: var(--ink-inst);
    overflow: hidden;
  }
  h3 {
    margin: 0;
    padding: var(--sp-2) var(--sp-3);
    font: 600 var(--t-14) var(--font-ui);
    border-bottom: 1px solid var(--edge-inst);
    display: flex;
    align-items: baseline;
    gap: var(--sp-2);
  }
  .count { color: var(--ink-dim); font-weight: 400; }
  .note { margin-left: auto; color: var(--ink-dim); font-weight: 400; font-size: var(--t-12); }
  .items {
    overflow-y: auto;
    padding: var(--sp-2);
    display: flex;
    flex-direction: column;
    gap: var(--sp-2);
  }
</style>
