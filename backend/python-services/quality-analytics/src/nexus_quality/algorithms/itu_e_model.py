class ITUEModelCalculator:
    """
    ITU-T Recommendation G.107 E-model implementation for VoNR / VoIP Mean Opinion Score (MOS)
    Calculates Transmission Rating factor R:
    R = Ro - Is - Id - Ie_eff + A
    Where:
      Ro: Basic signal-to-noise ratio (~93.2)
      Is: Simultaneous impairments
      Id: Delay impairments (one-way latency)
      Ie_eff: Effective equipment impairment factor (codec & packet loss)
      A: Advantage factor
    """

    @staticmethod
    def calculate_r_factor(one_way_delay_ms: float, packet_loss_pct: float, jitter_ms: float) -> float:
        # Effective delay including jitter buffer delay
        effective_delay = one_way_delay_ms + (2.0 * jitter_ms)

        # Basic SNR
        Ro = 93.2

        # Delay impairment Id
        if effective_delay <= 100.0:
            Id = 0.02 * effective_delay
        else:
            Id = 2.0 + 0.1 * (effective_delay - 100.0)

        # Equipment impairment Ie_eff for AMR-WB / Opus codec
        Ie = 10.0  # AMR-WB intrinsic impairment
        Bpl = 19.0 # Packet loss robustness factor
        Ie_eff = Ie + (95.0 - Ie) * (packet_loss_pct / (packet_loss_pct + Bpl))

        R = Ro - Id - Ie_eff
        # Clamp R between 0 and 100
        return max(0.0, min(100.0, R))

    @classmethod
    def r_to_mos(cls, r_factor: float) -> float:
        """Converts R-factor into MOS scale (1.0 to 4.5)"""
        if r_factor < 0:
            return 1.0
        elif r_factor > 100:
            return 4.5
        else:
            mos = 1.0 + 0.035 * r_factor + r_factor * (r_factor - 60.0) * (100.0 - r_factor) * 7.0e-6
            return round(max(1.0, min(4.5, mos)), 2)

    @classmethod
    def evaluate_voice_stream(cls, delay_ms: float, packet_loss_pct: float, jitter_ms: float):
        r = cls.calculate_r_factor(delay_ms, packet_loss_pct, jitter_ms)
        mos = cls.r_to_mos(r)
        rating = "EXCELLENT" if mos >= 4.3 else ("GOOD" if mos >= 4.0 else ("FAIR" if mos >= 3.6 else "POOR"))
        return {
            "r_factor": round(r, 2),
            "mos_score": mos,
            "rating": rating,
            "one_way_delay_ms": delay_ms,
            "packet_loss_pct": packet_loss_pct,
            "jitter_ms": jitter_ms
        }
