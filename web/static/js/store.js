/* Atlas Server — Reactive Store
 * Lightweight state management with subscribe/notify pattern.
 * Persists preferences to localStorage.
 */

import api from '/static/js/api.js';

/** @typedef {Object} Provider */
/** @typedef {Object} MediaItem */
/** @typedef {Object} LiveChannel */
/** @typedef {Object} StatusInfo */

/* ==========================================================================
   STATE SHAPE
   ========================================================================== */

/** @type {Object} */
const state = {
  // Auth
  user: null,
  token: null,

  // UI preferences
  density: 'comfortable', // 'comfortable' | 'compact'
  theme: 'dark', // 'dark' | 'light' | 'system'
  sidebarOpen: false,

  // Data
  providers: /** @type {Provider[]} */ ([]),
  providersLoading: false,
  providersError: null,

  searchResults: /** @type {MediaItem[]} */ ([]),
  searchLoading: false,
  searchQuery: '',
  searchType: '',

  liveChannels: /** @type {LiveChannel[]} */ ([]),
  liveChannelsLoading: false,
  liveEPG: null,
  liveEPGLoading: false,

  library: /** @type {MediaItem[]} */ ([]),
  libraryLoading: false,

  status: /** @type {StatusInfo|null} */ (null),
  statusLoading: false,

  // Featured/hero content
  featuredMovie: null,
  trendingMovies: /** @type {MediaItem[]} */ ([]),
  popularSeries: /** @type {MediaItem[]} */ ([]),
  continueWatching: /** @type {MediaItem[]} */ ([]),

  // Toast notifications
  toasts: /** @type {Array<{id: number, type: string, title: string, message: string, action?: {label: string, handler: () => void}}>} */ ([]),
  toastId: 0,
};

/* ==========================================================================
   SUBSCRIBERS
   ========================================================================== */

/** @type {Set<Function>} */
const subscribers = new Set();

/** @param {Function} fn */
function subscribe(fn) {
  subscribers.add(fn);
  return () => subscribers.delete(fn);
}

function notify() {
  subscribers.forEach(fn => fn(state));
}

/* ==========================================================================
   PERSISTENCE
   ========================================================================== */

const STORAGE_KEY = 'atlas_ui_prefs';

function loadPrefs() {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored) {
      const prefs = JSON.parse(stored);
      state.density = prefs.density || 'comfortable';
      state.theme = prefs.theme || 'dark';
      applyDensity(state.density);
      applyTheme(state.theme);
    }
  } catch (e) {
    console.warn('Failed to load UI prefs:', e);
  }
}

function savePrefs() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({
      density: state.density,
      theme: state.theme,
    }));
  } catch (e) {
    console.warn('Failed to save UI prefs:', e);
  }
}

function applyDensity(density) {
  document.documentElement.setAttribute('data-density', density);
}

function applyTheme(theme) {
  if (theme === 'system') {
    theme = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }
  document.documentElement.setAttribute('data-theme', theme);
}

/* ==========================================================================
   ACTIONS
   ========================================================================== */

/** @param {'comfortable'|'compact'} density */
function setDensity(density) {
  state.density = density;
  applyDensity(density);
  savePrefs();
  notify();
}

function toggleDensity() {
  setDensity(state.density === 'comfortable' ? 'compact' : 'comfortable');
}

/** @param {'dark'|'light'|'system'} theme */
function setTheme(theme) {
  state.theme = theme;
  applyTheme(theme);
  savePrefs();
  notify();
}

/** @param {boolean} open */
function setSidebarOpen(open) {
  state.sidebarOpen = open;
  notify();
}

function toggleSidebar() {
  setSidebarOpen(!state.sidebarOpen);
}

/* ----- Auth ----- */

function setAuth(user, token) {
  state.user = user;
  state.token = token;
  if (token) {
    localStorage.setItem('atlas_token', token);
  } else {
    localStorage.removeItem('atlas_token');
  }
  notify();
}

function loadAuthFromStorage() {
  const token = localStorage.getItem('atlas_token');
  if (token) {
    state.token = token;
    // TODO: validate token with /auth/me
  }
}

/* ----- Providers ----- */

async function loadProviders() {
  state.providersLoading = true;
  state.providersError = null;
  notify();
  try {
    state.providers = await api.getProviders();
  } catch (err) {
    state.providersError = err.message || 'Failed to load providers';
  } finally {
    state.providersLoading = false;
    notify();
  }
}

/** @param {string} id */
async function toggleProviderEnabled(id) {
  const provider = state.providers.find(p => p.id === id);
  if (!provider) return;
  const previous = provider.enabled;
  provider.enabled = !previous;
  notify();
  try {
    await api.updateProvider(id, { enabled: provider.enabled });
  } catch (err) {
    provider.enabled = previous;
    showToast('error', 'Failed to update provider', err.message);
    notify();
  }
}

