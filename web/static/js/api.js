/* Atlas Server — API Layer
 * Fetch wrappers with error handling, caching, and TypeScript-like JSDoc types.
 */

const API_BASE = '/api';

/**
 * @typedef {Object} ApiError
 * @property {number} status
 * @property {string} message
 * @property {any} [data]
 */

/**
 * @typedef {Object} Provider
 * @property {string} id
 * @property {string} name
 * @property {string} title
 * @property {string} category
 * @property {string} icon
 * @property {string} domain
 */

/**
 * @typedef {Object} MediaItem
 * @property {string} id
 * @property {string} title
 * @property {number} [year]
 * @property {string} type
 * @property {string} [poster]
 * @property {string} provider
 * @property {number} [tmdb_id]
 * @property {number} [rating]
 */

/**
 * @typedef {Object} LiveChannel
 * @property {string} id
 * @property {string} name
 * @property {string} group
 * @property {string} logo
 * @property {string} url
 * @property {boolean} online
 * @property {Object} [epg]
 */

/**
 * @typedef {Object} SearchResult
 * @property {MediaItem[]} items
 * @property {number} total
 * @property {number} page
 */

/**
 * @typedef {Object} StatusInfo
 * @property {string} version
 * @property {number} providers
 * @property {number} library
 * @property {number} live_channels
 * @property {Object} lan
 */

/**
 * Generic fetch with error handling
 * @param {string} path
 * @param {RequestInit} [options]
 * @returns {Promise<any>}
 */
async function fetchApi(path, options = {}) {
  const url = `${API_BASE}${path}`;
  const headers = {
    'Content-Type': 'application/json',
    ...options.headers,
  };

  const response = await fetch(url, {
    ...options,
    headers,
    credentials: 'same-origin',
  });

  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw {
      status: response.status,
      message: error.detail || error.title || response.statusText,
      data: error,
    };
  }

  // 204 No Content
  if (response.status === 204) return null;

  return response.json();
}

/* ==========================================================================
   PROVIDERS
   ========================================================================== */

/** @returns {Promise<Provider[]>} */
export async function getProviders() {
  return fetchApi('/providers');
}

/** @param {string} id @returns {Promise<Provider>} */
export async function getProvider(id) {
  return fetchApi(`/providers/${encodeURIComponent(id)}`);
}

