package config

var ConfigServiceStore ApplicationConfigService

func InitConfigServiceStore(store ApplicationConfigService) {
	ConfigServiceStore = store
}
