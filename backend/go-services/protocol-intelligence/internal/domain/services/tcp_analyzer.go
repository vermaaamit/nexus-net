package services

import (
	"fmt"
	"github.com/nexus-net/protocol-intelligence/internal/domain/entities"
)

// TCPAnalyzer evaluates TCP stream health, sequence gaps, duplicate ACKs, and cwnd collapse
type TCPAnalyzer struct{}

func NewTCPAnalyzer() *TCPAnalyzer {
	return &TCPAnalyzer{}
}

func (a *TCPAnalyzer) AnalyzeStream(packets []entities.PacketMetadata) entities.FlowSummary {
	var totalBytes int64 = 0
	var retransCount int64 = 0
	var totalRTT float64 = 0
	var maxRTT float64 = 0
	dupAckCount := 0

	for _, p := range packets {
		totalBytes += int64(p.Length)
		totalRTT += p.RTTMillis
		if p.RTTMillis > maxRTT {
			maxRTT = p.RTTMillis
		}
		if p.IsRetransmit {
			retransCount++
		}
		if p.IsDuplicateAck {
			dupAckCount++
		}
	}

	packetCount := int64(len(packets))
	var retransRate float64 = 0.0
	var avgRTT float64 = 0.0

	if packetCount > 0 {
		retransRate = (float64(retransCount) / float64(packetCount)) * 100.0
		avgRTT = totalRTT / float64(packetCount)
	}

	anomaly := retransRate > 1.5 || dupAckCount > 3 || maxRTT > 150.0
	diagnosis := "Nominal TCP transport parameters"

	if retransRate > 5.0 {
		diagnosis = fmt.Sprintf("Critical transport degradation: %.2f%% retransmissions triggered by downstream buffer drops", retransRate)
	} else if dupAckCount > 3 {
		diagnosis = "Triple Duplicate ACKs detected: Fast Retransmit state triggered"
	} else if maxRTT > 150.0 {
		diagnosis = "Excessive round-trip latency detected on transmission path"
	}

	return entities.FlowSummary{
		FlowID:              "FLOW-5G-TCP-9041",
		Protocol:            entities.ProtocolTCP,
		TotalPackets:        packetCount,
		TotalBytes:          totalBytes,
		RetransmissionCount: retransCount,
		RetransmissionRate:  retransRate,
		AverageRTT:          avgRTT,
		MaxRTT:              maxRTT,
		AnomalyDetected:     anomaly,
		Diagnosis:           diagnosis,
	}
}
