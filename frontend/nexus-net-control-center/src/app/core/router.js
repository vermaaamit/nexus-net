/**
 * NEXUS-NET Modular Client Application Router & Component Loader
 * Architecture: True Component-Based Directory Architecture (HTML, CSS, JS per feature)
 */

class NexusRouter {
  constructor() {
    this.routes = {
      'dashboard': {
        name: 'Executive Overview',
        dir: 'dashboard',
        initFn: 'initDashboardFeature'
      },
      'catalog': {
        name: 'Platform Catalog',
        dir: 'catalog',
        initFn: 'initCatalogFeature'
      },
      'topology': {
        name: 'Topology & Digital Twin',
        dir: 'topology',
        initFn: 'initTopologyFeature'
      },
      'causal': {
        name: 'CCCI Causal Root Cause',
        dir: 'causal',
        initFn: 'initCausalFeature'
      },
      'protocol': {
        name: 'Protocol Doctor & PCAP',
        dir: 'protocol',
        initFn: 'initProtocolFeature'
      },
      'telecom': {
        name: '3GPP 5G Slicing & KPIs',
        dir: 'telecom',
        initFn: 'initTelecomFeature'
      },
      'remediation': {
        name: 'Governed Remediation',
        dir: 'remediation',
        initFn: 'initRemediationFeature'
      },
      'predictive': {
        name: 'Predictive SLA & Forecast',
        dir: 'predictive',
        initFn: 'initPredictiveFeature'
      },
      'audit': {
        name: 'Audit & Governance',
        dir: 'audit',
        initFn: 'initAuditFeature'
      }
    };

    this.currentRoute = null;
    this.viewContainer = null;
    this.templateCache = {};
    this.loadedStyles = new Set();
    this.loadedScripts = new Set();
  }

  init(containerId = 'view-container') {
    this.viewContainer = document.getElementById(containerId);
    if (!this.viewContainer) {
      console.error(`Router view container #${containerId} not found.`);
      return;
    }

    // Listen for hash changes
    window.addEventListener('hashchange', () => this.handleHashChange());

    // Initial navigation based on URL hash or default to 'dashboard'
    const initialRoute = this.getRouteFromHash() || 'dashboard';
    this.navigate(initialRoute);
  }

  getRouteFromHash() {
    const hash = window.location.hash.replace('#/', '').replace('#', '').trim();
    return this.routes[hash] ? hash : null;
  }

  async navigate(routeId) {
    if (!this.routes[routeId]) {
      console.warn(`Unknown route: ${routeId}, falling back to dashboard.`);
      routeId = 'dashboard';
    }

    const route = this.routes[routeId];
    this.currentRoute = routeId;

    // Update URL hash without re-triggering hashchange loop
    if (window.location.hash !== `#/${routeId}`) {
      window.location.hash = `#/${routeId}`;
    }

    // Update active tab buttons in header & navbar
    document.querySelectorAll('.tab-btn, .catalog-nav-btn').forEach(btn => {
      const match = btn.getAttribute('data-tab') === routeId || btn.getAttribute('data-route') === routeId;
      btn.classList.toggle('active', match);
    });

    // 1. Load component CSS
    await this.loadComponentCSS(route.dir);

    // 2. Fetch and render component HTML template
    await this.loadComponentHTML(route.dir);

    // 3. Load and initialize component JS logic
    await this.loadComponentJS(route.dir, route.initFn);

    // Update header current view label
    const viewLabel = document.getElementById('currentViewLabel');
    if (viewLabel) {
      viewLabel.innerText = route.name;
    }
  }

  handleHashChange() {
    const route = this.getRouteFromHash();
    if (route && route !== this.currentRoute) {
      this.navigate(route);
    }
  }

  async loadComponentHTML(featureDir) {
    if (!this.templateCache[featureDir]) {
      try {
        const url = `/src/app/features/${featureDir}/${featureDir}.html`;
        const res = await fetch(url);
        if (!res.ok) throw new Error(`HTTP ${res.status} loading ${url}`);
        this.templateCache[featureDir] = await res.text();
      } catch (err) {
        console.error(`Failed to load component template ${featureDir}:`, err);
        this.viewContainer.innerHTML = `<div class="panel-card error-card"><h3>Component Load Error</h3><p>Could not load ${featureDir}.html: ${err.message}</p></div>`;
        return;
      }
    }

    this.viewContainer.innerHTML = this.templateCache[featureDir];
  }

  async loadComponentCSS(featureDir) {
    const cssPath = `/src/app/features/${featureDir}/${featureDir}.css`;
    if (this.loadedStyles.has(cssPath)) return;

    return new Promise((resolve) => {
      const link = document.createElement('link');
      link.rel = 'stylesheet';
      link.href = cssPath;
      link.onload = () => {
        this.loadedStyles.add(cssPath);
        resolve();
      };
      link.onerror = () => {
        // Fallback gracefully if CSS is empty or missing
        resolve();
      };
      document.head.appendChild(link);
    });
  }

  async loadComponentJS(featureDir, initFnName) {
    const jsPath = `/src/app/features/${featureDir}/${featureDir}.js`;
    
    if (!this.loadedScripts.has(jsPath)) {
      await new Promise((resolve) => {
        const script = document.createElement('script');
        script.src = jsPath;
        script.onload = () => {
          this.loadedScripts.add(jsPath);
          resolve();
        };
        script.onerror = () => {
          console.warn(`Feature script not found: ${jsPath}`);
          resolve();
        };
        document.body.appendChild(script);
      });
    }

    // Trigger feature lifecycle init function if defined
    if (initFnName && typeof window[initFnName] === 'function') {
      try {
        window[initFnName]();
      } catch (e) {
        console.error(`Error in ${initFnName}:`, e);
      }
    }
  }
}

// Global Router Instance
window.router = new NexusRouter();
