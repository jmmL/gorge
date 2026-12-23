<script lang="ts">
  import type { Decision, View } from '../protocol';
  import type { SeatPanelState } from '../lib/seatpanel.svelte';
  import { attackLines, attackerLetters, blockLines, damageText, noAttackAllowed, noBlocksAllowed, unblockedDamage } from '../lib/prompts/combat';
  import { submitLabel } from '../lib/prompts/anatomy';
  import { combatBoard } from '../lib/combatboard.svelte';
  import { blurAfterPointer } from '../lib/pointer';

  /**
   * CombatBar answers the attackers / blockers declarations where the action
   * button sits, under the player's hand of attention: the board is where
   * combat is declared (click a creature to attack; click an attacker then
   * your blocker), so this bar only says where the declaration stands and
   * holds the commit buttons. It replaces the rail's prompt box for combat.
   */
  let { decision, view, logic }: { decision: Decision; view: View; logic: SeatPanelState } = $props();

  const attacking = $derived(decision.kind === 'attackers');
  const lines = $derived(attacking ? attackLines(decision, view, logic.picked) : []);
  const blocks = $derived(attacking ? [] : blockLines(decision, view, logic.picked));
  const letters = $derived(attacking ? new Map<number, string>() : attackerLetters(decision, view));
  const damage = $derived(attacking ? null : unblockedDamage(decision, view, logic.picked));
  const title = $derived(attacking ? 'Declare attackers' : 'Declare blockers');
  const state = $derived.by(() => {
    if (attacking) return lines.length === 0 ? 'No attackers chosen' : `${lines.length} attacking`;
    const blocked = blocks.filter((b) => b.blocked).length;
    const head = `${blocked} of ${blocks.length} blocked`;
    const d = damageText(damage);
    return d ? `${head} · ${d}` : `${head} · you take no damage`;
  });
  const hint = $derived.by(() => {
    if (attacking) return 'Click your creatures to attack.';
    if (combatBoard.attacker !== null) return `Now click your creature to block ${letters.get(combatBoard.attacker) ?? 'it'}.`;
    if (combatBoard.blocker !== null) return 'Now click the attacker it should block.';
    return 'Click an attacker, then your blocker.';
  });
  const canNone = $derived(attacking ? noAttackAllowed(decision) : noBlocksAllowed(decision));
</script>

<div class="combat-bar" class:attacking data-combat-bar>
  <div class="head">
    <span class="title">{title}</span>
    <span class="state" data-combat-state>{state}</span>
  </div>
  <p class="hint" class:armed={combatBoard.attacker !== null || combatBoard.blocker !== null} data-combat-hint>{hint}</p>
  {#if logic.error}<p class="error" role="alert">{logic.error}</p>{/if}
  <div class="buttons">
    {#if attacking || canNone}
      <div class="buttons-row">
        {#if attacking}
          <button type="button" class="ghost" data-attack-all disabled={logic.busy} onclick={(e) => { logic.attackWithAll(); blurAfterPointer(e); }}>All</button>
        {/if}
        {#if canNone}
          <button type="button" class="ghost" data-no-attack={attacking || undefined} data-no-blocks={!attacking || undefined} disabled={logic.busy} onclick={(e) => { logic.declareNone(); blurAfterPointer(e); }}>{attacking ? 'No attack' : 'No blocks'}</button>
        {/if}
      </div>
    {/if}
    <button type="button" class="go" data-submit disabled={!logic.canSubmit || logic.busy} onclick={(e) => { logic.submit(e.ctrlKey); blurAfterPointer(e); }}>{submitLabel(decision)}</button>
  </div>
</div>

<style>
  .combat-bar {
    position: absolute;
    right: 0;
    bottom: 0;
    width: 14rem;
    display: flex;
    flex-direction: column;
    gap: 5px;
    padding: 0.5rem 0.6rem 0.6rem;
    border-radius: 12px;
    border: 1px solid color-mix(in srgb, #5b9bff 55%, var(--edge-inst));
    background: color-mix(in srgb, var(--instrument) 94%, transparent);
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.45);
    backdrop-filter: blur(6px);
  }
  .combat-bar.attacking {
    border-color: color-mix(in srgb, var(--ember) 60%, var(--edge-inst));
  }
  .head {
    display: flex;
    flex-direction: column;
    gap: 1px;
  }
  .title {
    font: 700 var(--t-20) / 1.1 var(--font-serif);
    color: var(--ink);
  }
  .state {
    font: 500 var(--t-12) var(--font-ui);
    color: var(--ink);
  }
  .hint,
  .error {
    margin: 0;
    font-size: var(--t-12);
    color: var(--ink-dim);
  }
  .hint.armed {
    color: var(--gilt);
  }
  .error {
    color: var(--danger);
  }
  .buttons {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .buttons-row {
    display: flex;
    gap: 5px;
  }
  .buttons-row .ghost {
    flex: 1;
  }
  button {
    white-space: nowrap;
    border-radius: 8px;
    font: 500 var(--t-12) var(--font-ui);
    cursor: pointer;
    padding: 0.45rem 0.7rem;
  }
  .ghost {
    border: 1px solid var(--edge-inst);
    background: var(--instrument-raised, var(--instrument));
    color: var(--ink-inst);
  }
  .ghost:hover:not(:disabled) {
    border-color: var(--ink-dim);
    color: var(--ink);
  }
  .go {
    flex: 1;
    border: 1px solid color-mix(in srgb, var(--gilt) 70%, #fff);
    background: linear-gradient(180deg, color-mix(in srgb, var(--gilt) 88%, #fff) 0%, var(--gilt) 100%);
    color: #2a1f0e;
    font-weight: 700;
    font-size: var(--t-14);
  }
  .go:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
