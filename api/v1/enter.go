package v1

import (
	"github.com/web3-mall/mall-server/api/v1/mall"
	"github.com/web3-mall/mall-server/api/v1/manage"
)

type ApiGroup struct {
	ManageApiGroup manage.ManageGroup
	MallApiGroup   mall.MallGroup
}

var ApiGroupApp = new(ApiGroup)
