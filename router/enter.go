package router

import (
	"github.com/web3-mall/mall-server/router/mall"
	"github.com/web3-mall/mall-server/router/manage"
)

type RouterGroup struct {
	Manage manage.ManageRouterGroup
	Mall   mall.MallRouterGroup
}

var RouterGroupApp = new(RouterGroup)
