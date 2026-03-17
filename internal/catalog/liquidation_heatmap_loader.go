package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"bitbucket.org/hyblock/go-api/pkg/logger"
)

const (
	liquidationHeatmapConfigURL = "https://data.dev.hyblockcapital.com/coin-list-v1?toolId=liquidationHeatmaptool"
)

// LiquidationHeatmapLoader loads and caches the liquidation heatmap backend config
// from an external config endpoint. It's intended to be loaded once at startup.
// The loader exposes the backend_config with bucket_config and liq_config.
type LiquidationHeatmapLoader struct {
	mu            sync.RWMutex
	backendConfig *BackendConfig
	loaded        bool
}

// NewLiquidationHeatmapLoader creates a new loader.
func NewLiquidationHeatmapLoader() *LiquidationHeatmapLoader {
	return &LiquidationHeatmapLoader{}
}

type liquidationHeatmapConfig struct {
	ID            string              `json:"_id"`
	BackendConfig *BackendConfig      `json:"backend_config"`
	Coins         map[string][]string `json:"coins"`
}

type BackendConfig struct {
	BucketConfig map[string]map[string]float64 `json:"bucket_config"`
	LiqConfig    map[string]interface{}        `json:"liq_config"`
}

// Load fetches the heatmap config from the remote endpoint and caches it in memory.
func (l *LiquidationHeatmapLoader) Load(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, liquidationHeatmapConfigURL, nil)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("liquidation heatmap config request failed: status=%d", resp.StatusCode)
	}

	var cfg liquidationHeatmapConfig
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		return err
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	l.backendConfig = cfg.BackendConfig

	l.loaded = true
	logger.Info("liquidation heatmap backend config loaded from remote config")
	return nil
}

// GetBackendConfig returns the cached backend config.
func (l *LiquidationHeatmapLoader) GetBackendConfig() *BackendConfig {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if !l.loaded {
		return nil
	}
	return l.backendConfig
}

// Loaded returns whether Load has been called successfully.
func (l *LiquidationHeatmapLoader) Loaded() bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.loaded
}

var (
	defaultLiquidationHeatmapLoader   *LiquidationHeatmapLoader
	defaultLiquidationHeatmapLoaderMu sync.RWMutex
)

// SetDefaultLiquidationHeatmapLoader registers a loader that will be used by catalog.GetCatalog
// when the requestType is constants.CatalogTypeLiquidationHeatmap.
func SetDefaultLiquidationHeatmapLoader(l *LiquidationHeatmapLoader) {
	defaultLiquidationHeatmapLoaderMu.Lock()
	defer defaultLiquidationHeatmapLoaderMu.Unlock()
	defaultLiquidationHeatmapLoader = l
}

// GetLiquidationHeatmapBackendConfig returns the cached backend config from the default loader.
func GetLiquidationHeatmapBackendConfig() *BackendConfig {
	defaultLiquidationHeatmapLoaderMu.RLock()
	l := defaultLiquidationHeatmapLoader
	defaultLiquidationHeatmapLoaderMu.RUnlock()
	if l != nil {
		return l.GetBackendConfig()
	}
	return nil
}

func init() {
	// Ensure we always have a loader instance to avoid nil pointer checks.
	SetDefaultLiquidationHeatmapLoader(NewLiquidationHeatmapLoader())
}
