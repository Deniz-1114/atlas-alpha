/* Atlas Server — Movies Page
 * Browse all movies with filtering and search.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';
import { api } from '/static/js/api.js';
import { MediaGrid } from '/static/js/components/MediaGrid.js';
import { SearchBar } from '/static/js/components/SearchBar.js';

/* ==========================================================================
   MOVIES PAGE CLASS
   ========================================================================== */

export class PageMovies {
  /**
   * @param {HTMLElement} mount
   * @param {Object} match
   */
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.grid = null;
    this.searchBar = null;
    this.currentPage = 1;
    this.loading = false;
    this.hasMore = true;
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-movies">
        <!-- Header with Search -->
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Filmler</h1>
          <p class="section-header__subtitle">Tüm filmleri keşfet</p>
        </header>

        <!-- Search Bar -->
        <div class="search-bar-wrapper" style="max-width: 720px; margin: 0 auto var(--space-6);">
          <div id="search-mount" class="search-bar"></div>
        </div>

        <!-- Filter Chips -->
        <div class="chips-row" id="genre-chips" role="tablist" aria-label="Tür filtreleri" style="margin-bottom: var(--space-6);"></div>

        <!-- Grid -->
        <section class="content-block" aria-labelledby="movies-grid-title">
          <div id="grid-mount"></div>
        </section>

        <!-- Load More -->
        <div class="load-more-wrapper" style="text-align: center; margin-top: var(--space-6); display: none;">
          <button class="btn btn--secondary" id="load-more-btn" disabled>
            <span class="btn-text">Daha Fazla Yükle</span>
            <span class="btn-loading" hidden><div class="spinner spinner--sm"></div> Yükleniyor...</span>
          </button>
        </div>
      </div>
    `;

    // Initialize search
    this.searchBar = new SearchBar(this.mount.querySelector('#search-mount'));

    // Initialize grid
    this.grid = new MediaGrid(this.mount.querySelector('#grid-mount'), {
      title: '',
      loadItems: () => this.loadMovies(),
      emptyState: {
        icon: 'icon-movie',
        title: 'Film bulunamadı',
        description: 'Bu kriterlere uygun film yok.',
      },
    });

    // Setup genre chips
    this.renderGenreChips();

    // Load more button
    this.mount.querySelector('#load-more-btn')?.addEventListener('click', () => this.loadMore());

    // Initial load
    await this.loadMovies(true);
  }

  renderGenreChips() {
    const genres = [
      { id: '', label: 'Tümü' },
      { id: 'Action', label: 'Aksiyon' },
      { id: 'Adventure', label: 'Macera' },
      { id: 'Animation', label: 'Animasyon' },
      { id: 'Comedy', label: 'Komedi' },
      { id: 'Crime', label: 'Suç' },
      { id: 'Documentary', label: 'Belgesel' },
      { id: 'Drama', label: 'Dram' },
      { id: 'Family', label: 'Aile' },
      { id: 'Fantasy', label: 'Fantastik' },
      { id: 'History', label: 'Tarih' },
      { id: 'Horror', label: 'Korku' },
      { id: 'Music', label: 'Müzik' },
      { id: 'Mystery', label: 'Gizem' },
      { id: 'Romance', label: 'Romantik' },
      { id: 'Science Fiction', label: 'Bilim Kurgu' },
      { id: 'Thriller', label: 'Gerilim' },
      { id: 'War', label: 'Savaş' },
      { id: 'Western', label: 'Western' },
    ];

    const container = this.mount.querySelector('#genre-chips');
    container.innerHTML = genres.map((g, i) => `
      <button
        class="chip ${i === 0 ? 'chip--active' : ''}"
        role="tab"
        aria-selected="${i === 0}"
        data-genre="${this.escapeHtml(g.id)}"
      >
        ${this.escapeHtml(g.label)}
      </button>
    `).join('');

    container.querySelectorAll('.chip').forEach(chip => {
      chip.addEventListener('click', () => this.filterByGenre(chip.dataset.genre));
    });
  }

  async loadMovies(reset = false) {
    if (this.loading) return;
    this.loading = true;

    const btn = this.mount.querySelector('#load-more-btn');
    const btnText = btn?.querySelector('.btn-text');
    const btnLoading = btn?.querySelector('.btn-loading');

    if (reset) {
      this.currentPage = 1;
      this.hasMore = true;
      this.grid.showSkeleton();
    } else {
      if (btn) btn.disabled = true;
      if (btnText) btnText.hidden = true;
      if (btnLoading) btnLoading.hidden = false;
    }

    try {
      const genre = this.currentGenre || '';
      const result = await api.searchMedia('', 'movie');
      const items = result.items || [];

      // Filter by genre if needed (client-side for now)
      let filtered = items;
      if (genre) {
        filtered = items.filter(item =>
          item.genres?.some(g => g.toLowerCase() === genre.toLowerCase())
        );
      }

      if (reset) {
        this.grid.setItems(filtered);
      } else {
        this.grid.setItems([...this.grid.items, ...filtered]);
      }

      this.hasMore = filtered.length >= 20; // Assuming page size
      this.currentPage++;
    } catch (err) {
      store.showToast('error', 'Yüklenemedi', err.message);
    } finally {
      this.loading = false;
      if (btn) {
        btn.disabled = !this.hasMore;
        if (btnText) btnText.hidden = false;
        if (btnLoading) btnLoading.hidden = true;
      }
    }
  }

  loadMore() {
    this.loadMovies(false);
  }

  filterByGenre(genre) {
    this.currentGenre = genre || null;

    // Update chip states
    this.mount.querySelectorAll('#genre-chips .chip').forEach(chip => {
      const active = chip.dataset.genre === (genre || '');
      chip.classList.toggle('chip--active', active);
      chip.setAttribute('aria-selected', active);
    });

    // Reload
    this.loadMovies(true);
  }

  destroy() {
    this.grid?.destroy();
    this.searchBar?.destroy();
  }

  escapeHtml(str) {
    return String(str).replace(/[&<>"']/g, c => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[c]));
  }
}