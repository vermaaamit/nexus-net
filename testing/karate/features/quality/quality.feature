Feature: NEXUS-NET Communication Quality & Verification Engine (E06) API Validation

  Background:
    * url baseUrl = 'http://localhost:8002'
    * header Content-Type = 'application/json'

  Scenario: TN-004 Calculate VoNR MOS Score via ITU-T E-Model
    Given path '/api/v1/quality/calculate-mos'
    And request { delay_ms: 22.0, packet_loss_pct: 0.12, jitter_ms: 4.8 }
    When method POST
    Then status 200
    And match response.mos_score >= 4.2
    And match response.rating == 'GOOD'

  Scenario: INV-06 Verify Autonomous Remediation Success (Before vs After)
    Given path '/api/v1/quality/verify-action'
    And request
    """
    {
      action_id: 'ACT-7712',
      before_metrics: { tcp_retransmission_pct: 8.42, latency_rtt_ms: 298.0, packet_drop_pct: 6.24 },
      after_metrics: { tcp_retransmission_pct: 0.78, latency_rtt_ms: 16.4, packet_drop_pct: 0.01 }
    }
    """
    When method POST
    Then status 200
    And match response.verification_status == 'VERIFIED_SUCCESS'
    And match response.criterion_met == true
    And match response.side_effects_detected == false
    And match response.verification_hash != null
