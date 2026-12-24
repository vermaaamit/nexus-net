Feature: NEXUS-NET Telecom Security Intelligence (E10) API Validation

  Background:
    * url baseUrl = 'http://localhost:8007'
    * header Content-Type = 'application/json'

  Scenario: Verify Engine E10 Health & Active Threat Models
    Given path '/api/v1/health'
    When method GET
    Then status 200
    And match response.service == 'security-intelligence'
    And match response.engine == 'E10'
    And match response.status == 'OPERATIONAL'
    And match response.threat_models_active contains 'GTP-U-Injection'

  Scenario: Detect Rogue GTP TEID Injection and Volumetric Burst
    Given path '/api/v1/security/analyze-traffic'
    And request { teid_count: 1820, invalid_teids: 420, ingress_pps: 540000 }
    When method POST
    Then status 200
    And match response[0].category == 'GTP_TEID_INJECTION'
    And match response[0].severity == 'HIGH'
    And match response[1].category == 'DDOS_N6_TARGETED'
    And match response[1].severity == 'CRITICAL'
