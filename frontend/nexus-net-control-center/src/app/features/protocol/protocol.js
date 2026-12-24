function initProtocolFeature() {
    if (typeof refreshLiveProtocolFlows === 'function') refreshLiveProtocolFlows();
    if (typeof loadMasterPlanProtocols === 'function') loadMasterPlanProtocols();
}
window.initProtocolFeature = initProtocolFeature;
