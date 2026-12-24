Feature: NEXUS-NET Protocol Intelligence Engine (E02) API Validation

  Background:
    * url baseUrl = 'http://localhost:8082'
    * header Content-Type = 'application/json'

  Scenario: TN-001 Verify Engine E02 Health & Protocol Capabilities
    Given path '/api/v1/health'
    When method GET
    Then status 200
    And match response.service == 'protocol-intelligence'
    And match response.engine == 'E02'
    And match response.status == 'OPERATIONAL'
    And match response.supported_protocols contains 'TCP'
    And match response.supported_protocols contains 'GTP-U'

  Scenario: TN-001 Protocol Analysis Detects Elevated TCP Retransmissions
    Given path '/api/v1/protocol/analyze'
    And request { protocol: 'TCP', analysisType: 'RETRANSMISSION' }
    When method POST
    Then status 200
    And match response.protocol == 'TCP'
    And match response.anomaly_detected == true
    And match response.retransmission_rate_pct > 1.5
    And match response.diagnosis contains 'degradation'
