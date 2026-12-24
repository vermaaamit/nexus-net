function initRemediationFeature() {
    const authBtn = document.getElementById('btnAuthorizeAction');
    if (authBtn && typeof executeRemediationViaAPI === 'function') {
        authBtn.onclick = executeRemediationViaAPI;
    }
}
window.initRemediationFeature = initRemediationFeature;
