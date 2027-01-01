/* Atlas Server — Main Application Bootstrap
 * Main entry point with all imports at top level
 */

import api from '/static/js/api.js?v=21?v=21';
import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';
import { NavRail } from '/static/js/components/NavRail.js';
import { SearchBar } from '/static/js/components/SearchBar.js';
import { MediaGrid } from '/static/js/components/MediaGrid.js';
import { HorizontalRail } from '/static/js/components/HorizontalRail.js';
import { HeroBlock } from '/static/js/components/HeroBlock.js';
import { ProviderList } from '/static/js/components/ProviderList.js';
import { Toast } from '/static/js/components/Toast.js';
import { Modal } from '/static/js/components/Modal.js';
import { PageHome } from '/static/js/pages/Home.js';
import { PageMovies } from '/static/js/pages/Movies.js';
import { PageSeries } from '/static/js/pages/Series.js';
import { PageAnime } from '/static/js/pages/Anime.js';
import { PageLive } from '/static/js/pages/Live.js';
import { PageLibrary } from '/static/js/pages/Library.js';
import { PageProviders } from '/static/js/pages/Providers.js';
import { PageSettings } from '/static/js/pages/Settings.js';
import { PageSearch } from '/static/js/pages/Search.js';
import { PageLogin } from '/static/js/pages/Login.js';
import { NotFound } from '/static/js/pages/NotFound.js';

// Icons sprite injection
const ICONS_URL = '/static/icons/inline.svg';

async function injectIcons() {
  try {
    const response = await fetch(ICONS_URL);
    const svgText = await response.text();
    const container = document.createElement('div');
    container.style.display = 'none';
    container.innerHTML = svgText;
    document.body.prepend(container);
  } catch (err) {
    console.warn('Failed to inject icons:', err);
  }
}

// Global components
let navRail = null;
let bottomNav = null;
let searchBar = null;
let toastContainer = null;
let modal = null;
let drawer = null;

// Page rendering
const pageComponents = {
  home: PageHome,
  movies: PageMovies,
  series: PageSeries,
  anime: PageAnime,
  live: PageLive,
  library: PageLibrary,
  providers: PageProviders,
  settings: PageSettings,
  search: PageSearch,
  login: PageLogin,
};

let currentPageInstance = null;
let currentPageName = null;

async function renderPage(match) {
  const pageName = match.params.page || 'home';

  if (currentPageInstance && typeof currentPageInstance.destroy === 'function') {
    currentPageInstance.destroy();
  }

  const PageComponent = pageComponents[pageName] || NotFound;
  currentPageName = pageName;
  updateNavActive(pageName);

  const mainContent = document.querySelector('.main-content');
  if (!mainContent) return;

  mainContent.innerHTML = '<div id="page-mount"></div>';
  const mount = document.getElementById('page-mount');

  currentPageInstance = new PageComponent(mount, match);
  await currentPageInstance.render();
}

function updateNavActive(pageName) {
  if (navRail) navRail.setActive(pageName);
  if (bottomNav) bottomNav.setActive(pageName);
  if (drawer) drawer.setActive(pageName);
}

function setupRoutes() {
  router.route('/', () => renderPage({ params: { page: 'home' }, query: {} }));
  router.route('/movies', () => renderPage({ params: { page: 'movies' }, query: {} }));
  router.route('/series', () => renderPage({ params: { page: 'series' }, query: {} }));
  router.route('/anime', () => renderPage({ params: { page: 'anime' }, query: {} }));
  router.route('/live', () => renderPage({ params: { page: 'live' }, query: {} }));
  router.route('/library', () => renderPage({ params: { page: 'library' }, query: {} }));
  router.route('/search', (match) => renderPage({ params: { page: 'search' }, query: match.query }));

  router.route('/login', (match) => renderPage(match), router.guestGuard);
  router.route('/register', (match) => renderPage(match), router.guestGuard);

  router.route('/providers', (match) => renderPage(match), router.authGuard);
  router.route('/settings', (match) => renderPage(match), router.authGuard);

  router.setNotFound((match) => renderPage({ params: { page: '404' }, query: match.query }));
}

function setupGlobalListeners() {
  document.addEventListener('keydown', (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
      e.preventDefault();
      searchBar?.focus();
    }
    if (e.key === 'Escape') {
      store.setSidebarOpen(false);
      Modal.close();
    }
    if ((e.metaKey || e.ctrlKey) && e.key === 'd') {
      e.preventDefault();
      store.toggleDensity();
    }
  });

  document.addEventListener('click', (e) => {
    if (store.getState().sidebarOpen) {
      const drawerEl = document.querySelector('.drawer');
      const backdropEl = document.querySelector('.drawer-backdrop');
      if (drawerEl && !drawerEl.contains(e.target) && backdropEl && !backdropEl.contains(e.target)) {
        store.setSidebarOpen(false);
      }
    }
  });

  document.addEventListener('click', (e) => {
    const toastEl = e.target.closest('.toast');
    if (toastEl) {
      const id = parseInt(toastEl.dataset.toastId, 10);
      if (e.target.closest('.toast__close')) {
        store.dismissToast(id);
      } else if (e.target.closest('.toast__action')) {
        const toast = store.getState().toasts.find(t => t.id === id);
        if (toast?.action) {
          toast.action.handler();
          store.dismissToast(id);
        }
      }
    }
  });
}

function syncUIState() {
  const state = store.getState();
  document.documentElement.setAttribute('data-density', state.density);

  const drawerEl = document.querySelector('.drawer');
  const backdropEl = document.querySelector('.drawer-backdrop');
  if (drawerEl && backdropEl) {
    if (state.sidebarOpen) {
      drawerEl.classList.add('is-open');
      backdropEl.classList.add('is-open');
    } else {
      drawerEl.classList.remove('is-open');
      backdropEl.classList.remove('is-open');
    }
  }
}

function initComponents() {
  const navRailEl = document.querySelector('.nav-rail');
  if (navRailEl) navRail = new NavRail(navRailEl);

  const bottomNavEl = document.querySelector('.bottom-nav');
  if (bottomNavEl) bottomNav = new NavRail(bottomNavEl, { variant: 'bottom' });

  const searchBarEl = document.querySelector('.search-bar');
  if (searchBarEl) searchBar = new SearchBar(searchBarEl);

  const toastContainerEl = document.querySelector('.toast-container');
  if (toastContainerEl) toastContainer = new Toast(toastContainerEl);

  modal = new Modal();

  const drawerEl = document.querySelector('.drawer');
  if (drawerEl) drawer = new NavRail(drawerEl, { variant: 'drawer' });

  store.subscribe(syncUIState);
}

async function loadInitialData() {
  await Promise.allSettled([
    store.loadProviders(),
    store.loadLiveChannels(),
    store.loadLiveEPG(),
    store.loadLibrary(),
    store.loadStatus(),
    store.loadHomeData(),
  ]);
}

async function init() {
  await injectIcons();

  router.initRouter();
  setupRoutes();

  initComponents();
  setupGlobalListeners();

  await loadInitialData();

  document.documentElement.classList.add('app-ready');
  console.log('Atlas Server UI initialized');
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', init);
} else {
  init();
}

window.__ATLAS__ = { store, router, api };