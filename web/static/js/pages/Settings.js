/* Atlas Server — Settings Page
 * Application settings: density, theme, backup, about.
 */

import { store } from '/static/js/store.js';
import { api } from '/static/js/api.js';
import { Toast } from '/static/js/components/Toast.js';
import { Modal } from '/static/js/components/Modal.js';

/* ==========================================================================
   SETTINGS PAGE CLASS
   ========================================================================== */

export class PageSettings {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
  }

  async render() {
    const state = store.getState();

    this.mount.innerHTML = `
      <div class="page is-active" id="page-settings">
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Ayarlar</h1>
          <p class="section-header__subtitle">Uygulama tercihlerini yönetin</p>
        </header>

        <section class="content-block">
          <h2 class="text-headline" style="margin-bottom: var(--space-4);">Görünüm</h2>
          <div class="settings-group" style="display: flex; flex-direction: column; gap: var(--space-4);">
            <div class="settings-item" style="display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding: var(--space-4); background: var(--surface-card); border: 1px solid var(--border-subtle); border-radius: var(--radius-md);">
              <div>
                <h3 class="text-title-md">Yoğunluk</h3>
                <p class="text-body-sm fg-muted">Arayüz öğeleri arası boşluk</p>
              </div>
              <div class="density-toggle" role="group" aria-label="Yoğunluk modu">
                <button class="density-toggle__option" role="radio" aria-checked="${state.density === 'comfortable'}" data-density="comfortable" title="Rahat">
                  <svg class="density-toggle__icon" aria-hidden="true"><use href="#icon-density"></use></svg>
                </button>
                <button class="density-toggle__option" role="radio" aria-checked="${state.density === 'compact'}" data-density="compact" title="Kompakt">
                  <svg class="density-toggle__icon" aria-hidden="true"><use href="#icon-compact"></use></svg>
                </button>
              </div>
            </div>

            <div class="settings-item" style="display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding: var(--space-4); background: var(--surface-card); border: 1px solid var(--border-subtle); border-radius: var(--radius-md);">
              <div>
                <h3 class="text-title-md">Tema</h3>
                <p class="text-body-sm fg-muted">Renk şeması tercihi</p>
              </div>
              <div style="display: flex; gap: var(--space-2);">
                <button class="btn btn--secondary btn--icon" data-theme="dark" title="Karanlık" aria-pressed="${state.theme === 'dark'}">
                  <svg class="btn-icon" aria-hidden="true"><use href="#icon-moon"></use></svg>
                </button>
                <button class="btn btn--secondary btn--icon" data-theme="light" title="Açık" aria-pressed="${state.theme === 'light'}">
                  <svg class="btn-icon" aria-hidden="true"><use href="#icon-sun"></use></svg>
                </button>
                <button class="btn btn--secondary btn--icon" data-theme="system" title="Sistem" aria-pressed="${state.theme === 'system'}">
                  <svg class="btn-icon" aria-hidden="true"><use href="#icon-monitor"></use></svg>
                </button>
              </div>
            </div>
          </div>
        </section>

        <section class="content-block" style="margin-top: var(--space-8);">
          <h2 class="text-headline" style="margin-bottom: var(--space-4);">Veri Yönetimi</h2>
          <div class="settings-group" style="display: flex; flex-direction: column; gap: var(--space-4);">
            <div class="settings-item" style="display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding: var(--space-4); background: var(--surface-card); border: 1px solid var(--border-subtle); border-radius: var(--radius-md);">
              <div>
                <h3 class="text-title-md">Yedek Al</h3>
                <p class="text-body-sm fg-muted">Ayarlarınızı ve kütüphaneyi dışa aktar</p>
              </div>
              <button class="btn btn--secondary" id="export-backup">Dışa Aktar</button>
            </div>

            <div class="settings-item" style="display: flex; align-items: center; justify-content: space-between; gap: var(--space-4); padding: var(--space-4); background: var(--surface-card); border: 1px solid var(--border-subtle); border-radius: var(--radius-md);">
              <div>
                <h3 class="text-title-md">Yedekten Geri Yükle</h3>
                <p class="text-body-sm fg-muted">Önceki bir yedeği içe aktar</p>
              </div>
              <div style="display: flex; gap: var(--space-2);">
                <input type="file" id="import-backup" accept=".json" hidden>
                <button class="btn btn--secondary" id="import-backup-btn">Dosya Seç</button>
              </div>
            </div>
          </div>
        </section>

        <section class="content-block" style="margin-top: var(--space-8);">
          <h2 class="text-headline" style="margin-bottom: var(--space-4);">Hakkında</h2>
          <div style="background: var(--surface-card); border: 1px solid var(--border-subtle); border-radius: var(--radius-md); padding: var(--space-6);">
            <div style="display: flex; align-items: center; gap: var(--space-4); margin-bottom: var(--space-4);">
              <img src="/logo.png" alt="" width="48" height="48" style="border-radius: var(--radius-md);">
              <div>
                <h3 class="text-title-lg">Atlas Server</h3>
                <p class="text-body-sm fg-muted">v0.1.34</p>
              </div>
            </div>
            <p class="text-body-md fg-muted">Kendin barındırılan medya sunucusu — Türk içerik sağlayıcıları, canlı TV, yerel medya ve radyo birleştirici.</p>
            <div style="margin-top: var(--space-4); display: flex; gap: var(--space-3); flex-wrap: wrap;">
              <a href="https://github.com/falsisdev/atlas-server" target="_blank" rel="noopener" class="btn btn--tertiary">
                <svg class="btn-icon" aria-hidden="true"><use href="#icon-github"></use></svg>
                GitHub
              </a>
              <a href="https://discord.gg/atlas" target="_blank" rel="noopener" class="btn btn--tertiary">
                <svg class="btn-icon" aria-hidden="true"><use href="#icon-discord"></use></svg>
                Discord
              </a>
            </div>
          </div>
        </section>
      </div>
    `;

    this.bindEvents();
  }

  bindEvents() {
    // Density toggle
    this.mount.querySelectorAll('[data-density]').forEach(btn => {
      btn.addEventListener('click', () => {
        store.setDensity(btn.dataset.density);
        this.mount.querySelectorAll('[data-density]').forEach(b => {
          b.setAttribute('aria-checked', b.dataset.density === store.getState().density);
        });
      });
    });

    // Theme toggle
    this.mount.querySelectorAll('[data-theme]').forEach(btn => {
      btn.addEventListener('click', () => {
        store.setTheme(btn.dataset.theme);
        this.mount.querySelectorAll('[data-theme]').forEach(b => {
          b.setAttribute('aria-pressed', b.dataset.theme === store.getState().theme);
        });
      });
    });

    // Export backup
    this.mount.querySelector('#export-backup')?.addEventListener('click', async () => {
      try {
        const blob = await api.exportBackup();
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `atlas-backup-${new Date().toISOString().slice(0, 10)}.json`;
        a.click();
        URL.revokeObjectURL(url);
        Toast.success('Yedek alındı', 'Dosya indirildi');
      } catch (err) {
        Toast.error('Hata', 'Yedek alınamadı: ' + err.message);
      }
    });

    // Import backup
    const fileInput = this.mount.querySelector('#import-backup');
    this.mount.querySelector('#import-backup-btn')?.addEventListener('click', () => fileInput?.click());
    fileInput?.addEventListener('change', async (e) => {
      const file = e.target.files[0];
      if (!file) return;
      try {
        await api.restoreBackup(file);
        Toast.success('Geri yüklendi', 'Sayfa yenileniyor...');
        setTimeout(() => location.reload(), 1500);
      } catch (err) {
        Toast.error('Hata', 'Geri yükleme başarısız: ' + err.message);
      }
      fileInput.value = '';
    });
  }

  destroy() {}
}