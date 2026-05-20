package request

import (
	"github.com/web3-mall/mall-server/model/common/request"
	"github.com/web3-mall/mall-server/model/manage"
)

type MallUserSearch struct {
	manage.MallUser
	request.PageInfo
}
