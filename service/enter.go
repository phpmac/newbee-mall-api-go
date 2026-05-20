package service

import (
	"github.com/web3-mall/mall-server/service/example"
	"github.com/web3-mall/mall-server/service/mall"
	"github.com/web3-mall/mall-server/service/manage"
)

type ServiceGroup struct {
	ExampleServiceGroup example.ServiceGroup
	ManageServiceGroup  manage.ManageServiceGroup
	MallServiceGroup    mall.MallServiceGroup
}

var ServiceGroupApp = new(ServiceGroup)
