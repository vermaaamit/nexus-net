Feature: NEXUS-NET Telecom Intelligence Engine (E03) Open5GS Validation

  Background:
    * url baseUrl = 'http://localhost:8083'
    * header Content-Type = 'application/json'

  Scenario: TN-005 Verify Engine E03 Health & Open5GS Lab Connectivity
    Given path '/api/v1/health'
    When method GET
    Then status 200
    And match response.service == 'telecom-intelligence'
    And match response.engine == 'E03'
    And match response.status == 'OPERATIONAL'
    And match response.connected_lab == 'Open5GS-v2.6.4'

  Scenario: TN-005 UPF Overload KPI Detection and Alarm Trigger
    Given path '/api/v1/telecom/kpis'
    When method GET
    Then status 200
    And match response.kpi.node_id == 'UPF-EDGE-01'
    And match response.kpi.health_status == 'CRITICAL'
    And match response.kpi.n3_buffer_occupancy_pct > 90.0
    And match response.active_alarms[0].severity == 'CRITICAL'
    And match response.active_alarms[0].alarm_text contains 'Buffer'
