/* Atlas Server — Library Page
 * User's library with continue watching and management.
 */

import { store } from '/static/js/store.js';
import { api } from '/static/js/api.js';
import { MediaGrid } from '/static/js/components/MediaGrid.js';
import { HorizontalRail } from '/static/js/components/HorizontalRail.js';

/* ==========================================================================
   LIBRARY PAGE CLASS
   ========================================================================== */

export class PageLibrary {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.continueRail = null;
    this.moviesGrid = null;
    this.seriesGrid = null;
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-library">
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Kütüphanem</h1>
          <p class="section-header__subtitle">${store.getState().library.length} öğe</p>
        </header>

        <!-- Continue Watching -->
        <section class="content-block" aria-labelledby="continue-title">
          <div id="continue-mount"></div>
        </section>

        <!-- Movies -->
        <section class="content-block" aria-labelledby="movies-title">
          <div id="movies-mount"></div>
        </section>

        <!-- Series -->
        <section class="content-block" aria-labelledby="series-title">
          <div id="series-mount"></div>
        </section>
      </div>
    `;

    this.continueRail = new HorizontalRail(this.mount.querySelector('#continue-mount'), {
      title: 'Devam Et',
      subtitle: 'Kaldığın yerden devam et',
      loadItems: () => store.getState().continueWatching,
      emptyIcon: 'icon-clock',
      emptyTitle: 'İzleme geçmişi boş',
      emptyDescription: 'Henüz hiçbir şey izlemediniz.',
    });

    this.moviesGrid = new MediaGrid(this.mount.querySelector('#movies-mount'), {
      title: 'Filmler',
      subtitle: 'Kütüphanenizdeki filmler',
      loadItems: () => store.getState().library.filter(i => i.type === 'movie' || i.media_type === 'movie'),
      emptyState: {
        icon: 'icon-movie',
        title: 'Film yok',
        description: 'Kütüphaneye film ekleyin.',
      },
    });

    this.seriesGrid = new MediaGrid(this.mount.querySelector('#series-mount'), {
      title: 'Diziler',
      subtitle: 'Kütüphanenizdeki diziler',
      loadItems: () => store.getState().library.filter(i => i.type === 'series' || i.media_type === 'series'),
      emptyState: {
        icon: 'icon-series',
        title: 'Dizi yok',
        description: 'Kütüphaneye dizi ekleyin.',
      },
    });

    await this.loadLibrary();
  }

  async loadLibrary() {
    await store.loadLibrary();
    this.refresh();
  }

  refresh() {
    this.continueRail?.refresh();
    this.moviesGrid?.refresh();
    this.seriesGrid?.refresh();

    // Update subtitle
    const subtitle = this.mount.querySelector('.section-header__subtitle');
    if (subtitle) {
      subtitle.textContent = `${store.getState().library.length} öğe`;
    }
  }

  destroy() {
    this.continueRail?.destroy();
    this.moviesGrid?.destroy();
    this.seriesGrid?.destroy();
  }
}