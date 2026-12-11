package plugin

import (
	"fmt"
	"sort"
)

// Registry is filled once at startup and only read afterwards, so it needs no locking.
type Registry struct {
	plugins map[string]PaymentPlugin
}

func NewRegistry() *Registry {
	return &Registry{plugins: make(map[string]PaymentPlugin)}
}

func (registry *Registry) Register(plugin PaymentPlugin) error {
	code := plugin.MethodCode()
	if _, exists := registry.plugins[code]; exists {
		return fmt.Errorf("plugin for method %s is already registered", code)
	}
	registry.plugins[code] = plugin
	return nil
}

func (registry *Registry) Get(methodCode string) (PaymentPlugin, error) {
	plugin, exists := registry.plugins[methodCode]
	if !exists {
		return nil, fmt.Errorf("no plugin registered for method %s", methodCode)
	}
	return plugin, nil
}

func (registry *Registry) Has(methodCode string) bool {
	_, exists := registry.plugins[methodCode]
	return exists
}

// All returns the installed plugins ordered by method code.
func (registry *Registry) All() []PaymentPlugin {
	plugins := make([]PaymentPlugin, 0, len(registry.plugins))
	for _, plugin := range registry.plugins {
		plugins = append(plugins, plugin)
	}
	sort.Slice(plugins, func(i, j int) bool {
		return plugins[i].MethodCode() < plugins[j].MethodCode()
	})
	return plugins
}
