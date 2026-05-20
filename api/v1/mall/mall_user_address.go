package mall

import (
	"github.com/gin-gonic/gin"
	"github.com/web3-mall/mall-server/global"
	"github.com/web3-mall/mall-server/model/common/response"
	mallReq "github.com/web3-mall/mall-server/model/mall/request"
	"go.uber.org/zap"
	"strconv"
)

type MallUserAddressApi struct {
}

func (m *MallUserAddressApi) AddressList(c *gin.Context) {
	token := c.GetHeader("token")
	if err, userAddressList := mallUserAddressService.GetMyAddress(token); err != nil {
		global.GVA_LOG.Error("获取地址失败", zap.Error(err))
		response.FailWithMessage("获取地址失败:"+err.Error(), c)
	} else if len(userAddressList) == 0 {
		response.OkWithData(nil, c)
	} else {
		response.OkWithData(userAddressList, c)
	}
}

func (m *MallUserAddressApi) SaveUserAddress(c *gin.Context) {
	var req mallReq.AddAddressParam
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	token := c.GetHeader("token")
	if err := mallUserAddressService.SaveUserAddress(token, req); err != nil {
		global.GVA_LOG.Error("创建失败", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("创建成功", c)
}

func (m *MallUserAddressApi) UpdateMallUserAddress(c *gin.Context) {
	var req mallReq.UpdateAddressParam
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	token := c.GetHeader("token")
	if err := mallUserAddressService.UpdateUserAddress(token, req); err != nil {
		global.GVA_LOG.Error("更新用户地址失败", zap.Error(err))
		response.FailWithMessage("更新用户地址失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新用户地址成功", c)
}

func (m *MallUserAddressApi) GetMallUserAddress(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("addressId"))
	token := c.GetHeader("token")
	if err, userAddress := mallUserAddressService.GetMallUserAddressById(token, id); err != nil {
		global.GVA_LOG.Error("获取地址失败", zap.Error(err))
		response.FailWithMessage("获取地址失败:"+err.Error(), c)
	} else {
		response.OkWithData(userAddress, c)
	}
}

func (m *MallUserAddressApi) GetMallUserDefaultAddress(c *gin.Context) {
	token := c.GetHeader("token")
	if err, userAddress := mallUserAddressService.GetMallUserDefaultAddress(token); err != nil {
		global.GVA_LOG.Error("获取地址失败", zap.Error(err))
		response.FailWithMessage("获取地址失败:"+err.Error(), c)
	} else {
		response.OkWithData(userAddress, c)
	}
}

func (m *MallUserAddressApi) DeleteUserAddress(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("addressId"))
	token := c.GetHeader("token")
	if err := mallUserAddressService.DeleteUserAddress(token, id); err != nil {
		global.GVA_LOG.Error("删除用户地址失败", zap.Error(err))
		response.FailWithMessage("删除用户地址失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除用户地址成功", c)
}
