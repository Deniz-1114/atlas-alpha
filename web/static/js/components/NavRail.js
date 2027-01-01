/* Atlas Server — Nav Rail / Bottom Nav / Drawer Component
 * Unified navigation component with three variants.
 */

import { store } from '/static/js/store.js';
import { navigate } from '/static/js/router.js';

/* ==========================================================================
   NAV ITEMS CONFIGURATION
   ========================================================================== */

const NAV_ITEMS = [
  { id: 'home', icon: 'icon-home', label: 'Ana Sayfa', shortcut: '1' },
  { id: 'movies', icon: 'icon-movie', label: 'Filmler', shortcut: '2' },
  { id: 'series', icon: 'icon-series', label: 'Diziler', shortcut: '3' },
  { id: 'anime', icon: 'icon-anime', label: 'Anime', shortcut: '4' },
  { id: 'live', icon: 'icon-live-tv', label: 'Canlı TV', shortcut: '5' },
  { id: 'library', icon: 'icon-library', label: 'Kütüphane', shortcut: '6' },
];

const DRAWER_ITEMS = [
  ...NAV_ITEMS,
  { id: 'providers', icon: 'icon-providers', label: 'Sağlayıcılar' },
  { id: 'settings', icon: 'icon-settings', label: 'Ayarlar' },
];

const BOTTOM_NAV_ITEMS = [
  { id: 'home', icon: 'icon-home', label: 'Ana Sayfa' },
  { id: 'movies', icon: 'icon-movie', label: 'Filmler' },
  { id: 'search', icon: 'icon-search', label: 'Ara', isFab: true },
  { id: 'live', icon: 'icon-live-tv', label: 'Canlı TV' },
  { id: 'library', icon: 'icon-library', label: 'Kütüphane' },
];

/* ==========================================================================
   ICON SVG HELPER
   ========================================================================== */

function getIconSvg(iconId) {
  return `<svg class="nav-rail__icon" aria-hidden="true"><use href="#${iconId}"></use></svg>`;
}

/* ==========================================================================
   NAV RAIL CLASS
   ========================================================================== */

export class NavRail {
  /**
   * @param {HTMLElement} element
   * @param {{variant?: 'rail'|'bottom'|'drawer'}} options
   */
  constructor(element, options = {}) {
    this.el = element;
    this.variant = options.variant || 'rail';
    this.items = this.variant === 'drawer' ? DRAWER_ITEMS :
                 this.variant === 'bottom' ? BOTTOM_NAV_ITEMS : NAV_ITEMS;

    this.render();
    this.bindEvents();
  }

  render() {
    if (this.variant === 'rail') {
      this.renderRail();
    } else if (this.variant === 'bottom') {
      this.renderBottomNav();
    } else if (this.variant === 'drawer') {
      this.renderDrawer();
    }
  }

  renderRail() {
    this.el.className = 'nav-rail';
    this.el.innerHTML = `
      <div class="nav-rail__brand">
        <img class="nav-rail__logo" src="/logo.png" alt="Atlas Server" loading="lazy">
      </div>
      <nav class="nav-rail__list" role="navigation" aria-label="Ana navigasyon">
        ${this.items.map(item => `
          <button
            class="nav-rail__item"
            data-nav-id="${item.id}"
            aria-label="${item.label}"
            aria-current="${item.id === 'home' ? 'page' : 'false'}"
            title="${item.label}"
          >
            ${getIconSvg(item.icon)}
            <span class="nav-rail__tooltip">${item.label}</span>
          </button>
        `).join('')}
      </nav>
      <div class="nav-rail__divider"></div>
      <div class="nav-rail__footer">
        <div class="nav-rail__version">v0.1.34</div>
        <div class="nav-rail__status" aria-label="Sunucu çevrimiçi"></div>
      </div>
    `;
  }

  renderBottomNav() {
    this.el.className = 'bottom-nav';
    this.el.innerHTML = `
      ${this.items.map((item, index) => {
        if (item.isFab) {
          return `
            <button
              class="bottom-nav__fab"
              data-nav-id="${item.id}"
              aria-label="${item.label}"
            >
              ${getIconSvg(item.icon)}
            </button>
          `;
        }
        return `
          <button
            class="bottom-nav__item"
            data-nav-id="${item.id}"
            aria-label="${item.label}"
            aria-current="${item.id === 'home' ? 'page' : 'false'}"
          >
            ${getIconSvg(item.icon)}
            <span class="bottom-nav__label">${item.label}</span>
          </button>
        `;
      }).join('')}
    `;
  }

  renderDrawer() {
    this.el.className = 'drawer';
    this.el.innerHTML = `
      <div class="drawer__header">
        <h2 class="drawer__title">Menü</h2>
        <button class="drawer__close" aria-label="Kapat">
          ${getIconSvg('icon-x')}
        </button>
      </div>
      <div class="drawer__content">
        ${this.renderDrawerSections()}
      </div>
    `;
  }

  renderDrawerSections() {
    const sections = [
      { title: 'Keşfet', items: NAV_ITEMS },
      { title: 'Yönetim', items: DRAWER_ITEMS.slice(NAV_ITEMS.length) },
    ];

    return sections.map(section => `
      <div class="drawer__section">
        <div class="drawer__section-title">${section.title}</div>
        ${section.items.map(item => `
          <button
            class="drawer__item"
            data-nav-id="${item.id}"
            aria-current="${item.id === 'home' ? 'page' : 'false'}"
          >
            ${getIconSvg(item.icon)}
            <span>${item.label}</span>
          </button>
        `).join('')}
      </div>
    `).join('');
  }

  bindEvents() {
    // Navigation clicks
    this.el.addEventListener('click', (e) => {
      const btn = e.target.closest('[data-nav-id]');
      if (!btn) return;

      const id = btn.dataset.navId;
      if (id === 'search' && this.variant === 'bottom') {
        // FAB opens search
        const searchBar = document.querySelector('.search-bar, .top-bar__search');
        if (searchBar) searchBar.focus();
        return;
      }

      this.navigateTo(id);

      // Close drawer on mobile after navigation
      if (this.variant === 'drawer') {
        store.setSidebarOpen(false);
      }
    });

    // Drawer close button
    if (this.variant === 'drawer') {
      const closeBtn = this.el.querySelector('.drawer__close');
      closeBtn?.addEventListener('click', () => store.setSidebarOpen(false));
    }
  }

  navigateTo(pageId) {
    const routes = {
      home: '/',
      movies: '/movies',
      series: '/series',
      anime: '/anime',
      live: '/live',
      library: '/library',
      providers: '/providers',
      settings: '/settings',
      search: '/search',
    };

    const path = routes[pageId] || '/';
    navigate(path);
  }

  setActive(pageId) {
    this.el.querySelectorAll('[data-nav-id]').forEach(btn => {
      const isActive = btn.dataset.navId === pageId;
      btn.setAttribute('aria-current', isActive ? 'page' : 'false');
    });
  }

  destroy() {
    this.el.innerHTML = '';
  }
}

/* ==========================================================================
   FACTORY FUNCTIONS
   ========================================================================== */

export function createNavRail(element) {
  return new NavRail(element, { variant: 'rail' });
}

export function createBottomNav(element) {
  return new NavRail(element, { variant: 'bottom' });
}

export function createDrawer(element) {
  return new NavRail(element, { variant: 'drawer' });
}