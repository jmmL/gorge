/**
 * Tracks the battlefield permanent IDs that the hovered hand card's auto-pay
 * mana plan intends to tap, so CardTile can gently highlight them on hover.
 */
class AutoPayPreview {
  ids = $state<ReadonlySet<number>>(new Set());

  set(list: readonly number[]): void {
    this.ids = new Set(list);
  }

  clear(): void {
    if (this.ids.size > 0) this.ids = new Set();
  }

  has(id: number): boolean {
    return this.ids.has(id);
  }
}

export const autoPayPreview = new AutoPayPreview();
