function initTelecomFeature() {
    if (typeof refreshLiveTelecomKPIs === 'function') refreshLiveTelecomKPIs();
}
window.initTelecomFeature = initTelecomFeature;
