Feature: NEXUS-NET Network Digital Twin (E08) API Validation

  Background:
    * url baseUrl = 'http://localhost:8006'
    * header Content-Type = 'application/json'

  Scenario: Verify Engine E08 Health & Digital Twin Graph
    Given path '/api/v1/health'
    When method GET
    Then status 200
    And match response.service == 'digital-twin'
    And match response.engine == 'E08'
    And match response.status == 'OPERATIONAL'

  Scenario: Retrieve Active Cross-Layer Digital Twin Topology
    Given path '/api/v1/twin/topology'
    When method GET
    Then status 200
    And match response.topology_id == 'TWIN-APAC-5G-01'
    And match response.nodes[4].node_id == 'UPF-EDGE-01'
    And match response.nodes[4].health_status == 'DEGRADED'

  Scenario: Execute What-If Simulation and Blast Radius Evaluation
    Given path '/api/v1/twin/simulate-what-if'
    And request { action_type: 'FLOW_REBALANCE', divert_ratio: 0.40 }
    When method POST
    Then status 200
    And match response.simulation_id == 'SIM-7712-WHAT-IF'
    And match response.blast_radius_assessment.verdict == 'SAFE_TO_EXECUTE'
    And match response.predicted_metrics.tcp_retransmission_pct < 1.0
    And match response.simulation_confidence > 0.95
