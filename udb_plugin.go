package udb_plugin_library

import (
	"github.com/benwiebe/udb-plugin-library/types"
)

// UdbPlugin is an interface for all plugins' common methods.
type UdbPlugin interface {
	GetId() string
	GetName() string
	Configure(config types.PluginConfig) error
}

// UdbBoardPlugin is an interface describing a plugin which only provides boards but
// does not provide any datasources.
type UdbBoardPlugin interface {
	UdbPlugin
	GetBoardMap() map[string]types.BoardFactory
}

// UdbAlertBoardPlugin provides boards that appear only on datasource-triggered visits.
type UdbAlertBoardPlugin interface {
	UdbPlugin
	GetAlertBoardMap() map[string]types.AlertBoardFactory
}

// UdbDatasourcePlugin is an interface describing a plugin which only provides datasources but
// does not provide any boards.
type UdbDatasourcePlugin interface {
	UdbPlugin
	GetDatasourceMap() map[string]types.DatasourceFactory
}

// UdbCombinedPlugin is an interface describing a plugin which provides both boards and datasources.
type UdbCombinedPlugin interface {
	UdbBoardPlugin
	UdbDatasourcePlugin
}
