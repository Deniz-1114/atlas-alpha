/* Atlas Server — Anime Page
 * Browse all anime with filtering.
 */

import { store } from '/static/js/store.js';
import { api } from '/static/js/api.js';
import { MediaGrid } from '/static/js/components/MediaGrid.js';

/* ==========================================================================
   ANIME PAGE CLASS
   ========================================================================== */

export class PageAnime {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.grid = null;
    this.currentGenre = '';
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-anime">
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Anime</h1>
          <p class="section-header__subtitle">Tüm anime içerikleri</p>
        </header>

        <div class="chips-row" id="genre-chips" role="tablist" aria-label="Tür filtreleri" style="margin-bottom: var(--space-6);"></div>

        <section class="content-block" aria-labelledby="anime-grid-title">
          <div id="grid-mount"></div>
        </section>
      </div>
    `;

    this.grid = new MediaGrid(this.mount.querySelector('#grid-mount'), {
      title: '',
      loadItems: () => this.loadAnime(),
      emptyState: {
        icon: 'icon-anime',
        title: 'Anime bulunamadı',
        description: 'Bu kriterlere uygun anime yok.',
      },
    });

    this.renderGenreChips();
    await this.loadAnime();
  }

  renderGenreChips() {
    const genres = [
      { id: '', label: 'Tümü' },
      { id: 'Action', label: 'Aksiyon' },
      { id: 'Adventure', label: 'Macera' },
      { id: 'Comedy', label: 'Komedi' },
      { id: 'Drama', label: 'Dram' },
      { id: 'Fantasy', label: 'Fantastik' },
      { id: 'Horror', label: 'Korku' },
      { id: 'Mystery', label: 'Gizem' },
      { id: 'Romance', label: 'Romantik' },
      { id: 'Sci-Fi', label: 'Bilim Kurgu' },
      { id: 'Slice of Life', label: 'Günlük Yaşam' },
      { id: 'Sports', label: 'Spor' },
      { id: 'Supernatural', label: 'Süpernatürel' },
    ];

    const container = this.mount.querySelector('#genre-chips');
    container.innerHTML = genres.map((g, i) => `
      <button class="chip ${i === 0 ? 'chip--active' : ''}" role="tab" data-genre="${this.escapeHtml(g.id)}">${this.escapeHtml(g.label)}</button>
    `).join('');

    container.querySelectorAll('.chip').forEach(chip => {
      chip.addEventListener('click', () => this.filterByGenre(chip.dataset.genre));
    });
  }

  async loadAnime() {
    try {
      const result = await api.searchMedia('', 'anime');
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
    this.loadAnime();
  }

  destroy() { this.grid?.destroy(); }
  escapeHtml(str) { return String(str).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
}