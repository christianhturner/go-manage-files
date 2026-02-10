package service

import (
	cfgsvc "go-manage-files/internal/service/config"
)

var ConfigServiceStore *cfgsvc.ApplicationConfigService

func InitConfigServiceStore(store *cfgsvc.ApplicationConfigService) {
	ConfigServiceStore = store
}
