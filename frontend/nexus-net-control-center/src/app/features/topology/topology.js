function initTopologyFeature() {
    // Topology node interaction setup
    const nodes = document.querySelectorAll('.topo-node');
    nodes.forEach(n => {
        n.onclick = () => {
            const nodeId = n.getAttribute('data-node') || 'UPF-EDGE-01';
            if (typeof inspectNodeDrawer === 'function') inspectNodeDrawer(nodeId);
        };
    });
}
window.initTopologyFeature = initTopologyFeature;
