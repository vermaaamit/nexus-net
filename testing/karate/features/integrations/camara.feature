Feature: NEXUS-NET Multi-Vendor Normalization & CAMARA QoD API Validation

  Background:
    * url baseUrl = 'http://localhost:8086'
    * header Content-Type = 'application/json'

  Scenario: Verify Vendor Gateway Health & Supported Vendors
    Given path '/api/v1/health'
    When method GET
    Then status 200
    And match response.service == 'vendor-gateway'
    And match response.status == 'OPERATIONAL'
    And match response.supported_vendors contains 'ERICSSON'
    And match response.supported_vendors contains 'NOKIA'

  Scenario: INV-05 Normalize Proprietary Ericsson Telemetry to Canonical Schema
    Given path '/api/v1/vendors/normalize'
    And request { vendor: 'ERICSSON', raw_code: 'pmRadioThpVolDl', raw_val: 1042.0, node: 'gNB-104' }
    When method POST
    Then status 200
    And match response.original_vendor == 'ERICSSON'
    And match response.standard_layer == 'L1_PHYSICAL_RF'
    And match response.normalized_metric == 'RADIO_DOWNLINK_VOLUME'
    And match response.tenant_id != null

  Scenario: Provision GSMA CAMARA Quality-on-Demand (QoD) Low-Latency Session
    Given path '/api/v1/camara/qod/sessions'
    And request { device_ipv4: '192.168.10.45', app_server_ipv4: '104.21.55.10', profile: 'QOS_L_LATENCY', duration_seconds: 3600 }
    When method POST
    Then status 200
    And match response.profile == 'QOS_L_LATENCY'
    And match response.status == 'ACTIVE'
    And match response.qos_flow_id == 7
    And match response.session_id contains 'qod-sess'
