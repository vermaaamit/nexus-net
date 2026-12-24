from nexus_security.algorithms.telecom_threat_detector import TelecomThreatDetector
from nexus_security.domain.threat_models import ThreatCategory, ThreatSeverity

def test_gtp_injection_detection():
    alerts = TelecomThreatDetector.inspect_gtp_traffic(teid_count=1000, invalid_teids=50, ingress_pps=10000)
    assert len(alerts) == 1
    assert alerts[0].category == ThreatCategory.GTP_TEID_INJECTION
    assert alerts[0].severity == ThreatSeverity.HIGH
    assert "TEID" in alerts[0].description

def test_volumetric_ddos_detection():
    alerts = TelecomThreatDetector.inspect_gtp_traffic(teid_count=1000, invalid_teids=0, ingress_pps=600000)
    assert len(alerts) == 1
    assert alerts[0].category == ThreatCategory.DDOS_N6_TARGETED
    assert alerts[0].severity == ThreatSeverity.CRITICAL
