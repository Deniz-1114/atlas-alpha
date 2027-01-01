/* Atlas Server — Home Page
 * Featured hero, trending movies, live TV now, continue watching.
 */

import { store } from '/static/js/store.js';
import { router } from '/static/js/router.js';
import { api } from '/static/js/api.js';
import { HeroBlock } from '/static/js/components/HeroBlock.js';
import { MediaGrid } from '/static/js/components/MediaGrid.js';
import { HorizontalRail } from '/static/js/components/HorizontalRail.js';

/* ==========================================================================
   HOME PAGE CLASS
   ========================================================================== */

export class PageHome {
  /**
   * @param {HTMLElement} mount
   * @param {Object} match
   */
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;

    this.hero = null;
    this.trendingGrid = null;
    this.liveRail = null;
    this.continueRail = null;
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-home">
        <!-- Hero Section -->
        <section class="content-block" aria-labelledby="hero-title">
          <div id="hero-mount"></div>
        </section>

        <!-- Trending Movies -->
        <section class="content-block" aria-labelledby="trending-title">
          <div id="trending-mount"></div>
        </section>

        <!-- Live TV Now -->
        <section class="content-block" aria-labelledby="live-title">
          <div id="live-mount"></div>
        </section>

        <!-- Continue Watching -->
        <section class="content-block" aria-labelledby="continue-title">
          <div id="continue-mount"></div>
        </section>
      </div>
    `;

    // Initialize components
    this.hero = new HeroBlock(this.mount.querySelector('#hero-mount'), {
      item: store.getState().featuredMovie,
    });

    this.trendingGrid = new MediaGrid(this.mount.querySelector('#trending-mount'), {
      title: 'Popüler Filmler',
      subtitle: 'Bu hafta en çok izlenenler',
      viewAllHref: '#/movies',
      horizontal: false,
      loadItems: () => store.getState().trendingMovies,
      emptyState: {
        icon: 'icon-movie',
        title: 'Film bulunamadı',
        description: 'Popüler filmler yüklenemedi.',
      },
    });

    this.liveRail = new HorizontalRail(this.mount.querySelector('#live-mount'), {
      title: 'Canlı TV - Şu An Yayında',
      subtitle: 'En popüler kanallar',
      viewAllHref: '#/live',
      groups: [
        { label: 'Hepsi', loadItems: () => store.getState().liveChannels },
        { label: 'Haber', loadItems: () => store.getState().liveChannels.filter(c => c.group?.includes('HABER')) },
        { label: 'Spor', loadItems: () => store.getState().liveChannels.filter(c => c.group?.includes('SPOR')) },
        { label: 'Müzik', loadItems: () => store.getState().liveChannels.filter(c => c.group?.includes('MÜZİK')) },
      ],
      emptyIcon: 'icon-live-tv',
      emptyTitle: 'Kanal yok',
      emptyDescription: 'Canlı TV kanalları yüklenemedi.',
    });

    this.continueRail = new HorizontalRail(this.mount.querySelector('#continue-mount'), {
      title: 'Devam Et',
      subtitle: 'Kaldığın yerden devam et',
      groups: [
        { label: 'Filmler', loadItems: () => store.getState().continueWatching.filter(i => i.type === 'movie') },
        { label: 'Diziler', loadItems: () => store.getState().continueWatching.filter(i => i.type === 'series') },
      ],
      emptyIcon: 'icon-clock',
      emptyTitle: 'İzleme geçmişi boş',
      emptyDescription: 'Henüz hiçbir şey izlemediniz.',
    });

    // Load data if empty
    await this.ensureDataLoaded();
  }

  async ensureDataLoaded() {
    const state = store.getState();

    // Load providers if empty
    if (state.providers.length === 0) {
      await store.loadProviders();
    }

    // Load live channels if empty
    if (state.liveChannels.length === 0) {
      await store.loadLiveChannels();
    }

    // Load home data (trending, continue watching)
    if (state.trendingMovies.length === 0 && state.continueWatching.length === 0) {
      await store.loadHomeData();
    }

    // Refresh components with loaded data
    this.refreshComponents();
  }

  refreshComponents() {
    const state = store.getState();

    // Update hero
    if (state.featuredMovie && this.hero) {
      this.hero.setItem(state.featuredMovie);
    }

    // Update grids
    this.trendingGrid?.setItems(state.trendingMovies);
    this.continueRail?.refresh();
  }

  destroy() {
    this.hero?.destroy();
    this.trendingGrid?.destroy();
    this.liveRail?.destroy();
    this.continueRail?.destroy();
  }
}