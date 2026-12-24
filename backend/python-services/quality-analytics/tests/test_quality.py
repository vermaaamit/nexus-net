from nexus_quality.algorithms.itu_e_model import ITUEModelCalculator
from nexus_quality.algorithms.quality_verifier import QualityVerificationEngine

def test_itu_e_model_nominal():
    # Good parameters: low delay, near-zero loss, low jitter
    result = ITUEModelCalculator.evaluate_voice_stream(delay_ms=20.0, packet_loss_pct=0.1, jitter_ms=3.0)
    assert result["mos_score"] >= 4.2
    assert result["rating"] in ["GOOD", "EXCELLENT"]

def test_itu_e_model_degraded():
    # High packet loss and jitter (Scenario TN-004)
    result = ITUEModelCalculator.evaluate_voice_stream(delay_ms=120.0, packet_loss_pct=14.0, jitter_ms=52.0)
    assert result["mos_score"] < 3.0
    assert result["rating"] == "POOR"

def test_quality_verification_passed():
    before = {"tcp_retransmission_pct": 8.42, "latency_rtt_ms": 298.0, "packet_drop_pct": 6.24}
    after = {"tcp_retransmission_pct": 0.78, "latency_rtt_ms": 16.4, "packet_drop_pct": 0.01}
    verification = QualityVerificationEngine.verify_remediation(before, after)
    assert verification["verification_status"] == "VERIFIED_SUCCESS"
    assert verification["criterion_met"] is True
    assert verification["improvements"]["tcp_retransmission_reduction_pct"] > 90.0
    assert len(verification["verification_hash"]) == 64
