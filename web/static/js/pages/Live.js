/* Atlas Server — Live TV Page
 * Channel grid with groups, EPG, and source selection.
 */

import { store } from '/static/js/store.js';
import { api } from '/static/js/api.js';
import { HorizontalRail } from '/static/js/components/HorizontalRail.js';
import { SearchBar } from '/static/js/components/SearchBar.js';

/* ==========================================================================
   LIVE PAGE CLASS
   ========================================================================== */

export class PageLive {
  constructor(mount, match) {
    this.mount = mount;
    this.match = match;
    this.searchBar = null;
    this.rails = new Map();
    this.currentGroup = 'all';
  }

  async render() {
    this.mount.innerHTML = `
      <div class="page is-active" id="page-live">
        <header class="section-header" style="margin-bottom: var(--space-6);">
          <h1 class="section-header__title">Canlı TV</h1>
          <p class="section-header__subtitle">${store.getState().liveChannels.length} kanal, EPG destekli</p>
        </header>

        <div class="chips-row" id="group-chips" role="tablist" aria-label="Kanal grupları" style="margin-bottom: var(--space-6);"></div>

        <section class="content-block" aria-labelledby="live-channels-title">
          <div id="rails-mount"></div>
        </section>
      </div>
    `;

    this.renderGroupChips();
    await this.loadChannels();
  }

  renderGroupChips() {
    const channels = store.getState().liveChannels;
    const groups = [...new Set(channels.map(c => c.group || c.cleanGroup || 'Diğer').filter(Boolean))].sort();
    const allGroups = ['all', ...groups];

    const container = this.mount.querySelector('#group-chips');
    container.innerHTML = allGroups.map((g, i) => `
      <button class="chip ${i === 0 ? 'chip--active' : ''}" role="tab" data-group="${this.escapeHtml(g)}">
        ${g === 'all' ? 'Tümü' : this.escapeHtml(g)}
      </button>
    `).join('');

    container.querySelectorAll('.chip').forEach(chip => {
      chip.addEventListener('click', () => this.filterByGroup(chip.dataset.group));
    });
  }

  async loadChannels() {
    const channels = store.getState().liveChannels;
    if (channels.length === 0) {
      await store.loadLiveChannels();
    }
    this.renderRails();
  }

  renderRails() {
    const channels = store.getState().liveChannels;
    const groups = this.currentGroup === 'all'
      ? [...new Set(channels.map(c => c.group || c.cleanGroup || 'Diğer').filter(Boolean))].sort()
      : [this.currentGroup];

    const mount = this.mount.querySelector('#rails-mount');
    mount.innerHTML = '';

    groups.forEach(group => {
      const groupChannels = this.currentGroup === 'all'
        ? channels.filter(c => (c.group || c.cleanGroup || 'Diğer') === group)
        : channels;

      if (groupChannels.length === 0) return;

      const railContainer = document.createElement('div');
      railContainer.id = `rail-${group.replace(/\s+/g, '-')}`;
      mount.appendChild(railContainer);

      const rail = new HorizontalRail(railContainer, {
        title: group === 'all' ? 'Tüm Kanallar' : group,
        groups: group === 'all' ? [] : undefined,
        loadItems: () => groupChannels,
        emptyIcon: 'icon-live-tv',
        emptyTitle: 'Kanal yok',
        emptyDescription: 'Bu grupta kanal bulunamadı.',
      });

      this.rails.set(group, rail);
    });
  }

  filterByGroup(group) {
    this.currentGroup = group;
    this.mount.querySelectorAll('#group-chips .chip').forEach(chip => {
      chip.classList.toggle('chip--active', chip.dataset.group === group);
    });
    this.renderRails();
  }

  destroy() {
    this.rails.forEach(rail => rail.destroy());
    this.rails.clear();
    this.searchBar?.destroy();
  }

  escapeHtml(str) { return String(str).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
}