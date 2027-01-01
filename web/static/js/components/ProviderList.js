/* Atlas Server — Provider List Component
 * Table-like list with status, categories, and toggle actions.
 */

import { store } from '/static/js/store.js';
import { api } from '/static/js/api.js';

/* ==========================================================================
   PROVIDER LIST CLASS
   ========================================================================== */

export class ProviderList {
  /**
   * @param {HTMLElement} container
   * @param {Object} options
   * @param {boolean} options.showToggle - Show enable/disable toggle
   * @param {Function} options.onToggle - Custom toggle handler
   */
  constructor(container, options = {}) {
    this.container = container;
    this.options = {
      showToggle: true,
      onToggle: null,
      ...options,
    };

    this.providers = [];
    this.loading = false;
    this.tableEl = null;

    this.render();
    this.load();
  }

  render() {
    this.container.innerHTML = `
      <section class="content-block" aria-labelledby="providers-title">
        <header class="section-header">
          <h2 id="providers-title" class="section-header__title">Sağlayıcılar</h2>
          <p class="section-header__subtitle">Yüklü sağlayıcıları yönetin</p>
        </header>
        <div class="provider-list-wrapper">
          <div class="provider-list-skeleton" aria-hidden="true"></div>
          <div class="provider-list-error" hidden></div>
          <table class="provider-list" role="grid" aria-label="Sağlayıcı listesi">
            <thead>
              <tr>
                <th scope="col">Sağlayıcı</th>
                <th scope="col">Kategoriler</th>
                <th scope="col">Durum</th>
                ${this.options.showToggle ? '<th scope="col"><span class="sr-only">Eylemler</span></th>' : ''}
              </tr>
            </thead>
            <tbody></tbody>
          </table>
          <div class="provider-list-empty" hidden></div>
        </div>
      </section>
    `;

    this.tableEl = this.container.querySelector('.provider-list tbody');
    this.skeletonEl = this.container.querySelector('.provider-list-skeleton');
    this.errorEl = this.container.querySelector('.provider-list-error');
    this.emptyEl = this.container.querySelector('.provider-list-empty');
  }

  async load() {
    if (this.loading) return;
    this.loading = true;
    this.showSkeleton();

    try {
      this.providers = await store.getState().providers.length > 0
        ? store.getState().providers
        : await api.getProviders();
      this.renderRows();
    } catch (err) {
      this.showError(err.message);
    } finally {
      this.loading = false;
    }
  }

  showSkeleton() {
    this.skeletonEl.hidden = false;
    this.tableEl.parentElement.hidden = true;
    this.errorEl.hidden = true;
    this.emptyEl.hidden = true;

    this.skeletonEl.innerHTML = Array(8).fill(0).map(() => `
      <div class="skeleton provider-row-skeleton">
        <div class="skeleton" style="width: 40px; height: 40px; border-radius: var(--radius-sm);"></div>
        <div class="skeleton" style="width: 200px; height: 20px; border-radius: var(--radius-xs);"></div>
        <div class="skeleton" style="width: 150px; height: 20px; border-radius: var(--radius-xs);"></div>
        <div class="skeleton" style="width: 80px; height: 28px; border-radius: var(--radius-full);"></div>
      </div>
    `).join('');
  }

  showError(message) {
    this.skeletonEl.hidden = true;
    this.tableEl.parentElement.hidden = true;
    this.emptyEl.hidden = true;
    this.errorEl.hidden = false;
    this.errorEl.innerHTML = `
      <div class="empty-state">
        <svg class="empty-state__icon" aria-hidden="true"><use href="#icon-alert-circle"></use></svg>
        <h3 class="empty-state__title">Yüklenemedi</h3>
        <p class="empty-state__description">${this.escapeHtml(message)}</p>
        <button class="btn btn--primary empty-state__action" data-retry>Tekrar Dene</button>
      </div>
    `;
    this.errorEl.querySelector('[data-retry]')?.addEventListener('click', () => this.load());
  }