/** @param {Partial<Provider>} data @returns {Promise<{id: string}>} */
export async function registerProvider(data) {
  return fetchApi('/providers', {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

/** @param {string} id @param {Partial<Provider>} data @returns {Promise<void>} */
export async function updateProvider(id, data) {
  return fetchApi(`/providers/${encodeURIComponent(id)}`, {
    method: 'PUT',
    body: JSON.stringify(data),
  });
}

/** @param {string} id @returns {Promise<void>} */
export async function deleteProvider(id) {
  return fetchApi(`/providers/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  });
}

/** @param {string} id @param {number} page @returns {Promise<{items: MediaItem[], total: number}>} */
export async function getProviderCatalog(id, page = 1) {
  return fetchApi(`/providers/${encodeURIComponent(id)}/catalog?page=${page}`);
}

/** @param {string} id @param {string} q @returns {Promise<SearchResult>} */
export async function searchProvider(id, q) {
  return fetchApi(`/providers/${encodeURIComponent(id)}/search?q=${encodeURIComponent(q)}`);
}

/** @param {string} id @param {string} mediaId @returns {Promise<any>} */
export async function getProviderDetails(id, mediaId) {
  return fetchApi(`/providers/${encodeURIComponent(id)}/media/${encodeURIComponent(mediaId)}`);
}

/** @param {string} id @param {string} mediaId @param {number} season @returns {Promise<any[]>} */
export async function getProviderEpisodes(id, mediaId, season) {
  return fetchApi(`/providers/${encodeURIComponent(id)}/media/${encodeURIComponent(mediaId)}/episodes?season=${season}`);
}

/** @param {string} id @param {string} streamId @returns {Promise<any>} */
export async function resolveProviderStream(id, streamId) {
  return fetchApi(`/providers/${encodeURIComponent(id)}/media/${encodeURIComponent(streamId)}/stream`);
}

/* ==========================================================================
   SEARCH & DISCOVER
   ========================================================================== */

/** @param {string} type @param {number} tmdbId @param {string} title @param {string} originalTitle @param {string} year @param {number} season @param {number} episode @returns {Promise<any[]>} */
export async function discoverSources(params) {
  const q = new URLSearchParams(params).toString();
  return fetchApi(`/sources?${q}`);
}

/** @param {string} q @param {string} type @returns {Promise<SearchResult>} */
export async function searchMedia(q, type = '') {
  const params = new URLSearchParams({ q });
  if (type) params.set('type', type);
  return fetchApi(`/search?${params.toString()}`);
}

/* ==========================================================================
   LIBRARY
   ========================================================================== */

/** @returns {Promise<any[]>} */
export async function getLibrary() {
  return fetchApi('/library');
}

/** @param {any} item @returns {Promise<any>} */
export async function addToLibrary(item) {
  return fetchApi('/library/add', {
    method: 'POST',
    body: JSON.stringify(item),
  });
}

/** @param {string} id @returns {Promise<void>} */
export async function removeFromLibrary(id) {
  return fetchApi('/library/remove', {
    method: 'POST',
    body: JSON.stringify({ id }),
  });
}

/* ==========================================================================
   LIVE TV
   ========================================================================== */

/** @returns {Promise<LiveChannel[]>} */
export async function getLiveChannels() {
  return fetchApi('/live/channels');
}

/** @param {string} id @returns {Promise<any[]>} */
export async function getLiveChannelSources(id) {
  return fetchApi(`/live/sources/${encodeURIComponent(id)}`);
}

/** @returns {Promise<any>} */
export async function getLiveEPG() {
  return fetchApi('/live/epg');
}

/** @returns {Promise<any>} */
export async function getLiveExtraSources() {
  return fetchApi('/live/extra-sources');
}

/** @param {any} data @returns {Promise<void>} */
export async function updateLiveExtraSources(data) {
  return fetchApi('/live/extra-sources', {
    method: 'PUT',
    body: JSON.stringify(data),
  });
}

/** @param {File} file @returns {Promise<any>} */
export async function uploadLiveExtraSources(file) {
  const formData = new FormData();
  formData.append('file', file);
  const response = await fetch(`${API_BASE}/live/extra-sources/upload`, {
    method: 'POST',
    body: formData,
    credentials: 'same-origin',
  });
  if (!response.ok) {
    const error = await response.json().catch(() => ({}));
    throw { status: response.status, message: error.detail || response.statusText };
  }
  return response.json();
}

/** @returns {Promise<void>} */
export async function reloadLive() {
  return fetchApi('/live/reload', { method: 'POST' });
}

/* ==========================================================================
   STATUS & HEALTH
   ========================================================================== */

/** @returns {Promise<StatusInfo>} */
export async function getStatus() {
  return fetchApi('/status');
}

/* ==========================================================================
   SETTINGS
   ========================================================================== */

/** @returns {Promise<{key: string}>} */
export async function getMovieOfTheNightKey() {
  return fetchApi('/settings/movieofthenight-key');
}

/** @param {string} key @returns {Promise<void>} */
export async function saveMovieOfTheNightKey(key) {
  return fetchApi('/settings/movieofthenight-key', {
    method: 'PUT',
    body: JSON.stringify({ key }),
  });
}

/** @returns {Promise<void>} */
export async function deleteMovieOfTheNightKey() {
  return fetchApi('/settings/movieofthenight-key', {
    method: 'DELETE',
  });
}

/* ==========================================================================
   AUTH
   ========================================================================== */

/** @param {string} username @param {string} password @returns {Promise<{token: string}>} */
export async function authLogin(username, password) {
  return fetchApi('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  });
}

/** @param {string} username @param {string} password @returns {Promise<{token: string}>} */
export async function authRegister(username, password) {
  return fetchApi('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  });
}

/** @returns {Promise<void>} */
export async function authLogout() {
  return fetchApi('/auth/logout', { method: 'POST' });
}

/** @returns {Promise<any>} */
export async function authMe() {
  return fetchApi('/auth/me');
}

/* ==========================================================================
   UI PREFS
   ========================================================================== */

/** @returns {Promise<any>} */
export async function getUIPrefs() {
  return fetchApi('/ui-prefs');
}

/** @param {any} prefs @returns {Promise<void>} */
export async function saveUIPrefs(prefs) {
  return fetchApi('/ui-prefs', {
    method: 'PUT',
    body: JSON.stringify(prefs),
  });
}

/* ==========================================================================
   BACKUP
   ========================================================================== */

/** @returns {Promise<Blob>} */
export async function exportBackup() {
  const response = await fetch(`${API_BASE}/backup`, {
    credentials: 'same-origin',
  });
  if (!response.ok) throw new Error('Backup export failed');
  return response.blob();
}

/** @param {File} file @returns {Promise<void>} */
export async function restoreBackup(file) {
  const formData = new FormData();
  formData.append('file', file);
  const response = await fetch(`${API_BASE}/backup/restore`, {
    method: 'POST',
    body: formData,
    credentials: 'same-origin',
  });
  if (!response.ok) throw new Error('Backup restore failed');
}

/* ==========================================================================
   MUSIC
   ========================================================================== */

/** @param {string} q @returns {Promise<any[]>} */
export async function searchMusic(q) {
  return fetchApi(`/music/search?q=${encodeURIComponent(q)}`);
}

/** @param {string} id @returns {Promise<any>} */
export async function resolveMusic(id) {
  return fetchApi(`/music/resolve?id=${encodeURIComponent(id)}`);
}

/** @param {string} url @returns {Promise<void>} */
export async function streamMusic(url) {
  // Returns blob for audio playback
  const response = await fetch(`${API_BASE}/music/stream?url=${encodeURIComponent(url)}`, {
    credentials: 'same-origin',
  });
  if (!response.ok) throw new Error('Music stream failed');
  return response.blob();
}

// Export all as default for convenience
export default {
  getProviders,
  getProvider,
  registerProvider,
  updateProvider,
  deleteProvider,
  getProviderCatalog,
  searchProvider,
  getProviderDetails,
  getProviderEpisodes,
  resolveProviderStream,
  discoverSources,
  searchMedia,
  getLibrary,
  addToLibrary,
  removeFromLibrary,
  getLiveChannels,
  getLiveChannelSources,
  getLiveEPG,
  getLiveExtraSources,
  updateLiveExtraSources,
  uploadLiveExtraSources,
  reloadLive,
  getStatus,
  getMovieOfTheNightKey,
  saveMovieOfTheNightKey,
  deleteMovieOfTheNightKey,
  authLogin,
  authRegister,
  authLogout,
  authMe,
  getUIPrefs,
  saveUIPrefs,
  exportBackup,
  restoreBackup,
  searchMusic,
  resolveMusic,
  streamMusic,
};