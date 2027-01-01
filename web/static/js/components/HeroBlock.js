/* Atlas Server — Hero Block Component
 * Asymmetric hero with poster + metadata + actions.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';

/* ==========================================================================
   HERO BLOCK CLASS
   ========================================================================== */

export class HeroBlock {
  /**
   * @param {HTMLElement} container
   * @param {Object} options
   * @param {Object} options.item - Media item data
   * @param {string} options.item.id
   * @param {string} options.item.title
   * @param {string} options.item.type
   * @param {string} options.item.poster
   * @param {number} options.item.year
   * @param {number} options.item.rating
   * @param {string} options.item.description
   * @param {string} options.item.provider
   * @param {string[]} options.item.genres
   */
  constructor(container, options = {}) {
    this.container = container;
    this.item = options.item || null;
    this.render();
  }

  render() {
    if (!this.item) {
      this.container.innerHTML = '';
      return;
    }

    const badgeClass = `badge--${this.item.type || 'movie'}`;
    const rating = this.item.rating || this.item.vote_average;
    const year = this.item.year || this.item.release_date?.slice(0, 4) || this.item.first_air_date?.slice(0, 4);
    const genres = this.item.genres || [];

    this.container.innerHTML = `
      <article class="hero-block" aria-labelledby="hero-title">
        <div class="hero-block__poster-wrapper">
          ${this.item.poster ? `
            <img class="hero-block__poster" src="${this.escapeHtml(this.item.poster)}" alt="${this.escapeHtml(this.item.title)}" loading="eager">
          ` : '<div class="hero-block__poster hero-block__poster--placeholder"></div>'}
        </div>
        <div class="hero-block__content">
          <div class="hero-block__badges">
            <span class="badge ${badgeClass}">${this.getTypeLabel(this.item.type)}</span>
            ${this.item.isLive ? '<span class="badge badge--live">CANLI</span>' : ''}
          </div>
          <h1 id="hero-title" class="hero-block__title">${this.escapeHtml(this.item.title)}</h1>
          <div class="hero-block__meta">
            ${year ? `<span>${this.escapeHtml(String(year))}</span>` : ''}
            ${rating ? `
              <span class="hero-block__rating">
                <svg class="hero-block__rating-icon" aria-hidden="true"><use href="#icon-star"></use></svg>
                <span>${Number(rating).toFixed(1)}</span>
              </span>
            ` : ''}
            ${this.item.provider ? `<span>${this.escapeHtml(this.item.provider)}</span>` : ''}
            ${genres.length ? `<span>${genres.slice(0, 3).map(g => this.escapeHtml(g)).join(' · ')}</span>` : ''}
          </div>
          ${this.item.description ? `<p class="hero-block__description">${this.escapeHtml(this.item.description)}</p>` : ''}
          <div class="hero-block__actions">
            <button class="btn btn--primary" data-play>
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-play"></use></svg>
              Oynat
            </button>
            <button class="btn btn--secondary" data-info>
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-info"></use></svg>
              Detaylar
            </button>
            <button class="btn btn--tertiary" data-library>
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-plus"></use></svg>
              Kütüphane
            </button>
            <button class="btn btn--ghost" data-share>
              <svg class="btn-icon" aria-hidden="true"><use href="#icon-share"></use></svg>
              Paylaş
            </button>
          </div>
        </div>
      </article>
    `;

    this.bindEvents();
  }

  bindEvents() {
    const id = this.item.id;
    const type = this.item.type || 'movie';

    this.container.querySelector('[data-play]')?.addEventListener('click', () => {
      router.navigate(`/${type}/${id}`);
    });

    this.container.querySelector('[data-info]')?.addEventListener('click', () => {
      // TODO: Open detail modal
    });

    this.container.querySelector('[data-library]')?.addEventListener('click', () => {
      store.showToast('success', 'Eklendi', `${this.escapeHtml(this.item.title)} kütüphaneye eklendi`);
    });

    this.container.querySelector('[data-share]')?.addEventListener('click', () => {
      this.shareItem();
    });
  }

  async shareItem() {
    const url = window.location.origin + `/${this.item.type || 'movie'}/${this.item.id}`;
    if (navigator.share) {
      try {
        await navigator.share({
          title: this.item.title,
          text: this.item.description || '',
          url,
        });
      } catch (err) {
        if (err.name !== 'AbortError') {
          this.copyToClipboard(url);
        }
      }
    } else {
      this.copyToClipboard(url);
    }
  }

  copyToClipboard(text) {
    navigator.clipboard.writeText(text).then(() => {
      store.showToast('success', 'Kopyalandı', 'Bağlantı panoya kopyalandı');
    }).catch(() => {
      store.showToast('error', 'Hata', 'Kopyalanamadı');
    });
  }

  /* ----- Public API ----- */

  setItem(item) {
    this.item = item;
    this.render();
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

export function createHeroBlock(container, options) {
  return new HeroBlock(container, options);
}