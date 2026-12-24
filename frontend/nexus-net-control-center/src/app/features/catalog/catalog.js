/**
 * NEXUS-NET Product Catalog Feature Controller
 * Architecture: Clean Component Controller with dynamic API data binding
 */

let catalogItems = [];
let currentFilter = 'all';
let selectedItem = null;

async function initCatalogFeature() {
  await loadCatalogData();
  renderCatalogGrid();
}

async function loadCatalogData() {
  catalogItems = [];

  // 1. Fetch 12 Core Engines (Part 3)
  const enginesData = await fetchAPI('/api/v1/product/modules');
  if (enginesData && enginesData.engines) {
    enginesData.engines.forEach(e => {
      catalogItems.push({
        id: e.id,
        category: 'engines',
        code: e.id,
        title: e.name,
        desc: e.purpose,
        release: `Release ${e.release}`,
        stack: e.stack,
        status: e.status,
        metric: e.throughput || e.latency || e.confidence || e.mos || 'Active',
        architecture: 'Clean Architecture (Hexagonal)',
        patents: ['INV-01', 'INV-02'],
        targetView: getTargetViewForModule(e.id)
      });
    });
  }

  // 2. Fetch Commercial Products (Part 5)
  const commData = await fetchAPI('/api/v1/product/commercial-modules');
  if (commData && commData.commercial_modules) {
    commData.commercial_modules.forEach(c => {
      catalogItems.push({
        id: c.product_code,
        category: 'commercial',
        code: c.product_code,
        title: c.title,
        desc: c.key_capability,
        release: `Release ${c.release}`,
        stack: 'Go + Python Enterprise Microservices',
        status: c.status,
        metric: c.licensing,
        architecture: 'Enterprise Modular Suite',
        patents: ['INV-04', 'INV-06'],
        targetView: getTargetViewForCommercial(c.product_code)
      });
    });
  }

  // 3. Fetch Protocols (Part 4)
  const protoData = await fetchAPI('/api/v1/protocols/coverage');
  if (protoData && protoData.osi_mapping) {
    protoData.osi_mapping.forEach((p, idx) => {
      catalogItems.push({
        id: `PROTO-L${7 - idx}`,
        category: 'protocols',
        code: p.layer.split(' ')[0],
        title: p.layer,
        desc: p.capability,
        release: 'Production Wire-Speed',
        stack: p.tech,
        status: 'OPERATIONAL',
        metric: 'Zero-Copy DPDK',
        architecture: 'Packet Dissection Engine',
        patents: ['INV-01: Cross-Layer Dissection'],
        targetView: 'protocol'
      });
    });
  }
}

function getTargetViewForModule(engineId) {
  const map = {
    'E01': 'protocol',
    'E02': 'protocol',
    'E03': 'telecom',
    'E04': 'overview',
    'E05': 'causal',
    'E06': 'telecom',
    'E07': 'predictive',
    'E08': 'topology',
    'E09': 'remediation',
    'E10': 'audit',
    'E11': 'telecom',
    'E12': 'overview'
  };
  return map[engineId] || 'overview';
}

function getTargetViewForCommercial(code) {
  const map = {
    'NEXUS-VOICE': 'protocol',
    'NEXUS-PROTOCOL': 'protocol',
    'NEXUS-MOBILITY': 'topology',
    'NEXUS-SECURE': 'audit',
    'NEXUS-TWIN': 'topology',
    'NEXUS-AUTO': 'remediation'
  };
  return map[code] || 'overview';
}

function filterCatalog(category) {
  currentFilter = category;
  document.querySelectorAll('.catalog-filter-btn').forEach(btn => {
    btn.classList.toggle('active', btn.getAttribute('data-filter') === category);
  });
  renderCatalogGrid();
}

function renderCatalogGrid() {
  const grid = document.getElementById('catalogCardGrid');
  if (!grid) return;

  const filtered = (currentFilter === 'all')
    ? catalogItems
    : catalogItems.filter(item => item.category === currentFilter);

  grid.innerHTML = filtered.map(item => `
    <div class="cat-item-card ${selectedItem && selectedItem.id === item.id ? 'selected' : ''}" onclick="selectCatalogItem('${item.id}')">
      <div>
        <div class="cat-card-header">
          <span class="cat-code-badge">${item.code}</span>
          <span class="card-chip chip-green" style="font-size:9px;">${item.status}</span>
        </div>
        <div class="cat-title">${item.title}</div>
        <p class="cat-desc">${item.desc}</p>
      </div>
      <div class="cat-footer">
        <span>${item.release}</span>
        <strong style="color:#0284c7;">${item.metric}</strong>
      </div>
    </div>
  `).join('');

  // Auto-select first item if none selected
  if (!selectedItem && filtered.length > 0) {
    selectCatalogItem(filtered[0].id);
  }
}

function selectCatalogItem(id) {
  selectedItem = catalogItems.find(item => item.id === id);
  if (!selectedItem) return;

  // Re-render selection highlight
  document.querySelectorAll('.cat-item-card').forEach(card => {
    const isThis = card.querySelector('.cat-code-badge')?.innerText === selectedItem.code;
    card.classList.toggle('selected', isThis);
  });

  // Populate Detail Drawer
  const placeholder = document.getElementById('detailPlaceholder');
  const card = document.getElementById('detailActiveCard');
  if (placeholder) placeholder.style.display = 'none';
  if (card) card.style.display = 'block';

  document.getElementById('detBadge').innerText = selectedItem.code;
  document.getElementById('detTitle').innerText = selectedItem.title;
  document.getElementById('detSub').innerText = selectedItem.release;
  document.getElementById('detStatus').innerText = selectedItem.status;
  document.getElementById('detDesc').innerText = selectedItem.desc;
  document.getElementById('detStack').innerText = selectedItem.stack;
  document.getElementById('detRelease').innerText = selectedItem.release;
  document.getElementById('detThroughput').innerText = selectedItem.metric;
  document.getElementById('detArch').innerText = selectedItem.architecture;

  const patentsBox = document.getElementById('detPatentsList');
  if (patentsBox) {
    patentsBox.innerHTML = selectedItem.patents.map(p => `
      <span class="patent-pill">${p}</span>
    `).join('');
  }
}

function navigateFromCatalog() {
  if (!selectedItem) return;
  const target = selectedItem.targetView;
  if (window.router) {
    window.router.navigate(target);
  } else {
    switchTab(target);
  }
}

// Auto-run when module is loaded
if (typeof initCatalogFeature === 'function') {
  initCatalogFeature();
}
