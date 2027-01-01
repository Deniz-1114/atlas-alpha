/* Atlas Server — Providers Page
 * Manage providers with enable/disable toggles.
 */

import { store } from '/static/js/store.js';
import { api } from '/static/js/api.js';
import { ProviderList } from '/static/js/components/ProviderList.js';
import { Modal } from '/static/js/components/Modal.js';
import { Toast } from '/static/js/components/Toast.js';

/* ==========================================================================
   PROVIDERS PAGE CLASS
   ========================================================================== */

export class PageProviders {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.providerList = null;
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-providers">
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Sağlayıcılar</h1>
          <p class="section-header__subtitle">İçerik sağlayıcılarını yönetin</p>
        </header>

        <section class="content-block" aria-labelledby="providers-list-title">
          <div id="providers-mount"></div>
        </section>
      </div>
    `;

    this.providerList = new ProviderList(this.mount.querySelector('#providers-mount'), {
      showToggle: true,
      onToggle: (id, enabled) => api.updateProvider(id, { enabled }),
    });

    await store.loadProviders();
  }

  destroy() {
    this.providerList?.destroy();
  }
}