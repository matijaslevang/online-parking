package api

import (
	"net/http"

	"psp/internal/plugin"
)

type PaymentPluginHandler struct {
	Registry *plugin.Registry
}

type paymentPluginItem struct {
	Code        string `json:"code"`
	DisplayName string `json:"displayName"`
}

// List returns the payment plugins installed in the PSP.
func (h PaymentPluginHandler) List(w http.ResponseWriter, r *http.Request) {
	items := []paymentPluginItem{}
	for _, installedPlugin := range h.Registry.All() {
		items = append(items, paymentPluginItem{Code: installedPlugin.MethodCode(), DisplayName: installedPlugin.DisplayName()})
	}
	writeJSON(w, http.StatusOK, items)
}
