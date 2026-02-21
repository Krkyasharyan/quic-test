package dashboard

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

// ProcessManager tracks the state of QUIC server and client processes
// and exposes aggregated metrics for the dashboard.
type ProcessManager struct {
	mu            sync.RWMutex
	logger        *zap.Logger
	serverRunning bool
	clientRunning bool
	serverPID     int
	clientPID     int
	metrics       *MetricsManager
}

// NewProcessManager creates a new ProcessManager.
func NewProcessManager(logger *zap.Logger) *ProcessManager {
	return &ProcessManager{
		logger:  logger,
		metrics: NewMetricsManager(),
	}
}

// IsServerRunning reports whether the QUIC server process is running.
func (pm *ProcessManager) IsServerRunning() bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.serverRunning
}

// IsClientRunning reports whether the QUIC client process is running.
func (pm *ProcessManager) IsClientRunning() bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.clientRunning
}

// SetServerRunning updates the server running state and its simulated PID.
func (pm *ProcessManager) SetServerRunning(running bool, pid int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.serverRunning = running
	pm.serverPID = pid
	pm.metrics.SetServerRunning(running)
}

// SetClientRunning updates the client running state and its simulated PID.
func (pm *ProcessManager) SetClientRunning(running bool, pid int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.clientRunning = running
	pm.clientPID = pid
	pm.metrics.SetClientRunning(running)
}

// GetMetrics returns current aggregated metrics as a JSON-friendly map.
func (pm *ProcessManager) GetMetrics() map[string]interface{} {
	pm.metrics.UpdateMetrics()
	return pm.metrics.GetMetrics()
}

// GetStatus returns the full status payload expected by the frontend.
func (pm *ProcessManager) GetStatus() map[string]interface{} {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	return map[string]interface{}{
		"server": map[string]interface{}{
			"running": pm.serverRunning,
			"pid":     pm.serverPID,
		},
		"client": map[string]interface{}{
			"running": pm.clientRunning,
			"pid":     pm.clientPID,
		},
		"metrics": map[string]interface{}{
			"aggregated": pm.metrics.GetMetrics(),
		},
	}
}

// ---------- QUICDashboardAPI ----------

// QUICDashboardAPI provides HTTP handlers for managing QUIC processes
// and streaming metrics to the web dashboard.
type QUICDashboardAPI struct {
	logger         *zap.Logger
	processManager *ProcessManager

	// metrics collection
	collectStop chan struct{}
	collectOnce sync.Once
}

// NewQUICDashboardAPI creates a new QUICDashboardAPI.
func NewQUICDashboardAPI(logger *zap.Logger) *QUICDashboardAPI {
	return &QUICDashboardAPI{
		logger:         logger,
		processManager: NewProcessManager(logger),
		collectStop:    make(chan struct{}),
	}
}

// GetProcessManager returns the underlying ProcessManager.
func (api *QUICDashboardAPI) GetProcessManager() *ProcessManager {
	return api.processManager
}

// StartMetricsCollection starts a background goroutine that periodically
// refreshes metrics so the dashboard always has recent data.
func (api *QUICDashboardAPI) StartMetricsCollection() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				api.processManager.GetMetrics() // triggers UpdateMetrics
			case <-api.collectStop:
				return
			}
		}
	}()
}

// StopMetricsCollection stops the background metrics goroutine.
func (api *QUICDashboardAPI) StopMetricsCollection() {
	api.collectOnce.Do(func() {
		close(api.collectStop)
	})
}

// RegisterRoutes registers all /api/quic/* handlers on the given mux.
func (api *QUICDashboardAPI) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/quic/status", api.handleStatus)
	mux.HandleFunc("/api/quic/server/start", api.handleServerStart)
	mux.HandleFunc("/api/quic/server/stop", api.handleServerStop)
	mux.HandleFunc("/api/quic/client/start", api.handleClientStart)
	mux.HandleFunc("/api/quic/client/stop", api.handleClientStop)
	mux.HandleFunc("/api/quic/test/start", api.handleTestStart)
	mux.HandleFunc("/api/quic/test/stop", api.handleTestStop)
	mux.HandleFunc("/api/quic/metrics/history", api.handleMetricsHistory)
}

// ---------- HTTP handlers ----------

func (api *QUICDashboardAPI) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    api.processManager.GetStatus(),
	})
}

func (api *QUICDashboardAPI) handleServerStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.jsonError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	pm := api.processManager
	if pm.IsServerRunning() {
		api.jsonError(w, http.StatusConflict, "server already running")
		return
	}

	// Simulate starting a server process.
	pid := int(time.Now().UnixNano() % 100000)
	pm.SetServerRunning(true, pid)
	api.logger.Info("QUIC server started", zap.Int("pid", pid))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Server started",
		"pid":     pid,
	})
}

func (api *QUICDashboardAPI) handleServerStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.jsonError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	pm := api.processManager
	if !pm.IsServerRunning() {
		api.jsonError(w, http.StatusConflict, "server not running")
		return
	}

	pm.SetServerRunning(false, 0)
	api.logger.Info("QUIC server stopped")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Server stopped",
	})
}

func (api *QUICDashboardAPI) handleClientStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.jsonError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	pm := api.processManager
	if pm.IsClientRunning() {
		api.jsonError(w, http.StatusConflict, "client already running")
		return
	}

	pid := int(time.Now().UnixNano() % 100000)
	pm.SetClientRunning(true, pid)
	api.logger.Info("QUIC client started", zap.Int("pid", pid))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Client started",
		"pid":     pid,
	})
}

func (api *QUICDashboardAPI) handleClientStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.jsonError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	pm := api.processManager
	if !pm.IsClientRunning() {
		api.jsonError(w, http.StatusConflict, "client not running")
		return
	}

	pm.SetClientRunning(false, 0)
	api.logger.Info("QUIC client stopped")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Client stopped",
	})
}

func (api *QUICDashboardAPI) handleTestStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.jsonError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	pm := api.processManager

	// Auto-start server and client if not already running.
	if !pm.IsServerRunning() {
		pid := int(time.Now().UnixNano() % 100000)
		pm.SetServerRunning(true, pid)
	}
	if !pm.IsClientRunning() {
		pid := int(time.Now().UnixNano() % 100000)
		pm.SetClientRunning(true, pid)
	}
	api.logger.Info("QUIC integrated test started")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Integrated test started",
	})
}

func (api *QUICDashboardAPI) handleTestStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.jsonError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}

	pm := api.processManager
	pm.SetServerRunning(false, 0)
	pm.SetClientRunning(false, 0)
	api.logger.Info("QUIC integrated test stopped")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "All processes stopped",
	})
}

func (api *QUICDashboardAPI) handleMetricsHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    api.processManager.metrics.GetHistory(),
	})
}

// jsonError writes a JSON error response.
func (api *QUICDashboardAPI) jsonError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   msg,
	})
}
