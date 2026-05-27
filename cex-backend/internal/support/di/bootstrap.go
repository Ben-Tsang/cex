package di

import (
	"github.com/ethereum/go-ethereum/ethclient"
	"gorm.io/gorm"
)

// Bootstrap 统一初始化所有业务实例（对外暴露的唯一入口）
// main函数只需调用这个方法，即可完成DI容器+所有实例的初始化
func Bootstrap(db *gorm.DB, client *ethclient.Client) {
	// 1. 先初始化容器核心
	Init()
	// 2. 注册所有业务服务（集中管理）
	registerServices(db, client)
}

// registerServices 注册所有业务服务（包内私有，细分逻辑）
func registerServices(db *gorm.DB, client *ethclient.Client) {

}
