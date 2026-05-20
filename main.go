package main

import (
	"github.com/web3-mall/mall-server/core"
	"github.com/web3-mall/mall-server/global"
	"github.com/web3-mall/mall-server/initialize"
)

func main() {

	global.GVA_VP = core.Viper()      // 初始化Viper
	global.GVA_LOG = core.Zap()       // 初始化zap日志库
	global.GVA_DB = initialize.Gorm() // gorm连接数据库

	core.RunWindowsServer()
}
