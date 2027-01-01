/* Atlas Server — Media Grid Component
 * Responsive grid with density support, skeleton loading, empty states.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';

/* ==========================================================================
   MEDIA GRID CLASS
   ========================================================================== */

export class MediaGrid {
  /**
   * @param {HTMLElement} container - Mount point
   * @param {Object} options
   * @param {string} options.title - Section title
   * @param {string} options.subtitle - Section subtitle
   * @param {string} options.viewAllHref - Link for "Tümünü Gör"
   * @param {Function} options.loadItems - Async function returning items[]
   * @param {Object} [options.emptyState] - {icon, title, description, actionLabel, actionHandler}
   * @param {boolean} [options.horizontal=false] - Render as horizontal rail
   * @param {string} [options.id] - Unique ID for this grid
   */
  constructor(container, options = {}) {
    this.container = container;
    this.options = {
      title: '',
      subtitle: '',
      viewAllHref: '',
      loadItems: () => Promise.resolve([]),
      emptyState: null,
      horizontal: false,
      id: `grid-${Math.random().toString(36).slice(2)}`,
      ...options,
    };

    this.items = [];
    this.loading = false;
    this.error = null;
    this.wrapper = null;
    this.gridEl = null;

    this.render();
    this.load();
  }

  render() {
    this.container.innerHTML = `
      <section class="content-block" data-grid-id="${this.options.id}" aria-labelledby="${this.options.id}-title">
        ${this.renderHeader()}
        <div class="media-grid-wrapper">
          <div class="media-grid-skeleton" aria-hidden="true"></div>
          <div class="media-grid-error" hidden></div>
          <div class="media-grid-empty" hidden></div>
          <div class="${this.options.horizontal ? 'horizontal-rail' : 'media-grid'}" role="list"></div>
        </div>
      </section>
    `;

    this.wrapper = this.container.querySelector('.media-grid-wrapper');
    this.gridEl = this.container.querySelector('.media-grid, .horizontal-rail');
    this.skeletonEl = this.container.querySelector('.media-grid-skeleton');
    this.errorEl = this.container.querySelector('.media-grid-error');
    this.emptyEl = this.container.querySelector('.media-grid-empty');
  }

  renderHeader() {
    if (!this.options.title && !this.options.viewAllHref) return '';

    return `
      <header class="section-header">
        <div>
          ${this.options.title ? `<h2 id="${this.options.id}-title" class="section-header__title">${this.escapeHtml(this.options.title)}</h2>` : ''}
          ${this.options.subtitle ? `<p class="section-header__subtitle">${this.escapeHtml(this.options.subtitle)}</p>` : ''}
        </div>
        ${this.options.viewAllHref ? `
          <a href="${this.escapeHtml(this.options.viewAllHref)}" class="btn btn--tertiary section-header__view-all">
            Tümünü Gör
            <svg class="btn-icon" aria-hidden="true"><use href="#icon-chevron-right"></use></svg>
          </a>
        ` : ''}
      </header>
    `;
  }

  async load() {
    if (this.loading) return;
    this.loading = true;
    this.error = null;
    this.showSkeleton();

    try {
      this.items = await this.options.loadItems();
      this.renderItems();
    } catch (err) {
      this.error = err.message || 'Yüklenemedi';
      this.showError();
    } finally {
      this.loading = false;
    }
  }

  showSkeleton() {
    this.skeletonEl.hidden = false;
    this.gridEl.hidden = true;
    this.errorEl.hidden = true;
    this.emptyEl.hidden = true;

    // Render skeleton cards
    const count = this.options.horizontal ? 6 : 8;
    this.skeletonEl.innerHTML = Array(count).fill(0).map(() => `
      <div class="skeleton-card">
        <div class="skeleton skeleton-card__poster"></div>
        <div class="skeleton skeleton-card__title"></div>
        <div class="skeleton skeleton-card__meta"></div>
      </div>
    `).join('');
  }

  showError() {
    this.skeletonEl.hidden = true;
    this.gridEl.hidden = true;
    this.emptyEl.hidden = true;
    this.errorEl.hidden = false;
    this.errorEl.innerHTML = `
      <div class="empty-state">
        <svg class="empty-state__icon" aria-hidden="true"><use href="#icon-alert-circle"></use></svg>
        <h3 class="empty-state__title">Yüklenemedi</h3>
        <p class="empty-state__description">${this.escapeHtml(this.error)}</p>
        <button class="btn btn--primary empty-state__action" data-retry>Tekrar Dene</button>
      </div>
    `;
    this.errorEl.querySelector('[data-retry]')?.addEventListener('click', () => this.load());
  }

  renderItems() {
    this.skeletonEl.hidden = true;
    this.errorEl.hidden = true;

    if (this.items.length === 0) {
      this.showEmpty();
      return;
    }

    this.emptyEl.hidden = true;
    this.gridEl.hidden = false;
    this.gridEl.innerHTML = this.items.map(item => this.renderItem(item)).join('');
    this.bindItemClicks();
  }

