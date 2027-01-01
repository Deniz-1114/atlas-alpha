/* Atlas Server — Search Page
 * Full-screen search results with filters.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';
import { api } from '/static/js/api.js';
import { MediaGrid } from '/static/js/components/MediaGrid.js';
import { SearchBar } from '/static/js/components/SearchBar.js';

/* ==========================================================================
   SEARCH PAGE CLASS
   ========================================================================== */

export class PageSearch {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.grid = null;
    this.searchBar = null;
    this.currentQuery = match.query.q || '';
    this.currentType = match.query.type || '';
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-search">
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Arama</h1>
          <p class="section-header__subtitle" id="search-subtitle">
            ${this.currentQuery ? `"${this.escapeHtml(this.currentQuery)}" için ${store.getState().searchResults.length} sonuç` : 'Film, dizi veya anime ara'}
          </p>
        </header>

        <!-- Search Bar -->
        <div class="search-bar-wrapper" style="max-width: 720px; margin: 0 auto var(--space-6);">
          <div id="search-mount" class="search-bar"></div>
        </div>

        <!-- Type Filter Chips -->
        <div class="chips-row" id="type-chips" role="tablist" aria-label="Tür filtreleri" style="margin-bottom: var(--space-6);">
          <button class="chip ${!this.currentType ? 'chip--active' : ''}" role="tab" data-type="">Tümü</button>
          <button class="chip ${this.currentType === 'movie' ? 'chip--active' : ''}" role="tab" data-type="movie">Filmler</button>
          <button class="chip ${this.currentType === 'series' ? 'chip--active' : ''}" role="tab" data-type="series">Diziler</button>
          <button class="chip ${this.currentType === 'anime' ? 'chip--active' : ''}" role="tab" data-type="anime">Anime</button>
        </div>

        <!-- Results Grid -->
        <section class="content-block" aria-labelledby="search-results-title">
          <div id="grid-mount"></div>
        </section>
      </div>
    `;

    // Initialize search bar with current query
    this.searchBar = new SearchBar(this.mount.querySelector('#search-mount'));
    if (this.currentQuery) {
      this.searchBar.input.value = this.currentQuery;
      this.searchBar.clearBtn.hidden = false;
    }

    // Initialize grid
    this.grid = new MediaGrid(this.mount.querySelector('#grid-mount'), {
      title: '',
      loadItems: () => this.loadResults(),
      emptyState: {
        icon: 'icon-search',
        title: 'Sonuç bulunamadı',
        description: this.currentQuery ? `"${this.escapeHtml(this.currentQuery)}" için sonuç yok.` : 'Arama yaparak başlayın.',
      },
    });

    // Type filter chips
    this.mount.querySelectorAll('#type-chips .chip').forEach(chip => {
      chip.addEventListener('click', () => this.filterByType(chip.dataset.type));
    });

    // Load initial results if query exists
    if (this.currentQuery) {
      await this.loadResults();
    }
  }

  async loadResults() {
    if (!this.currentQuery.trim()) {
      this.grid.setItems([]);
      return;
    }

    try {
      const result = await api.searchMedia(this.currentQuery, this.currentType);
      let items = result.items || [];

      if (this.currentType) {
        items = items.filter(i => i.type === this.currentType);
      }

      this.grid.setItems(items);

      // Update subtitle
      const subtitle = this.mount.querySelector('#search-subtitle');
      if (subtitle) {
        subtitle.textContent = `"${this.escapeHtml(this.currentQuery)}" için ${items.length} sonuç`;
      }
    } catch (err) {
      store.showToast('error', 'Arama başarısız', err.message);
    }
  }

  filterByType(type) {
    this.currentType = type || '';
    this.mount.querySelectorAll('#type-chips .chip').forEach(chip => {
      chip.classList.toggle('chip--active', chip.dataset.type === this.currentType);
    });
    this.loadResults();
  }

  destroy() {
    this.grid?.destroy();
    this.searchBar?.destroy();
  }

  escapeHtml(str) { return String(str).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
}