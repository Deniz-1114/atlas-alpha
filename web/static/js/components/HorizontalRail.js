/* Atlas Server — Horizontal Rail Component
 * Touch-friendly horizontal scrolling with genre/group filters.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';

/* ==========================================================================
   HORIZONTAL RAIL CLASS
   ========================================================================== */

export class HorizontalRail {
  /**
   * @param {HTMLElement} container
   * @param {Object} options
   * @param {string} options.title
   * @param {string} options.subtitle
   * @param {Array<{id: string, label: string, loadItems: Function}>} options.groups - Tabs/groups
   * @param {Function} options.loadItems - Default loader if no groups
   * @param {string} options.emptyIcon
   * @param {string} options.emptyTitle
   * @param {string} options.emptyDescription
   */
  constructor(container, options = {}) {
    this.container = container;
    this.options = {
      title: '',
      subtitle: '',
      groups: [],
      loadItems: () => Promise.resolve([]),
      emptyIcon: 'icon-movie',
      emptyTitle: 'İçerik yok',
      emptyDescription: 'Bu kategoride henüz öğe bulunmuyor.',
      ...options,
    };

    this.currentGroup = 0;
    this.items = [];
    this.loading = false;
    this.railEl = null;
    this.chipsEl = null;

    this.render();
    this.loadGroup(0);
  }

  render() {
    this.container.innerHTML = `
      <section class="content-block" aria-labelledby="${this.options.id || 'rail'}-title">
        ${this.renderHeader()}
        ${this.renderChips()}
        <div class="horizontal-rail-wrapper">
          <div class="horizontal-rail-skeleton" aria-hidden="true"></div>
          <div class="horizontal-rail-empty" hidden></div>
          <div class="horizontal-rail" role="list"></div>
        </div>
      </section>
    `;

    this.railEl = this.container.querySelector('.horizontal-rail');
    this.chipsEl = this.container.querySelector('.chips-row');
    this.skeletonEl = this.container.querySelector('.horizontal-rail-skeleton');
    this.emptyEl = this.container.querySelector('.horizontal-rail-empty');
  }

  renderHeader() {
    if (!this.options.title) return '';
    return `
      <header class="section-header">
        <div>
          <h2 id="${(this.options.id || 'rail')}-title" class="section-header__title">${this.escapeHtml(this.options.title)}</h2>
          ${this.options.subtitle ? `<p class="section-header__subtitle">${this.escapeHtml(this.options.subtitle)}</p>` : ''}
        </div>
      </header>
    `;
  }

  renderChips() {
    if (this.options.groups.length <= 1) return '';

    return `
      <div class="chips-row" id="rail-chips" role="tablist" aria-label="${this.escapeHtml(this.options.title)} grupları">
        ${this.options.groups.map((group, i) => `
          <button
            class="chip ${i === 0 ? 'chip--active' : ''}"
            role="tab"
            aria-selected="${i === 0}"
            aria-controls="rail-panel-${i}"
            id="rail-tab-${i}"
            data-group-index="${i}"
          >
            ${this.escapeHtml(group.label)}
          </button>
        `).join('')}
      </div>
    `;
  }

  bindChipEvents() {
    if (!this.chipsEl) return;
    this.chipsEl.querySelectorAll('.chip').forEach((chip, i) => {
      chip.addEventListener('click', () => this.loadGroup(i));
    });
  }

  async loadGroup(index) {
    if (this.loading) return;

    this.currentGroup = index;
    this.loading = true;

    // Update chip states
    this.chipsEl?.querySelectorAll('.chip').forEach((chip, i) => {
      const active = i === index;
      chip.classList.toggle('chip--active', active);
      chip.setAttribute('aria-selected', active);
    });

    this.showSkeleton();

    try {
      const group = this.options.groups[index];
      const loader = group?.loadItems || this.options.loadItems;
      this.items = await loader();
      this.renderItems();
    } catch (err) {
      this.showEmpty(err.message);
    } finally {
      this.loading = false;
    }
  }

