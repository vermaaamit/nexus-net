function initDashboardFeature() {
    if (typeof refreshLiveTelecomKPIs === 'function') refreshLiveTelecomKPIs();
    if (typeof loadMasterPlanModules === 'function') loadMasterPlanModules();
}
window.initDashboardFeature = initDashboardFeature;