/* ----- Search ----- */

async function searchMedia(query, type = '') {
  if (!query.trim()) {
    state.searchResults = [];
    state.searchQuery = '';
    notify();
    return;
  }
  state.searchLoading = true;
  state.searchQuery = query;
  state.searchType = type;
  notify();
  try {
    const result = await api.searchMedia(query, type);
    state.searchResults = result.items || [];
  } catch (err) {
    state.searchResults = [];
    showToast('error', 'Search failed', err.message);
  } finally {
    state.searchLoading = false;
    notify();
  }
}

/* ----- Live TV ----- */

async function loadLiveChannels() {
  state.liveChannelsLoading = true;
  notify();
  try {
    state.liveChannels = await api.getLiveChannels();
  } catch (err) {
    showToast('error', 'Failed to load live channels', err.message);
  } finally {
    state.liveChannelsLoading = false;
    notify();
  }
}

async function loadLiveEPG() {
  state.liveEPGLoading = true;
  notify();
  try {
    state.liveEPG = await api.getLiveEPG();
  } catch (err) {
    console.warn('Failed to load EPG:', err);
  } finally {
    state.liveEPGLoading = false;
    notify();
  }
}

/* ----- Library ----- */

async function loadLibrary() {
  state.libraryLoading = true;
  notify();
  try {
    state.library = await api.getLibrary();
  } catch (err) {
    showToast('error', 'Failed to load library', err.message);
  } finally {
    state.libraryLoading = false;
    notify();
  }
}

/* ----- Status ----- */

async function loadStatus() {
  state.statusLoading = true;
  notify();
  try {
    state.status = await api.getStatus();
  } catch (err) {
    console.warn('Failed to load status:', err);
  } finally {
    state.statusLoading = false;
    notify();
  }
}

/* ----- Home page data ----- */

async function loadHomeData() {
  // Load featured content for home page
  try {
    const [trending, popular, continueWatching] = await Promise.allSettled([
      api.searchMedia('', 'movie').then(r => r.items?.slice(0, 8) || []),
      api.searchMedia('', 'series').then(r => r.items?.slice(0, 8) || []),
      api.getLibrary().then(r => r.slice(0, 6) || []),
    ]);

    if (trending.status === 'fulfilled') state.trendingMovies = trending.value;
    if (popular.status === 'fulfilled') state.popularSeries = popular.value;
    if (continueWatching.status === 'fulfilled') state.continueWatching = continueWatching.value;

    // Set first trending as featured
    if (state.trendingMovies.length > 0) {
      state.featuredMovie = state.trendingMovies[0];
    }
  } catch (err) {
    console.warn('Failed to load home data:', err);
  }
  notify();
}

/* ----- Toasts ----- */

/**
 * @param {'success'|'error'|'warning'|'info'} type
 * @param {string} title
 * @param {string} [message]
 * @param {{label: string, handler: () => void}} [action]
 */
function showToast(type, title, message = '', action) {
  const id = ++state.toastId;
  state.toasts.push({ id, type, title, message, action });
  notify();

  // Auto-dismiss after 5s (except errors)
  if (type !== 'error') {
    setTimeout(() => dismissToast(id), 5000);
  }
}

function dismissToast(id) {
  state.toasts = state.toasts.filter(t => t.id !== id);
  notify();
}

/* ==========================================================================
   SELECTORS (derived state)
   ========================================================================== */

function getEnabledProviders() {
  return state.providers.filter(p => p.enabled);
}

function getProviderById(id) {
  return state.providers.find(p => p.id === id);
}

function getLiveChannelById(id) {
  return state.liveChannels.find(c => c.id === id);
}

function getLibraryItemById(id) {
  return state.library.find(i => i.id === id);
}

/* ==========================================================================
   INITIALIZATION
   ========================================================================== */

function init() {
  loadPrefs();
  loadAuthFromStorage();
  // Listen for system theme changes
  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', e => {
    if (state.theme === 'system') {
      applyTheme('system');
    }
  });
}

/* ==========================================================================
   EXPORT
   ========================================================================== */

export const store = {
  // State access
  getState: () => state,
  subscribe,

  // UI prefs
  setDensity,
  toggleDensity,
  setTheme,
  setSidebarOpen,
  toggleSidebar,

  // Auth
  setAuth,
  loadAuthFromStorage,

  // Data loading
  loadProviders,
  toggleProviderEnabled,
  searchMedia,
  loadLiveChannels,
  loadLiveEPG,
  loadLibrary,
  loadStatus,
  loadHomeData,

  // Toasts
  showToast,
  dismissToast,

  // Selectors
  getEnabledProviders,
  getProviderById,
  getLiveChannelById,
  getLibraryItemById,

  // Init
  init,
};