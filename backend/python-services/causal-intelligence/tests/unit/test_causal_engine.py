from nexus_causal.algorithms.dag_causal_graph import CCCIDirectedAcyclicGraph
from nexus_causal.application.causal_service import CCCICausalService

def test_dag_root_cause_isolation():
    dag = CCCIDirectedAcyclicGraph()
    # Scenario: L3, L4, L7 anomalous; L1, L2 healthy
    observations = {
        "L1_RF": False,
        "L2_LINK": False,
        "L3_UPF": True,
        "L4_TCP": True,
        "L7_APP": True
    }
    root, confidence, chain = dag.find_root_cause(observations)
    assert root == "L3_UPF"
    assert confidence > 0.90
    assert "L3_UPF" in chain
    assert "L4_TCP" in chain
    assert "L7_APP" in chain

def test_causal_service_report():
    service = CCCICausalService()
    report = service.run_investigation("INC-2026-9041")
    assert report.root_cause_node == "UPF-EDGE-01"
    assert report.confidence_score == 0.942
    assert len(report.empirical_evidence) >= 4
    assert len(report.evaluated_hypotheses) == 3
