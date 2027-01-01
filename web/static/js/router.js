/* Atlas Server — Hash-based Router
 * Simple SPA routing with parameter parsing and guards.
 * Minimal test version without store dependency
 */

/** @typedef {{path: string, params: Object<string, string>, query: Object<string, string>}} RouteMatch */

/** @type {Array<{pattern: RegExp, handler: Function, guard?: Function}>} */
const routes = [];

/** @type {RouteMatch|null} */
let currentMatch = null;

/** @type {Function|null} */
let notFoundHandler = null;

/* ==========================================================================
   ROUTE REGISTRATION
   ========================================================================== */

/**
 * Convert path pattern to regex
 * @param {string} pattern - e.g., "/movies/:id"
 * @returns {RegExp}
 */
function patternToRegex(pattern) {
  const regexPattern = pattern
    .replace(/\//g, '\\/')
    .replace(/:([^/]+)/g, '(?<$1>[^/]+)')
    .replace(/\*/g, '.*');
  return new RegExp(`^${regexPattern}$`);
}

/**
 * Register a route
 * @param {string} pattern - Path pattern with :params
 * @param {Function} handler - Called with (match) => void
 * @param {Function} [guard] - Optional guard, return false to block
 */
export function route(pattern, handler, guard) {
  routes.push({
    pattern: patternToRegex(pattern),
    handler,
    guard,
  });
}

/**
 * Set 404 handler
 * @param {Function} handler
 */
export function setNotFound(handler) {
  notFoundHandler = handler;
}

/* ==========================================================================
   NAVIGATION
   ========================================================================== */

/**
 * Navigate to a path
 * @param {string} path
 * @param {boolean} [replace=false] - Replace history entry
 */
export function navigate(path, replace = false) {
  if (replace) {
    history.replaceState(null, '', `#${path}`);
  } else {
    history.pushState(null, '', `#${path}`);
  }
  handleHashChange();
}

/**
 * Go back in history
 */
export function back() {
  history.back();
}

/* ==========================================================================
   HASH CHANGE HANDLING
   ========================================================================== */

function parseHash() {
  const hash = window.location.hash.slice(1) || '/';
  const [path, queryString] = hash.split('?');
  const query = Object.fromEntries(new URLSearchParams(queryString || ''));
  return { path, query };
}

function matchRoute(path) {
  for (const route of routes) {
    const match = path.match(route.pattern);
    if (match) {
      const params = match.groups || {};
      return { route, params };
    }
  }
  return null;
}

async function handleHashChange() {
  const { path, query } = parseHash();
  const match = matchRoute(path);

  if (!match) {
    if (notFoundHandler) {
      currentMatch = { path, params: {}, query };
      await notFoundHandler(currentMatch);
    }
    return;
  }

  // Run guard if present
  if (match.route.guard) {
    const allowed = await match.route.guard(match.params, query);
    if (!allowed) return; // Guard handles navigation
  }

  currentMatch = { path, params: match.params, query };
  await match.route.handler(currentMatch);
}

/* ==========================================================================
   HELPERS
   ========================================================================== */

/** @returns {RouteMatch|null} */
export function getCurrentMatch() {
  return currentMatch;
}

/** @param {string} name @returns {string|null} */
export function getParam(name) {
  return currentMatch?.params[name] || null;
}

/** @param {string} name @returns {string|null} */
export function getQuery(name) {
  return currentMatch?.query[name] || null;
}

/** @returns {Object<string, string>} */
export function getAllParams() {
  return currentMatch?.params || {};
}

/** @returns {Object<string, string>} */
export function getAllQuery() {
  return currentMatch?.query || {};
}

/* ==========================================================================
   INITIALIZATION
   ========================================================================== */

export function initRouter() {
  window.addEventListener('hashchange', handleHashChange);
  // Handle initial load
  handleHashChange();
}

/* ==========================================================================
   ROUTE GUARDS
   ========================================================================== */

/**
 * Auth guard - redirects to login if not authenticated
 * @returns {Promise<boolean>}
 */
export async function authGuard() {
  return true;
}

/**
 * Guest guard - redirects to home if authenticated
 * @returns {Promise<boolean>}
 */
export async function guestGuard() {
  return true;
}

export const router = {
  route,
  setNotFound,
  navigate,
  back,
  getCurrentMatch,
  getParam,
  getQuery,
  getAllParams,
  getAllQuery,
  initRouter,
  authGuard,
  guestGuard,
};

export default {
  route,
  setNotFound,
  navigate,
  back,
  getCurrentMatch,
  getParam,
  getQuery,
  getAllParams,
  getAllQuery,
  initRouter,
  authGuard,
  guestGuard,
};