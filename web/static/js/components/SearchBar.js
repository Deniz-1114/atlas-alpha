/* Atlas Server — Search Bar Component
 * Floating search with debounced results, recent searches, provider shortcuts.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';
import { api } from '/static/js/api.js';

/* ==========================================================================
   SEARCH BAR CLASS
   ========================================================================== */

export class SearchBar {
  /**
   * @param {HTMLElement} element
   */
  constructor(element) {
    this.el = element;
    this.input = null;
    this.clearBtn = null;
    this.shortcutEl = null;
    this.resultsContainer = null;
    this.debounceTimer = null;
    this.selectedIndex = -1;
    this.recentSearches = [];

    this.render();
    this.bindEvents();
    this.loadRecentSearches();
  }

  render() {
    this.el.className = 'search-bar';
    this.el.innerHTML = `
      <svg class="search-bar__icon" aria-hidden="true"><use href="#icon-search"></use></svg>
      <input
        type="search"
        class="search-bar__input"
        placeholder="Film, dizi, anime ara... (⌘K)"
        aria-label="Medya ara"
        autocomplete="off"
        spellcheck="false"
      >
      <button class="search-bar__action search-bar__clear" aria-label="Temizle" hidden>
        <svg aria-hidden="true"><use href="#icon-x"></use></svg>
      </button>
      <span class="search-bar__shortcut">⌘K</span>
    `;

    this.input = this.el.querySelector('.search-bar__input');
    this.clearBtn = this.el.querySelector('.search-bar__clear');
    this.shortcutEl = this.el.querySelector('.search-bar__shortcut');

    // Create results dropdown
    this.resultsContainer = document.createElement('div');
    this.resultsContainer.className = 'search-results';
    this.resultsContainer.setAttribute('role', 'listbox');
    this.resultsContainer.hidden = true;
    this.el.parentNode.appendChild(this.resultsContainer);
  }

  bindEvents() {
    // Input handling
    this.input.addEventListener('input', () => this.onInput());
    this.input.addEventListener('focus', () => this.onFocus());
    this.input.addEventListener('blur', (e) => {
      // Delay to allow click on results
      setTimeout(() => this.onBlur(), 200);
    });
    this.input.addEventListener('keydown', (e) => this.onKeydown(e));

    // Clear button
    this.clearBtn.addEventListener('click', () => this.clear());

    // Click outside to close results
    document.addEventListener('click', (e) => {
      if (!this.el.contains(e.target) && !this.resultsContainer.contains(e.target)) {
        this.hideResults();
      }
    });
  }

  onInput() {
    const value = this.input.value.trim();
    this.clearBtn.hidden = !value;

    clearTimeout(this.debounceTimer);
    this.debounceTimer = setTimeout(() => {
      if (value.length >= 2) {
        this.search(value);
      } else if (value.length === 0) {
        this.showRecent();
      } else {
        this.hideResults();
      }
    }, 250);
  }

  onFocus() {
    const value = this.input.value.trim();
    if (value.length === 0) {
      this.showRecent();
    } else if (value.length >= 2) {
      this.search(value);
    }
  }

  onBlur() {
    // Handled by document click
  }

  onKeydown(e) {
    const items = this.resultsContainer.querySelectorAll('[role="option"]');

    switch (e.key) {
      case 'ArrowDown':
        e.preventDefault();
        this.selectedIndex = Math.min(this.selectedIndex + 1, items.length - 1);
        this.updateSelection(items);
        break;
      case 'ArrowUp':
        e.preventDefault();
        this.selectedIndex = Math.max(this.selectedIndex - 1, -1);
        this.updateSelection(items);
        break;
      case 'Enter':
        e.preventDefault();
        if (this.selectedIndex >= 0 && items[this.selectedIndex]) {
          items[this.selectedIndex].click();
        } else if (this.input.value.trim()) {
          this.submitSearch();
        }
        break;
      case 'Escape':
        this.hideResults();
        this.input.blur();
        break;
    }
  }

  updateSelection(items) {
    items.forEach((item, i) => {
      item.setAttribute('aria-selected', i === this.selectedIndex);
      if (i === this.selectedIndex) {
        item.scrollIntoView({ block: 'nearest' });
      }
    });
  }

  async search(query) {
    this.showLoading();

    try {
      const result = await api.searchMedia(query);
      this.showResults(result.items || [], query);
    } catch (err) {
      this.showError(err.message);
    }
  }