  renderRows() {
    this.skeletonEl.hidden = true;
    this.errorEl.hidden = true;

    if (this.providers.length === 0) {
      this.tableEl.parentElement.hidden = true;
      this.emptyEl.hidden = false;
      this.emptyEl.innerHTML = `
        <div class="empty-state">
          <svg class="empty-state__icon" aria-hidden="true"><use href="#icon-providers"></use></svg>
          <h3 class="empty-state__title">Sağlayıcı yok</h3>
          <p class="empty-state__description">Henüz hiç sağlayıcı eklenmemiş.</p>
          <button class="btn btn--primary empty-state__action" data-add>Sağlayıcı Ekle</button>
        </div>
      `;
      this.emptyEl.querySelector('[data-add]')?.addEventListener('click', () => {
        // TODO: Open add provider modal
      });
      return;
    }

    this.tableEl.parentElement.hidden = false;
    this.emptyEl.hidden = true;
    this.tableEl.innerHTML = this.providers.map(p => this.renderRow(p)).join('');
    this.bindRowEvents();
  }

  renderRow(provider) {
    const enabled = provider.enabled !== false;
    const categories = provider.categories || [];
    const iconUrl = provider.icon ? `https://www.google.com/s2/favicons?domain=${encodeURIComponent(provider.domain || provider.icon)}&sz=32` : '';

    return `
      <tr class="provider-row" data-id="${this.escapeHtml(provider.id)}">
        <td class="provider-row__icon-cell">
          <div class="provider-row__icon">
            ${iconUrl ? `<img class="provider-row__icon-img" src="${this.escapeHtml(iconUrl)}" alt="" loading="lazy">` : '<svg aria-hidden="true"><use href="#icon-server"></use></svg>'}
          </div>
        </td>
        <td class="provider-row__info">
          <div class="provider-row__name">${this.escapeHtml(provider.name || provider.title || provider.id)}</div>
          <div class="provider-row__categories">
            ${categories.map(c => `<span class="provider-row__category">${this.escapeHtml(c)}</span>`).join('')}
          </div>
        </td>
        <td class="provider-row__status">
          <span class="status-dot ${enabled ? 'status-dot--online' : 'status-dot--offline'}" aria-label="${enabled ? 'Etkin' : 'Devre dışı'}"></span>
          <span>${enabled ? 'Etkin' : 'Devre dışı'}</span>
        </td>
        ${this.options.showToggle ? `
          <td class="provider-row__actions">
            <label class="toggle" data-toggle>
              <input type="checkbox" class="toggle__input" ${enabled ? 'checked' : ''} aria-label="${provider.name} sağlayıcısını ${enabled ? 'devre dışı bırak' : 'etkinleştir'}">
              <span class="toggle__track"><span class="toggle__thumb"></span></span>
            </label>
          </td>
        ` : ''}
      </tr>
    `;
  }

  bindRowEvents() {
    if (!this.options.showToggle) return;

    this.tableEl.querySelectorAll('[data-toggle]').forEach(label => {
      const row = label.closest('.provider-row');
      const input = label.querySelector('.toggle__input');
      const providerId = row.dataset.id;

      label.addEventListener('click', async (e) => {
        // Prevent double toggling from label + input
        if (e.target === input) return;

        const provider = this.providers.find(p => p.id === providerId);
        if (!provider) return;

        const newEnabled = !input.checked;
        input.checked = newEnabled;
        input.setAttribute('aria-label', `${provider.name} sağlayıcısını ${newEnabled ? 'devre dışı bırak' : 'etkinleştir'}`);

        // Optimistic update
        row.querySelector('.status-dot').classList.toggle('status-dot--online', newEnabled);
        row.querySelector('.status-dot').classList.toggle('status-dot--offline', !newEnabled);
        row.querySelector('.provider-row__status span').textContent = newEnabled ? 'Etkin' : 'Devre dışı';

        try {
          if (this.options.onToggle) {
            await this.options.onToggle(providerId, newEnabled);
          } else {
            await api.updateProvider(providerId, { enabled: newEnabled });
          }
          // Update store
          const stateProvider = store.getProviderById(providerId);
          if (stateProvider) {
            stateProvider.enabled = newEnabled;
          }
        } catch (err) {
          // Revert on error
          input.checked = !newEnabled;
          row.querySelector('.status-dot').classList.toggle('status-dot--online', !newEnabled);
          row.querySelector('.status-dot').classList.toggle('status-dot--offline', newEnabled);
          row.querySelector('.provider-row__status span').textContent = newEnabled ? 'Devre dışı' : 'Etkin';
          store.showToast('error', 'Hata', `Sağlayıcı güncellenemedi: ${err.message}`);
        }
      });
    });
  }

  /* ----- Public API ----- */

  refresh() {
    this.load();
  }

  setProviders(providers) {
    this.providers = providers;
    this.renderRows();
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
}

/* ==========================================================================
   FACTORY
   ========================================================================== */

export function createProviderList(container, options) {
  return new ProviderList(container, options);
}