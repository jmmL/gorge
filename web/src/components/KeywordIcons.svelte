<script lang="ts">
  /**
   * Shared monochrome, single-weight inline SVG keyword icons (used on both
   * battlefield CardTiles and vector Hand/Stack CardImages).
   */
  let {
    keywords = [],
    cap = 3,
    size = 15,
  }: {
    keywords?: readonly string[];
    cap?: number;
    size?: number;
  } = $props();

  const KEYWORD_META: Record<string, { id: string; label: string }> = {
    flying: { id: 'flying', label: 'Flying' },
    deathtouch: { id: 'deathtouch', label: 'Deathtouch' },
    'double strike': { id: 'double-strike', label: 'Double strike' },
    'first strike': { id: 'first-strike', label: 'First strike' },
    lifelink: { id: 'lifelink', label: 'Lifelink' },
    trample: { id: 'trample', label: 'Trample' },
    vigilance: { id: 'vigilance', label: 'Vigilance' },
    menace: { id: 'menace', label: 'Menace' },
    reach: { id: 'reach', label: 'Reach' },
    hexproof: { id: 'hexproof', label: 'Hexproof' },
    indestructible: { id: 'indestructible', label: 'Indestructible' },
    haste: { id: 'haste', label: 'Haste' },
    protection: { id: 'protection', label: 'Protection' },
    ward: { id: 'ward', label: 'Ward' },
  };

  const marks = $derived.by(() => {
    const out: { id: string; label: string }[] = [];
    for (const k of keywords) {
      const lower = k.toLowerCase();
      const meta = KEYWORD_META[lower] ?? KEYWORD_META[lower.split(' ')[0]];
      if (!meta || out.some((m) => m.id === meta.id)) continue;
      out.push(meta);
    }
    return out;
  });

  const shown = $derived(marks.slice(0, cap));
  const hidden = $derived(marks.length - shown.length);
  const allLabels = $derived(marks.map((m) => m.label).join(', '));
</script>

{#if shown.length}
  <div class="kw-icons" style:--kw-size="{size}px" title={allLabels}>
    {#each shown as m (m.id)}
      <span class="kw-icon" title={m.label} aria-label={m.label}>
        <svg viewBox="0 0 16 16" width={size} height={size} fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          {#if m.id === 'flying'}
            <path d="M2 10c3-4 7-6 12-6-1 4-4 7-8 8l-2 2v-4z" />
          {:else if m.id === 'deathtouch'}
            <circle cx="8" cy="7" r="4.5" /><path d="M6.2 11.2v2.3h3.6v-2.3M6.5 6.8h.01M9.5 6.8h.01" />
          {:else if m.id === 'double-strike'}
            <path d="M9 1.8 4.5 8h3L6.5 14.2 12 7.2H8.8L9 1.8z" /><path d="M12.5 2.5v3M14 4h-3" />
          {:else if m.id === 'first-strike'}
            <path d="M9.5 1.8 4 8.5h4L6.8 14.2 12.5 7h-4l1-5.2z" />
          {:else if m.id === 'lifelink'}
            <path d="M8 13.5 3.2 8.7a3 3 0 0 1 4.2-4.2L8 5l.6-.5a3 3 0 0 1 4.2 4.2z" />
          {:else if m.id === 'trample'}
            <path d="M8 13.5v-10M4 7l4-4 4 4M3 13.5h10" />
          {:else if m.id === 'vigilance'}
            <path d="M8 1.8 3 3.8v4.2c0 3.2 2.2 5.3 5 6.2 2.8-.9 5-3 5-6.2V3.8z" />
          {:else if m.id === 'menace'}
            <path d="M1.8 8s2.4-4 6.2-4 6.2 4 6.2 4-2.4 4-6.2 4-6.2-4-6.2-4z" /><circle cx="8" cy="8" r="1.8" />
          {:else if m.id === 'reach'}
            <path d="M4 12.5 12 3.5M12 3.5H7.5M12 3.5V8" />
          {:else if m.id === 'hexproof'}
            <rect x="3.5" y="7.5" width="9" height="6" rx="1.2" /><path d="M5.5 7.5V5.5a2.5 2.5 0 0 1 5 0v2" />
          {:else if m.id === 'indestructible'}
            <path d="M8 1.8 13.5 8 8 14.2 2.5 8z" />
          {:else if m.id === 'haste'}
            <path d="M3 4l4 4-4 4M8.5 4l4 4-4 4" />
          {:else if m.id === 'protection'}
            <circle cx="8" cy="8" r="5.5" /><path d="M8 2.5v11M2.5 8h11" />
          {:else if m.id === 'ward'}
            <path d="M8 1.8 3 4v4c0 3 2.1 5.1 5 6.2 2.9-1.1 5-3.2 5-6.2V4z" /><circle cx="8" cy="7.8" r="1.6" />
          {/if}
        </svg>
      </span>
    {/each}
    {#if hidden > 0}<span class="kw-icon kw-more data">+{hidden}</span>{/if}
  </div>
{/if}

<style>
  .kw-icons {
    display: inline-flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px;
  }
  .kw-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: calc(var(--kw-size, 15px) + 6px);
    height: calc(var(--kw-size, 15px) + 6px);
    background: color-mix(in srgb, var(--felt-sunk, #110f0c) 90%, transparent);
    color: var(--ink, #ece6da);
    font-size: var(--t-11, 0.6875rem);
    line-height: 1;
    border-radius: 4px;
    border: 1px solid rgb(255 255 255 / 0.22);
  }
  .kw-more {
    width: auto;
    padding: 0 4px;
    color: var(--ink-dim, #a8a195);
    font-weight: 600;
  }
</style>
