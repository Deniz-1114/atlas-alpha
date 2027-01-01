/* Atlas Server — Modal Component
 * Accessible modal dialog with focus trap and animations.
 */

import { store } from '/static/js/store.js';

/* ==========================================================================
   MODAL CLASS
   ========================================================================== */

class Modal {
  constructor() {
    this.backdrop = null;
    this.modal = null;
    this.content = null;
    this.closeHandlers = [];
    this.previousActiveElement = null;
    this.focusableElements = [];
    this.firstFocusable = null;
    this.lastFocusable = null;

    this.render();
    this.bindEvents();
  }

  render() {
    // Backdrop
    this.backdrop = document.createElement('div');
    this.backdrop.className = 'modal-backdrop';
    this.backdrop.hidden = true;
    document.body.appendChild(this.backdrop);

    // Modal
    this.modal = document.createElement('div');
    this.modal.className = 'modal';
    this.modal.hidden = true;
    this.modal.setAttribute('role', 'dialog');
    this.modal.setAttribute('aria-modal', 'true');
    this.modal.innerHTML = `
      <header class="modal__header">
        <h2 class="modal__title"></h2>
        <button class="modal__close" aria-label="Kapat">
          <svg class="modal__close-icon" aria-hidden="true"><use href="#icon-x"></use></svg>
        </button>
      </header>
      <div class="modal__content"></div>
      <footer class="modal__footer"></footer>
    `;
    document.body.appendChild(this.modal);

    this.content = this.modal.querySelector('.modal__content');
    this.titleEl = this.modal.querySelector('.modal__title');
    this.footerEl = this.modal.querySelector('.modal__footer');
    this.closeBtn = this.modal.querySelector('.modal__close');
  }

  bindEvents() {
    // Close button
    this.closeBtn.addEventListener('click', () => this.close());

    // Backdrop click
    this.backdrop.addEventListener('click', (e) => {
      if (e.target === this.backdrop) this.close();
    });

    // Escape key
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape' && !this.backdrop.hidden) {
        this.close();
      }
    });

    // Focus trap
    this.modal.addEventListener('keydown', (e) => this.trapFocus(e));
  }

  trapFocus(e) {
    if (e.key !== 'Tab') return;

    this.updateFocusableElements();

    if (this.focusableElements.length === 0) return;

    if (e.shiftKey) {
      if (document.activeElement === this.firstFocusable) {
        e.preventDefault();
        this.lastFocusable?.focus();
      }
    } else {
      if (document.activeElement === this.lastFocusable) {
        e.preventDefault();
        this.firstFocusable?.focus();
      }
    }
  }

  updateFocusableElements() {
    this.focusableElements = Array.from(
      this.modal.querySelectorAll(
        'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'
      )
    ).filter(el => !el.hidden && !el.disabled && el.offsetParent !== null);

    this.firstFocusable = this.focusableElements[0];
    this.lastFocusable = this.focusableElements[this.focusableElements.length - 1];
  }

  /* ----- Public API ----- */

  /**
   * Open modal with content
   * @param {Object} options
   * @param {string} options.title - Modal title
   * @param {string|HTMLElement} options.content - HTML string or element
   * @param {Array<{label: string, variant: 'primary'|'secondary'|'destructive', handler: Function}>} options.actions - Footer actions
   * @param {Function} options.onClose - Called when modal closes
   */
  open({ title, content, actions = [], onClose = null }) {
    this.previousActiveElement = document.activeElement;

    this.titleEl.textContent = title;
    this.content.innerHTML = typeof content === 'string' ? content : '';
    if (content instanceof HTMLElement) {
      this.content.appendChild(content);
    }

    // Render actions
    this.footerEl.innerHTML = actions.map((action, i) => `
      <button class="btn btn--${action.variant || 'secondary'}" data-action="${i}">
        ${this.escapeHtml(action.label)}
      </button>
    `).join('');

    this.footerEl.querySelectorAll('[data-action]').forEach((btn, i) => {
      btn.addEventListener('click', () => {
        actions[i].handler();
        if (!actions[i].keepOpen) this.close();
      });
    });

    // Store close handler
    this.closeHandlers.push(onClose);

    // Show
    this.backdrop.hidden = false;
    this.modal.hidden = false;

    // Force reflow for animation
    requestAnimationFrame(() => {
      this.backdrop.classList.add('is-open');
      this.modal.classList.add('is-open');
      this.updateFocusableElements();
      this.firstFocusable?.focus();
    });

    // Prevent body scroll
    document.body.style.overflow = 'hidden';
  }

  close() {
    if (this.backdrop.hidden) return;

    this.backdrop.classList.remove('is-open');
    this.modal.classList.remove('is-open');

    setTimeout(() => {
      this.backdrop.hidden = true;
      this.modal.hidden = true;
      this.content.innerHTML = '';
      this.footerEl.innerHTML = '';
      document.body.style.overflow = '';

      // Call close handlers
      this.closeHandlers.forEach(h => h && h());
      this.closeHandlers = [];

      // Restore focus
      this.previousActiveElement?.focus();
      this.previousActiveElement = null;
    }, 300); // Match transition duration
  }

  /* ----- Static API ----- */

  static open(options) {
    if (!Modal.instance) {
      Modal.instance = new Modal();
    }
    Modal.instance.open(options);
  }

  static close() {
    Modal.instance?.close();
  }

  /* ----- Utils ----- */

  escapeHtml(str) {
    return String(str).replace(/[&<>"']/g, c => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[c]));
  }

  destroy() {
    this.close();
    this.backdrop?.remove();
    this.modal?.remove();
  }
}

// Singleton
Modal.instance = null;

/* ==========================================================================
   EXPORT
   ========================================================================== */

export { Modal };

export function createModal() {
  if (!Modal.instance) {
    Modal.instance = new Modal();
  }
  return Modal.instance;
}