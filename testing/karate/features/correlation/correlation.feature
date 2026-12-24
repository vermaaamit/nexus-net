Feature: NEXUS-NET Cross-Layer Correlation Engine (E04) API Validation

  Background:
    * url baseUrl = 'http://localhost:8084'
    * header Content-Type = 'application/json'

  Scenario: Verify Engine E04 Health and Correlation Window
    Given path '/api/v1/health'
    When method GET
    Then status 200
    And match response.service == 'correlation-engine'
    And match response.engine == 'E04'
    And match response.status == 'OPERATIONAL'
    And match response.window_size == '30s'

  Scenario: Verify Cross-Layer Incident Correlation for Scenario TN-001
    Given path '/api/v1/correlation/incidents'
    When method GET
    Then status 200
    And match response[0].incident_id == 'INC-2026-9041'
    And match response[0].cross_layer_breadth >= 3
    And match response[0].origin_domain == 'L3_NETWORK_CORE'
    And match response[0].related_events[0].domain == 'L1_PHYSICAL_RF'
    And match response[0].related_events[1].domain == 'L3_NETWORK_CORE'
    And match response[0].related_events[2].domain == 'L4_TRANSPORT'
