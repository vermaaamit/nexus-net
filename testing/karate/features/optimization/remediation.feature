Feature: NEXUS-NET Governed Optimization Engine (E09) API Validation

  Background:
    * url baseUrl = 'http://localhost:8085'
    * header Content-Type = 'application/json'

  Scenario: Verify Engine E09 Health & Human-in-the-Loop Policy
    Given path '/api/v1/health'
    When method GET
    Then status 200
    And match response.service == 'optimization-engine'
    And match response.engine == 'E09'
    And match response.status == 'OPERATIONAL'
    And match response.governance_policy == 'HUMAN_IN_THE_LOOP_APPROVAL'

  Scenario: Retrieve Candidate Action with Blast Radius and Risk Assessment
    Given path '/api/v1/optimization/actions'
    When method GET
    Then status 200
    And match response[0].action_id == 'ACT-7712'
    And match response[0].risk_score == 'LOW'
    And match response[0].reversibility_secs == 30
    And match response[0].status == 'AWAITING_APPROVAL'

  Scenario: Authorize and Execute Remediation Action with Cryptographic Digest
    Given path '/api/v1/optimization/approve'
    And request { action_id: 'ACT-7712', operator: 'Amit Verma (Tier-3 Lead NetOps)' }
    When method POST
    Then status 200
    And match response.action_id == 'ACT-7712'
    And match response.status == 'COMPLETED_VERIFIED'
    And match response.approved_by contains 'Amit Verma'
    And match response.execution_digest != null