  showResults(items, query) {
    if (items.length === 0) {
      this.resultsContainer.innerHTML = `
        <div class="search-results__empty" role="option" aria-selected="false">
          <svg aria-hidden="true"><use href="#icon-info"></use></svg>
          <span>"${this.escapeHtml(query)}" için sonuç bulunamadı</span>
        </div>
      `;
    } else {
      this.resultsContainer.innerHTML = items.map((item, i) => `
        <button
          class="search-results__item"
          role="option"
          aria-selected="false"
          data-id="${this.escapeHtml(item.id)}"
          data-type="${this.escapeHtml(item.type)}"
          tabindex="-1"
        >
          <div class="search-results__poster">
            ${item.poster ? `<img src="${this.escapeHtml(item.poster)}" alt="" loading="lazy">` : '<div class="search-results__placeholder"></div>'}
            <span class="badge badge--${item.type}">${this.getTypeLabel(item.type)}</span>
          </div>
          <div class="search-results__info">
            <span class="search-results__title">${this.escapeHtml(item.title)}</span>
            <span class="search-results__meta">
              ${item.year ? this.escapeHtml(String(item.year)) : ''}
              ${item.provider ? `· ${this.escapeHtml(item.provider)}` : ''}
            </span>
          </div>
        </button>
      `).join('');
    }

    this.selectedIndex = -1;
    this.bindResultClicks();
    this.resultsContainer.hidden = false;
  }

  showRecent() {
    this.loadRecentSearches();
    if (this.recentSearches.length === 0) {
      this.hideResults();
      return;
    }

    this.resultsContainer.innerHTML = `
      <div class="search-results__section">
        <span class="search-results__section-title">Son aramalar</span>
        ${this.recentSearches.map(q => `
          <button
            class="search-results__recent"
            role="option"
            aria-selected="false"
            data-query="${this.escapeHtml(q)}"
            tabindex="-1"
          >
            <svg aria-hidden="true"><use href="#icon-clock"></use></svg>
            <span>${this.escapeHtml(q)}</span>
            <button class="search-results__remove" aria-label="Kaldır"><svg aria-hidden="true"><use href="#icon-x"></use></svg></button>
          </button>
        `).join('')}
      </div>
    `;

    this.bindRecentClicks();
    this.resultsContainer.hidden = false;
  }

  showLoading() {
    this.resultsContainer.innerHTML = `
      <div class="search-results__loading">
        <div class="spinner"></div>
        <span>Aranıyor...</span>
      </div>
    `;
    this.resultsContainer.hidden = false;
  }

  showError(message) {
    this.resultsContainer.innerHTML = `
      <div class="search-results__error" role="option">
        <svg aria-hidden="true"><use href="#icon-alert-circle"></use></svg>
        <span>${this.escapeHtml(message)}</span>
      </div>
    `;
    this.resultsContainer.hidden = false;
  }

  hideResults() {
    this.resultsContainer.hidden = true;
    this.selectedIndex = -1;
  }

  bindResultClicks() {
    this.resultsContainer.querySelectorAll('.search-results__item').forEach(btn => {
      btn.addEventListener('click', () => {
        const id = btn.dataset.id;
        const type = btn.dataset.type;
        this.addToRecent(this.input.value.trim());
        this.hideResults();
        this.input.value = '';
        this.clearBtn.hidden = true;

        // Navigate to detail or play
        router.navigate(`/${type}/${id}`);
      });
    });
  }

  bindRecentClicks() {
    this.resultsContainer.querySelectorAll('.search-results__recent').forEach(btn => {
      btn.addEventListener('click', (e) => {
        if (e.target.closest('.search-results__remove')) return;
        const query = btn.dataset.query;
        this.input.value = query;
        this.onInput();
        this.input.focus();
      });
    });

    this.resultsContainer.querySelectorAll('.search-results__remove').forEach(btn => {
      btn.addEventListener('click', (e) => {
        e.stopPropagation();
        const query = btn.closest('.search-results__recent').dataset.query;
        this.removeFromRecent(query);
        this.showRecent();
      });
    });
  }

  clear() {
    this.input.value = '';
    this.clearBtn.hidden = true;
    this.hideResults();
    this.input.focus();
  }

  submitSearch() {
    const query = this.input.value.trim();
    if (!query) return;

    this.addToRecent(query);
    this.hideResults();
    this.input.value = '';
    this.clearBtn.hidden = true;
    router.navigate(`/search?q=${encodeURIComponent(query)}`);
  }

  focus() {
    this.input.focus();
  }

  /* ----- Recent searches persistence ----- */

  loadRecentSearches() {
    try {
      const stored = localStorage.getItem('atlas_recent_searches');
      this.recentSearches = stored ? JSON.parse(stored) : [];
    } catch {
      this.recentSearches = [];
    }
  }

  addToRecent(query) {
    if (!query) return;
    this.recentSearches = [query, ...this.recentSearches.filter(q => q !== query)].slice(0, 8);
    this.saveRecentSearches();
  }

  removeFromRecent(query) {
    this.recentSearches = this.recentSearches.filter(q => q !== query);
    this.saveRecentSearches();
  }

  saveRecentSearches() {
    try {
      localStorage.setItem('atlas_recent_searches', JSON.stringify(this.recentSearches));
    } catch (e) {
      console.warn('Failed to save recent searches:', e);
    }
  }

  /* ----- Utils ----- */

  escapeHtml(str) {
    return str.replace(/[&<>"']/g, c => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[c]));
  }

  getTypeLabel(type) {
    const labels = { movie: 'Film', series: 'Dizi', anime: 'Anime', tv: 'TV', other: 'Diğer' };
    return labels[type] || type;
  }

  destroy() {
    this.resultsContainer?.remove();
    this.el.innerHTML = '';
  }
}