  showEmpty() {
    this.gridEl.hidden = true;
    this.emptyEl.hidden = false;

    const empty = this.options.emptyState || {
      icon: 'icon-movie',
      title: 'İçerik bulunamadı',
      description: 'Bu kategoride henüz öğe yok.',
    };

    this.emptyEl.innerHTML = `
      <div class="empty-state">
        <svg class="empty-state__icon" aria-hidden="true"><use href="#${empty.icon}"></use></svg>
        <h3 class="empty-state__title">${this.escapeHtml(empty.title)}</h3>
        <p class="empty-state__description">${this.escapeHtml(empty.description)}</p>
        ${empty.actionLabel && empty.actionHandler ? `
          <button class="btn btn--primary empty-state__action" data-action>${this.escapeHtml(empty.actionLabel)}</button>
        ` : ''}
    `;

    this.emptyEl.querySelector('[data-action]')?.addEventListener('click', empty.actionHandler);
  }

  renderItem(item) {
    const badgeClass = `badge--${item.type || 'movie'}`;
    const posterUrl = item.poster || item.posterUrl || item.image;
    const rating = item.rating || item.vote_average;
    const year = item.year || item.release_date?.slice(0, 4) || item.first_air_date?.slice(0, 4);
    const provider = item.provider || item.provider_name;

    return `
      <article class="media-card" role="listitem" data-id="${this.escapeHtml(item.id)}" data-type="${this.escapeHtml(item.type || 'movie')}">
        <div class="media-card__poster">
          ${posterUrl ? `<img class="media-card__img" src="${this.escapeHtml(posterUrl)}" alt="" loading="lazy">` : '<div class="media-card__placeholder"></div>'}
          <div class="media-card__scrim"></div>
          <div class="media-card__badges">
            <span class="badge ${badgeClass}">${this.getTypeLabel(item.type)}</span>
            ${item.isLive ? '<span class="badge badge--live">CANLI</span>' : ''}
          </div>
          ${rating ? `
            <div class="media-card__rating">
              <svg class="media-card__rating-icon" aria-hidden="true"><use href="#icon-star"></use></svg>
              <span>${Number(rating).toFixed(1)}</span>
            </div>
          ` : ''}
          <div class="media-card__play-overlay">
            <button class="media-card__play-btn" aria-label="Oynat">
              <svg class="media-card__play-icon" aria-hidden="true"><use href="#icon-play"></use></svg>
            </button>
          </div>
        </div>
        <div class="media-card__body">
          <h3 class="media-card__title">${this.escapeHtml(item.title || item.name || 'Bilinmeyen')}</h3>
          <div class="media-card__meta">
            ${year ? `<span class="media-card__year">${this.escapeHtml(String(year))}</span>` : ''}
            ${provider ? `<span class="media-card__provider">${this.escapeHtml(provider)}</span>` : ''}
          </div>
          <div class="media-card__actions">
            <button class="btn btn--primary btn--icon" data-play aria-label="Oynat" title="Oynat">
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-play"></use></svg>
            </button>
            <button class="btn btn--secondary btn--icon" data-info aria-label="Detaylar" title="Detaylar">
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-info"></use></svg>
            </button>
            ${this.canAddToLibrary(item) ? `
              <button class="btn btn--tertiary btn--icon" data-library aria-label="Kütüphaneye ekle" title="Kütüphaneye ekle">
                <svg class="btn-icon" aria-hidden="true"><use href="#icon-plus"></use></svg>
              </button>
            ` : ''}
          </div>
        </div>
      </article>
    `;
  }

  bindItemClicks() {
    this.gridEl.querySelectorAll('.media-card').forEach(card => {
      const id = card.dataset.id;
      const type = card.dataset.type || 'movie';

      // Play button
      card.querySelector('[data-play]')?.addEventListener('click', (e) => {
        e.stopPropagation();
        this.playItem(id, type);
      });

      // Info button
      card.querySelector('[data-info]')?.addEventListener('click', (e) => {
        e.stopPropagation();
        this.showInfo(id, type);
      });

      // Library button
      card.querySelector('[data-library]')?.addEventListener('click', (e) => {
        e.stopPropagation();
        this.addToLibrary(id, type);
      });

      // Card click (default to play)
      card.addEventListener('click', () => {
        this.playItem(id, type);
      });

      // Keyboard support
      card.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          this.playItem(id, type);
        }
      });
    });
  }

  playItem(id, type) {
    router.navigate(`/${type}/${id}`);
  }

  showInfo(id, type) {
    // TODO: Open modal with details
    console.log('Show info:', type, id);
  }

  addToLibrary(id, type) {
    // TODO: Add to library
    store.showToast('success', 'Eklendi', 'Kütüphaneye eklendi');
  }

  canAddToLibrary(item) {
    // Check if already in library
    return !store.getLibraryItemById(item.id);
  }

  /* ----- Public API ----- */

  refresh() {
    this.load();
  }

  setItems(items) {
    this.items = items;
    this.renderItems();
  }

  destroy() {
    this.container.innerHTML = '';
  }

  /* ----- Utils ----- */

  escapeHtml(str) {
    return String(str).replace(/[&<>"']/g, c => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[c]));
  }

  getTypeLabel(type) {
    const labels = { movie: 'Film', series: 'Dizi', anime: 'Anime', tv: 'TV', other: 'Diğer' };
    return labels[type] || type;
  }
}

/* ==========================================================================
   FACTORY
   ========================================================================== */

export function createMediaGrid(container, options) {
  return new MediaGrid(container, options);
}