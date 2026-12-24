Feature: NEXUS-NET CCCI Causal Root-Cause Engine (E05) API Validation

  Background:
    * url baseUrl = 'http://localhost:8000'
    * header Content-Type = 'application/json'

  Scenario: Verify Engine E05 Health and Algorithm Model
    Given path '/api/v1/causal/health'
    When method GET
    Then status 200
    And match response.engine == 'E05_Causal_Intelligence'
    And match response.algorithm contains 'CCCI'
    And match response.status == 'OPERATIONAL'

  Scenario: Verify Automated Causal Investigation and Confidence
    Given path '/api/v1/causal/analyze-incident'
    And param incident_id = 'INC-2026-9041'
    When method GET
    Then status 200
    And match response.root_cause_node == 'UPF-EDGE-01'
    And match response.confidence_score == 0.942
    And match response.uncertainty_margin == 0.058
    And match response.evaluated_hypotheses[0].verdict == 'DISCARDED'
    And match response.evaluated_hypotheses[2].verdict == 'CONFIRMED_ROOT_CAUSE'
