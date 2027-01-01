/* Atlas Server — Toast Component
 * Notification system with auto-dismiss and actions.
 */

import { store } from '/static/js/store.js';

/* ==========================================================================
   TOAST CLASS
   ========================================================================== */

export class Toast {
  /**
   * @param {HTMLElement} container
   */
  constructor(container) {
    this.container = container;
    this.render();
    this.bindStore();
  }

  render() {
    this.container.className = 'toast-container';
    this.container.setAttribute('role', 'region');
    this.container.setAttribute('aria-label', 'Bildirimler');
    this.container.setAttribute('aria-live', 'polite');
    this.container.setAttribute('aria-atomic', 'true');
  }

  bindStore() {
    store.subscribe(() => this.renderToasts());
  }

  renderToasts() {
    const toasts = store.getState().toasts;
    if (toasts.length === 0) {
      this.container.innerHTML = '';
      return;
    }

    this.container.innerHTML = toasts.map(toast => this.renderToast(toast)).join('');
  }

  renderToast(toast) {
    const iconMap = {
      success: 'icon-check',
      error: 'icon-alert-circle',
      warning: 'icon-alert-circle',
      info: 'icon-info',
    };

    return `
      <div class="toast toast--${toast.type}" data-toast-id="${toast.id}" role="alert">
        <svg class="toast__icon" aria-hidden="true"><use href="#${iconMap[toast.type]}"></use></svg>
        <div class="toast__content">
          <div class="toast__title">${this.escapeHtml(toast.title)}</div>
          ${toast.message ? `<div class="toast__message">${this.escapeHtml(toast.message)}</div>` : ''}
        </div>
        ${toast.action ? `
          <button class="btn btn--tertiary toast__action" data-action>
            ${this.escapeHtml(toast.action.label)}
          </button>
        ` : ''}
        <button class="toast__close" aria-label="Kapat">
          <svg class="toast__close-icon" aria-hidden="true"><use href="#icon-x"></use></svg>
        </button>
      </div>
    `;
  }

  /* ----- Static API ----- */

  static show(type, title, message = '', action = null) {
    store.showToast(type, title, message, action);
  }

  static success(title, message = '', action = null) {
    store.showToast('success', title, message, action);
  }

  static error(title, message = '', action = null) {
    store.showToast('error', title, message, action);
  }

  static warning(title, message = '', action = null) {
    store.showToast('warning', title, message, action);
  }

  static info(title, message = '', action = null) {
    store.showToast('info', title, message, action);
  }

  static close(id) {
    store.dismissToast(id);
  }

  /* ----- Utils ----- */

  escapeHtml(str) {
    return String(str).replace(/[&<>"']/g, c => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[c]));
  }

  destroy() {
    this.container.innerHTML = '';
  }
}

/* ==========================================================================
   FACTORY
   ========================================================================== */

export function createToast(container) {
  return new Toast(container);
}