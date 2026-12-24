from nexus_twin.algorithms.what_if_simulator import WhatIfSimulator

def test_digital_twin_topology():
    topo = WhatIfSimulator.get_baseline_topology()
    assert topo.topology_id == "TWIN-APAC-5G-01"
    assert len(topo.nodes) == 8
    assert len(topo.links) == 5

def test_what_if_rebalance_simulation():
    result = WhatIfSimulator.simulate_what_if_rebalance("FLOW_REBALANCE", divert_ratio=0.35)
    assert result["blast_radius_assessment"]["verdict"] == "SAFE_TO_EXECUTE"
    assert result["blast_radius_assessment"]["adjacent_slices_affected"] == 0
    assert result["predicted_metrics"]["upf1_buffer_occupancy_pct"] < 50.0
    assert result["predicted_metrics"]["tcp_retransmission_pct"] < 1.0
    assert result["simulation_confidence"] > 0.95
