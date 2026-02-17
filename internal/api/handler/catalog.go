package handler

import (
	"net/http"
	"strings"

	"bitbucket.org/hyblock/go-api/internal/catalog"
	"bitbucket.org/hyblock/go-api/pkg/constants"
	"bitbucket.org/hyblock/go-api/pkg/response"
)

// CatalogHandler serves GET /v2/catalog (supported exchanges and coins per endpoint, same as professional-api).
type CatalogHandler struct{}

// NewCatalogHandler returns a new CatalogHandler.
func NewCatalogHandler() *CatalogHandler {
	return &CatalogHandler{}
}

// CatalogResponse is the response shape for /v2/catalog (same as Python CatalogResponse).
type CatalogResponse struct {
	Data map[string][]string `json:"data"` // display exchange name -> list of coins
}

// ServeHTTP implements http.Handler.
//
// @Summary      Catalog
// @Description  List of supported symbols, endpoint names, and exchanges. Use endpointName to get catalog for a specific API (e.g. fundingRate, openInterest).
// @Tags         catalog
// @Accept       json
// @Produce      json
// @Param        endpointName  query     string  false  "Endpoint/request type (e.g. fundingRate, openInterest). Omit or use all for default."
// @Success      200           {object}  handler.CatalogResponse
// @Failure      422           {object}  response.ErrorResponse
// @Router       /v2/catalog [get]
func (h *CatalogHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestType := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("endpointName")))
	if requestType == "" {
		requestType = "fundingRate"
	}
	if requestType == "all" {
		requestType = "fundingRate"
	}

	exchangeCoins := catalog.GetCatalog(requestType)
	// Map canonical exchange -> display name for response (same as Python exchange_mapping).
	data := make(map[string][]string, len(exchangeCoins))
	for ex, coinsSet := range exchangeCoins {
		if ex == "not_found" {
			continue
		}
		displayName := constants.ExchangeMapping[ex]
		if displayName == "" {
			displayName = ex
		}
		coins := make([]string, 0, len(coinsSet))
		for c := range coinsSet {
			coins = append(coins, c)
		}
		data[displayName] = coins
	}

	response.WriteJSON(w, http.StatusOK, CatalogResponse{Data: data})
}
