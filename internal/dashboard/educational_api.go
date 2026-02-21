package dashboard

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
)

// EducationalAPI provides HTTP handlers that serve educational content
// about the QUIC protocol — scenario definitions, glossary, etc.
type EducationalAPI struct {
	logger *zap.Logger
}

// NewEducationalAPI creates a new EducationalAPI.
func NewEducationalAPI(logger *zap.Logger) *EducationalAPI {
	return &EducationalAPI{logger: logger}
}

// RegisterRoutes registers all /api/educational/* handlers on the given mux.
func (api *EducationalAPI) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/educational/scenarios", api.handleScenarios)
	mux.HandleFunc("/api/educational/glossary", api.handleGlossary)
	mux.HandleFunc("/api/educational/tips", api.handleTips)
}

// ---------- HTTP handlers ----------

func (api *EducationalAPI) handleScenarios(w http.ResponseWriter, r *http.Request) {
	scenarios := []map[string]interface{}{
		{
			"id":          "handshake-demo",
			"title":       "QUIC Handshake Demo",
			"level":       "Beginner",
			"description": "Learn how QUIC establishes a secure connection in a single round-trip.",
			"steps": []string{
				"Initial Client Hello",
				"Server Response",
				"Key Exchange",
				"Connection Ready",
			},
		},
		{
			"id":          "congestion-comparison",
			"title":       "Congestion Control Comparison",
			"level":       "Intermediate",
			"description": "Compare CUBIC and BBR congestion control algorithms under different network conditions.",
			"steps": []string{
				"Initialize CUBIC",
				"Run CUBIC test",
				"Switch to BBR",
				"Run BBR test",
				"Compare results",
			},
		},
		{
			"id":          "stream-multiplexing",
			"title":       "Stream Multiplexing",
			"level":       "Intermediate",
			"description": "Demonstrate how QUIC multiplexes multiple streams without head-of-line blocking.",
			"steps": []string{
				"Open multiple streams",
				"Send data concurrently",
				"Observe independent delivery",
				"Compare with TCP",
			},
		},
		{
			"id":          "loss-recovery",
			"title":       "Loss Recovery Analysis",
			"level":       "Advanced",
			"description": "Analyze how QUIC detects and recovers from packet loss.",
			"steps": []string{
				"Establish connection",
				"Inject packet loss",
				"Observe NACK-based recovery",
				"Measure recovery time",
			},
		},
		{
			"id":          "migration-demo",
			"title":       "Connection Migration Demo",
			"level":       "Advanced",
			"description": "Show how QUIC seamlessly migrates connections across network changes.",
			"steps": []string{
				"Establish initial connection",
				"Simulate network change",
				"Observe connection migration",
				"Verify data continuity",
			},
		},
		{
			"id":          "security-features",
			"title":       "Security Features Exploration",
			"level":       "Advanced",
			"description": "Explore QUIC's built-in TLS 1.3 integration and encryption guarantees.",
			"steps": []string{
				"Inspect handshake encryption",
				"Verify certificate chain",
				"Test key update mechanism",
				"Analyze header protection",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    scenarios,
	})
}

func (api *EducationalAPI) handleGlossary(w http.ResponseWriter, r *http.Request) {
	glossary := map[string]string{
		"0-RTT":                 "Zero Round-Trip Time — allows sending data with the first flight of a resumed connection.",
		"BBR":                   "Bottleneck Bandwidth and Round-trip propagation time — a congestion control algorithm by Google.",
		"CUBIC":                 "A TCP-friendly congestion control algorithm that uses a cubic function for window growth.",
		"Connection ID":         "An identifier that allows QUIC connections to survive IP address changes.",
		"Connection Migration":  "The ability to continue a QUIC session when the client's IP changes.",
		"Flow Control":          "Mechanisms to prevent a sender from overwhelming a receiver's buffers.",
		"Handshake":             "The initial exchange that establishes a QUIC connection with built-in TLS 1.3.",
		"Head-of-Line Blocking": "A problem in TCP where a lost packet delays all subsequent packets; QUIC avoids this via independent streams.",
		"QUIC":                  "A general-purpose transport protocol built on UDP with built-in encryption.",
		"RTT":                   "Round-Trip Time — the time for a packet to travel to the peer and back.",
		"Stream":                "An independent, ordered byte-stream within a QUIC connection.",
		"Stream Multiplexing":   "Sending multiple streams concurrently over a single QUIC connection.",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    glossary,
	})
}

func (api *EducationalAPI) handleTips(w http.ResponseWriter, r *http.Request) {
	tips := []string{
		"Use 0-RTT for returning clients to significantly reduce initial latency.",
		"BBR generally outperforms CUBIC on lossy or long-delay links.",
		"QUIC's stream multiplexing eliminates head-of-line blocking that plagues HTTP/2 over TCP.",
		"Connection Migration lets mobile clients roam between Wi-Fi and cellular without reconnecting.",
		"All QUIC packets (except the very first) are encrypted, making middlebox interference difficult.",
		"Tune max_idle_timeout to balance resource usage and reconnection frequency.",
		"Enable datagram support (RFC 9221) for low-latency unreliable messaging over QUIC.",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    tips,
	})
}
