/* Atlas Server — 404 Not Found Page */

import { router } from '/static/js/router.js';

/* ==========================================================================
   NOT FOUND PAGE CLASS
   ========================================================================== */

export class NotFound {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-404">
        <div style="display: flex; min-height: 100vh; align-items: center; justify-content: center; padding: var(--space-6); text-align: center;">
          <div style="max-width: 400px;">
            <div class="text-display-xl fg-warm" style="margin-bottom: var(--space-2);">404</div>
            <h1 class="text-headline" style="margin-bottom: var(--space-3);">Sayfa Bulunamadı</h1>
            <p class="text-body-lg fg-muted" style="margin-bottom: var(--space-6);">
              Aradığınız sayfa mevcut değil veya taşınmış olabilir.
            </p>
            <div style="display: flex; gap: var(--space-3); justify-content: center; flex-wrap: wrap;">
              <button class="btn btn--primary" data-home>
                <svg class="btn-icon" aria-hidden="true"><use href="#icon-home"></use></svg>
                Ana Sayfaya Dön
              </button>
              <button class="btn btn--secondary" data-back>
                <svg class="btn-icon" aria-hidden="true"><use href="#icon-chevron-left"></use></svg>
                Geri Git
              </button>
            </div>
          </div>
        </div>
      </div>
    `;

    this.bindEvents();
  }

  bindEvents() {
    this.mount.querySelector('[data-home]')?.addEventListener('click', () => {
      router.navigate('/', true);
    });

    this.mount.querySelector('[data-back]')?.addEventListener('click', () => {
      router.back();
    });
  }

  destroy() {}
}