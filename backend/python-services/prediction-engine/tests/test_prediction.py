from nexus_prediction.algorithms.time_series_forecaster import TimeSeriesDegradationForecaster
from nexus_prediction.domain.sla_manager import SLAManager

def test_time_series_forecaster_breach():
    history = [50.0, 55.0, 60.0, 65.0, 70.0]
    forecast = TimeSeriesDegradationForecaster.forecast_breach(
        metric_name="UPF_SESSION_LOAD",
        current_value=70.0,
        historical_series=history,
        threshold=90.0,
        step_interval_minutes=1.0
    )
    assert forecast["trend_slope_per_min"] > 0
    assert forecast["estimated_time_to_breach_minutes"] == 4.0
    assert forecast["early_warning_active"] is True
    assert len(forecast["projected_horizon"]) > 0

def test_sla_manager_compliance():
    manager = SLAManager()
    sla = manager.evaluate_contract_sla(current_availability=99.982, current_rtt=18.0)
    assert sla["sla_compliant"] is True
    assert sla["error_budget_remaining_pct"] > 0
    assert sla["breach_risk"] == "NEGLIGIBLE"