  showSkeleton() {
    this.skeletonEl.hidden = false;
    this.railEl.hidden = true;
    this.emptyEl.hidden = true;

    this.skeletonEl.innerHTML = Array(6).fill(0).map(() => `
      <div class="skeleton-card horizontal-rail__item">
        <div class="skeleton skeleton-card__poster"></div>
        <div class="skeleton skeleton-card__title"></div>
        <div class="skeleton skeleton-card__meta"></div>
      </div>
    `).join('');
  }

  showEmpty(error) {
    this.skeletonEl.hidden = true;
    this.railEl.hidden = true;
    this.emptyEl.hidden = false;
    this.emptyEl.innerHTML = `
      <div class="empty-state" style="padding: var(--space-8);">
        <svg class="empty-state__icon" aria-hidden="true"><use href="#${this.options.emptyIcon}"></use></svg>
        <h3 class="empty-state__title">${error ? 'Yüklenemedi' : this.escapeHtml(this.options.emptyTitle)}</h3>
        <p class="empty-state__description">${error || this.escapeHtml(this.options.emptyDescription)}</p>
        ${error ? `<button class="btn btn--primary empty-state__action" data-retry>Tekrar Dene</button>` : ''}
      </div>
    `;
    this.emptyEl.querySelector('[data-retry]')?.addEventListener('click', () => this.loadGroup(this.currentGroup));
  }

  renderItems() {
    this.skeletonEl.hidden = true;
    this.emptyEl.hidden = true;

    if (this.items.length === 0) {
      this.showEmpty();
      return;
    }

    this.railEl.hidden = false;
    this.railEl.innerHTML = this.items.map(item => this.renderItem(item)).join('');
    this.bindItemClicks();
  }

  renderItem(item) {
    const badgeClass = `badge--${item.type || 'movie'}`;
    const posterUrl = item.poster || item.posterUrl || item.image;
    const rating = item.rating || item.vote_average;
    const year = item.year || item.release_date?.slice(0, 4) || item.first_air_date?.slice(0, 4);

    return `
      <article class="horizontal-rail__item media-card" role="listitem" data-id="${this.escapeHtml(item.id)}" data-type="${this.escapeHtml(item.type || 'movie')}">
        <div class="media-card__poster">
          ${posterUrl ? `<img class="media-card__img" src="${this.escapeHtml(posterUrl)}" alt="" loading="lazy">` : '<div class="media-card__placeholder"></div>'}
          <div class="media-card__scrim"></div>
          <div class="media-card__badges">
            <span class="badge ${badgeClass}">${this.getTypeLabel(item.type)}</span>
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
          </div>
          <div class="media-card__actions">
            <button class="btn btn--primary btn--icon" data-play aria-label="Oynat" title="Oynat">
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-play"></use></svg>
            </button>
            <button class="btn btn--secondary btn--icon" data-info aria-label="Detaylar" title="Detaylar">
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-info"></use></svg>
            </button>
          </div>
        </div>
      </article>
    `;
  }

  bindItemClicks() {
    this.railEl.querySelectorAll('.media-card').forEach(card => {
      const id = card.dataset.id;
      const type = card.dataset.type || 'movie';

      card.querySelector('[data-play]')?.addEventListener('click', (e) => {
        e.stopPropagation();
        router.navigate(`/${type}/${id}`);
      });

      card.querySelector('[data-info]')?.addEventListener('click', (e) => {
        e.stopPropagation();
        // TODO: Show modal
      });

      card.addEventListener('click', () => {
        router.navigate(`/${type}/${id}`);
      });

      card.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          router.navigate(`/${type}/${id}`);
        }
      });
    });
  }

  /* ----- Public API ----- */

  refresh() {
    this.loadGroup(this.currentGroup);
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

export function createHorizontalRail(container, options) {
  return new HorizontalRail(container, options);
}