#!/usr/bin/env python3
"""
NEXUS-NET 5G Lab Telemetry Simulator
Generates synthetic 3GPP PM/FM streams matching Open5GS and srsRAN metrics.
"""
import time
import json
import random
from datetime import datetime

def generate_telemetry_tick(scenario="TN-001"):
    now = datetime.utcnow().isoformat() + "Z"
    if scenario == "TN-001":
        # Simulating UPF Microburst Degradation
        return {
            "timestamp": now,
            "node_id": "UPF-EDGE-01",
            "node_type": "UPF",
            "slice_id": "slice-embb-01",
            "sinr_db": round(random.uniform(28.0, 29.0), 1),
            "rsrp_dbm": round(random.uniform(-82.5, -81.0), 1),
            "prb_utilization_pct": round(random.uniform(46.0, 50.0), 1),
            "active_bearers": 1820 + random.randint(-10, 15),
            "n3_throughput_mbps": round(random.uniform(1920.0, 1960.0), 1),
            "n3_buffer_occupancy_pct": round(random.uniform(97.5, 99.2), 1),
            "n3_packet_drop_rate_pct": round(random.uniform(5.8, 6.5), 2),
            "health_status": "CRITICAL"
        }
    else:
        # Nominal Baseline
        return {
            "timestamp": now,
            "node_id": "UPF-EDGE-01",
            "node_type": "UPF",
            "slice_id": "slice-embb-01",
            "sinr_db": 31.2,
            "rsrp_dbm": -79.0,
            "prb_utilization_pct": 32.5,
            "active_bearers": 1200,
            "n3_throughput_mbps": 450.0,
            "n3_buffer_occupancy_pct": 14.2,
            "n3_packet_drop_rate_pct": 0.01,
            "health_status": "NOMINAL"
        }

if __name__ == "__main__":
    print("[NEXUS-NET] Open5GS Telemetry Simulator active. Streaming 3GPP metrics (Ctrl+C to stop)...")
    try:
        while True:
            kpi = generate_telemetry_tick("TN-001")
            print(f"[{kpi['timestamp']}] Node={kpi['node_id']} Drops={kpi['n3_packet_drop_rate_pct']}% Status={kpi['health_status']}")
            time.sleep(2)
    except KeyboardInterrupt:
        print("\nSimulator stopped.")
