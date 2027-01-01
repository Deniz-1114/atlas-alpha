/* Atlas Server — Series Page
 * Browse all series with filtering.
 */

import { store } from '/static/js/store.js';
import { api } from '/static/js/api.js';
import { MediaGrid } from '/static/js/components/MediaGrid.js';

/* ==========================================================================
   SERIES PAGE CLASS
   ========================================================================== */

export class PageSeries {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.grid = null;
    this.currentGenre = '';
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-series">
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Diziler</h1>
          <p class="section-header__subtitle">Tüm dizileri keşfet</p>
        </header>

        <div class="chips-row" id="genre-chips" role="tablist" aria-label="Tür filtreleri" style="margin-bottom: var(--space-6);"></div>

        <section class="content-block" aria-labelledby="series-grid-title">
          <div id="grid-mount"></div>
        </section>
      </div>
    `;

    this.grid = new MediaGrid(this.mount.querySelector('#grid-mount'), {
      title: '',
      loadItems: () => this.loadSeries(),
      emptyState: {
        icon: 'icon-series',
        title: 'Dizi bulunamadı',
        description: 'Bu kriterlere uygun dizi yok.',
      },
    });

    this.renderGenreChips();
    await this.loadSeries();
  }

  renderGenreChips() {
    const genres = [
      { id: '', label: 'Tümü' },
      { id: 'Action & Adventure', label: 'Aksiyon' },
      { id: 'Animation', label: 'Animasyon' },
      { id: 'Comedy', label: 'Komedi' },
      { id: 'Crime', label: 'Suç' },
      { id: 'Documentary', label: 'Belgesel' },
      { id: 'Drama', label: 'Dram' },
      { id: 'Family', label: 'Aile' },
      { id: 'Kids', label: 'Çocuk' },
      { id: 'Mystery', label: 'Gizem' },
      { id: 'News', label: 'Haber' },
      { id: 'Reality', label: 'Reality' },
      { id: 'Sci-Fi & Fantasy', label: 'Bilim Kurgu' },
      { id: 'Soap', label: 'Dizi' },
      { id: 'Talk', label: 'Sohbet' },
      { id: 'War & Politics', label: 'Savaş' },
      { id: 'Western', label: 'Western' },
    ];

    const container = this.mount.querySelector('#genre-chips');
    container.innerHTML = genres.map((g, i) => `
      <button class="chip ${i === 0 ? 'chip--active' : ''}" role="tab" data-genre="${this.escapeHtml(g.id)}">${this.escapeHtml(g.label)}</button>
    `).join('');

    container.querySelectorAll('.chip').forEach(chip => {
      chip.addEventListener('click', () => this.filterByGenre(chip.dataset.genre));
    });
  }

  async loadSeries() {
    try {
      const result = await api.searchMedia('', 'series');
      let items = result.items || [];

      if (this.currentGenre) {
        items = items.filter(item =>
          item.genres?.some(g => g.toLowerCase() === this.currentGenre.toLowerCase())
        );
      }

      this.grid.setItems(items);
    } catch (err) {
      store.showToast('error', 'Yüklenemedi', err.message);
    }
  }

  filterByGenre(genre) {
    this.currentGenre = genre || null;
    this.mount.querySelectorAll('#genre-chips .chip').forEach(chip => {
      chip.classList.toggle('chip--active', chip.dataset.genre === (genre || ''));
    });
    this.loadSeries();
  }

  destroy() { this.grid?.destroy(); }
  escapeHtml(str) { return String(str).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
}