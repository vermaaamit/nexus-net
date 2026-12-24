import math
from typing import List, Dict, Any, Tuple
from datetime import datetime, timedelta

class TimeSeriesDegradationForecaster:
    """
    INV-03: Predictive Communication Degradation Engine
    Uses historical metric series to compute trend velocity, estimate Time-to-Breach (TTB),
    and project confidence intervals before customer degradation occurs.
    """

    @staticmethod
    def calculate_linear_regression(data_points: List[float]) -> Tuple[float, float, float]:
        """
        Calculates slope (m), intercept (c), and R^2 correlation coefficient.
        """
        n = len(data_points)
        if n < 2:
            return 0.0, data_points[0] if n == 1 else 0.0, 1.0

        x = list(range(n))
        y = data_points

        sum_x = sum(x)
        sum_y = sum(y)
        sum_xx = sum(xi * xi for xi in x)
        sum_xy = sum(xi * yi for xi, yi in zip(x, y))

        denominator = (n * sum_xx - sum_x * sum_x)
        if denominator == 0:
            return 0.0, y[0], 1.0

        slope = (n * sum_xy - sum_x * sum_y) / denominator
        intercept = (sum_y - slope * sum_x) / n

        # Correlation coefficient R^2
        mean_y = sum_y / n
        ss_tot = sum((yi - mean_y) ** 2 for yi in y)
        ss_res = sum((yi - (slope * xi + intercept)) ** 2 for xi, yi in zip(x, y))
        r2 = 1.0 - (ss_res / ss_tot) if ss_tot > 0 else 1.0

        return slope, intercept, max(0.0, min(1.0, r2))

    @classmethod
    def forecast_breach(cls, metric_name: str, current_value: float, historical_series: List[float], threshold: float, step_interval_minutes: float = 1.0) -> Dict[str, Any]:
        slope, intercept, r2 = cls.calculate_linear_regression(historical_series)

        # Time to breach in minutes
        if slope <= 0:
            ttb_minutes = -1.0 # No upward trend towards breach
            status = "STABLE"
        else:
            remaining_delta = threshold - current_value
            ttb_minutes = max(0.0, remaining_delta / slope) * step_interval_minutes
            status = "CRITICAL_TREND" if ttb_minutes < 30.0 else "WARNING_TREND"

        projected_horizon = []
        now = datetime.utcnow()
        for t in range(0, 61, 10):
            val = current_value + (slope * (t / step_interval_minutes))
            projected_horizon.append({
                "timestamp": (now + timedelta(minutes=t)).isoformat() + "Z",
                "offset_minutes": t,
                "projected_value": round(val, 2),
                "upper_bound": round(val * 1.08, 2),
                "lower_bound": round(val * 0.92, 2)
            })

        return {
            "metric": metric_name,
            "current_value": current_value,
            "threshold": threshold,
            "trend_slope_per_min": round(slope, 3),
            "correlation_r2": round(r2, 2),
            "estimated_time_to_breach_minutes": round(ttb_minutes, 1) if ttb_minutes >= 0 else None,
            "status": status,
            "early_warning_active": ttb_minutes > 0 and ttb_minutes <= 45.0,
            "projected_horizon": projected_horizon
        }
