/* Atlas Server — Login / Register Page
 * Authentication forms with validation.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';
import { api } from '/static/js/api.js';
import { Toast } from '/static/js/components/Toast.js';

/* ==========================================================================
   LOGIN PAGE CLASS
   ========================================================================== */

export class PageLogin {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.mode = match.params.mode || 'login'; // 'login' | 'register'
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-auth">
        <div class="auth-container" style="display: flex; min-height: 100vh; align-items: center; justify-content: center; padding: var(--space-6);">
          <div class="auth-card" style="width: 100%; max-width: 420px; background: var(--surface-card); border: 1px solid var(--border-subtle); border-radius: var(--radius-xl); padding: var(--space-8); box-shadow: var(--shadow-3);">
            <!-- Logo -->
            <div style="text-align: center; margin-bottom: var(--space-6);">
              <img src="/logo.png" alt="Atlas Server" width="64" height="64" style="border-radius: var(--radius-lg); margin-bottom: var(--space-3);">
              <h1 class="text-headline" style="margin-bottom: var(--space-1);">${this.mode === 'login' ? 'Giriş Yap' : 'Kayıt Ol'}</h1>
              <p class="text-body-md fg-muted">${this.mode === 'login' ? 'Hesabınıza giriş yapın' : 'Yeni hesap oluşturun'}</p>
            </div>

            <!-- Form -->
            <form id="auth-form" novalidate>
              ${this.mode === 'register' ? `
                <div class="form-field" style="margin-bottom: var(--space-4);">
                  <label class="form-field__label" for="username">Kullanıcı Adı</label>
                  <input type="text" class="form-field__input" id="username" name="username" required autocomplete="username" minlength="3" maxlength="30" placeholder="kullaniciadi">
                </div>
              ` : ''}

              <div class="form-field" style="margin-bottom: var(--space-4);">
                <label class="form-field__label" for="email">E-posta</label>
                <input type="email" class="form-field__input" id="email" name="email" required autocomplete="email" placeholder="ornek@email.com">
              </div>

              <div class="form-field" style="margin-bottom: var(--space-4);">
                <label class="form-field__label" for="password">Şifre</label>
                <div style="position: relative;">
                  <input type="password" class="form-field__input" id="password" name="password" required autocomplete="${this.mode === 'login' ? 'current-password' : 'new-password'}" minlength="6" placeholder="••••••••" style="padding-right: 48px;">
                  <button type="button" class="btn btn--ghost btn--icon" id="toggle-password" aria-label="Şifreyi göster/gizle" style="position: absolute; right: 8px; top: 50%; transform: translateY(-50%);">
                    <svg class="btn-icon" aria-hidden="true"><use href="#icon-eye"></use></svg>
                  </button>
                </div>
              </div>

              ${this.mode === 'register' ? `
                <div class="form-field" style="margin-bottom: var(--space-4);">
                  <label class="form-field__label" for="confirm-password">Şifre Tekrar</label>
                  <input type="password" class="form-field__input" id="confirm-password" name="confirmPassword" required autocomplete="new-password" minlength="6" placeholder="••••••••">
                </div>
              ` : ''}

              <button type="submit" class="btn btn--primary" style="width: 100%; margin-top: var(--space-2);">
                <span class="btn-text">${this.mode === 'login' ? 'Giriş Yap' : 'Kayıt Ol'}</span>
                <span class="btn-loading" hidden><div class="spinner spinner--sm"></div> İşleniyor...</span>
              </button>
            </form>

            <!-- Switch Mode -->
            <p class="text-body-sm fg-muted" style="text-align: center; margin-top: var(--space-5);">
              ${this.mode === 'login' ? 'Hesabınız yok mu?' : 'Zaten hesabınız var mı?'}
              <button type="button" class="btn btn--ghost" id="switch-mode" style="margin-left: var(--space-1);">
                ${this.mode === 'login' ? 'Kayıt Ol' : 'Giriş Yap'}
              </button>
            </p>

            <!-- Demo Credentials Hint -->
            <details style="margin-top: var(--space-4);">
              <summary class="text-caption fg-subtle" style="cursor: pointer;">Demo bilgileri</summary>
              <div class="text-body-sm fg-muted" style="margin-top: var(--space-2); font-family: var(--font-mono);">
                Kullanıcı: <code>demo</code><br>
                Şifre: <code>demo123</code>
              </div>
            </details>
          </div>
        </div>
      </div>
    `;

    this.bindEvents();
  }

  bindEvents() {
    const form = this.mount.querySelector('#auth-form');
    const togglePassword = this.mount.querySelector('#toggle-password');
    const passwordInput = this.mount.querySelector('#password');
    const switchMode = this.mount.querySelector('#switch-mode');

    // Toggle password visibility
    togglePassword?.addEventListener('click', () => {
      const isPassword = passwordInput.type === 'password';
      passwordInput.type = isPassword ? 'text' : 'password';
      togglePassword.innerHTML = isPassword
        ? '<svg class="btn-icon" aria-hidden="true"><use href="#icon-eye-off"></use></svg>'
        : '<svg class="btn-icon" aria-hidden="true"><use href="#icon-eye"></use></svg>';
    });

    // Switch mode
    switchMode?.addEventListener('click', () => {
      this.mode = this.mode === 'login' ? 'register' : 'login';
      router.navigate(`/${this.mode}`, true);
    });

    // Form submit
    form?.addEventListener('submit', async (e) => {
      e.preventDefault();
      await this.handleSubmit(form);
    });
  }

  async handleSubmit(form) {
    const submitBtn = form.querySelector('button[type="submit"]');
    const btnText = submitBtn.querySelector('.btn-text');
    const btnLoading = submitBtn.querySelector('.btn-loading');

    const formData = new FormData(form);
    const username = formData.get('username');
    const email = formData.get('email');
    const password = formData.get('password');
    const confirmPassword = formData.get('confirmPassword');

    // Validation
    if (this.mode === 'register') {
      if (!username || username.length < 3) {
        Toast.error('Hata', 'Kullanıcı adı en az 3 karakter olmalı');
        return;
      }
      if (password !== confirmPassword) {
        Toast.error('Hata', 'Şifreler eşleşmiyor');
        return;
      }
    }

    // Loading state
    submitBtn.disabled = true;
    btnText.hidden = true;
    btnLoading.hidden = false;

    try {
      if (this.mode === 'login') {
        const result = await api.authLogin(email, password);
        store.setAuth({ email }, result.token);
        Toast.success('Hoş geldiniz', 'Başarıyla giriş yapıldı');
      } else {
        const result = await api.authRegister(username, email, password);
        store.setAuth({ email, username }, result.token);
        Toast.success('Hoş geldiniz', 'Hesap oluşturuldu');
      }

      // Redirect to home
      setTimeout(() => router.navigate('/', true), 500);
    } catch (err) {
      Toast.error('Hata', err.message || 'İşlem başarısız');
    } finally {
      submitBtn.disabled = false;
      btnText.hidden = false;
      btnLoading.hidden = true;
    }
  }

  destroy() {}
}