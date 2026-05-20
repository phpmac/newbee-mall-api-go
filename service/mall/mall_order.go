package mall

import (
	"errors"
	"github.com/jinzhu/copier"
	"github.com/web3-mall/mall-server/global"
	"github.com/web3-mall/mall-server/model/common"
	"github.com/web3-mall/mall-server/model/common/enum"
	"github.com/web3-mall/mall-server/model/mall"
	mallRes "github.com/web3-mall/mall-server/model/mall/response"
	"github.com/web3-mall/mall-server/model/manage"
	"github.com/web3-mall/mall-server/utils"
	"gorm.io/gorm"
	"time"
)

type MallOrderService struct {
}

// SaveOrder 保存订单(事务保护)
func (m *MallOrderService) SaveOrder(token string, userAddress mall.MallUserAddress, myShoppingCartItems []mallRes.CartItemResponse) (err error, orderNo string) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户"), orderNo
	}

	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var itemIdList []int
		var goodsIds []int
		for _, cartItem := range myShoppingCartItems {
			itemIdList = append(itemIdList, cartItem.CartItemId)
			goodsIds = append(goodsIds, cartItem.GoodsId)
		}

		if len(itemIdList) == 0 || len(goodsIds) == 0 {
			return errors.New("无购物车数据")
		}

		var newBeeMallGoods []manage.MallGoodsInfo
		tx.Where("goods_id in ?", goodsIds).Find(&newBeeMallGoods)
		for _, mallGoods := range newBeeMallGoods {
			if mallGoods.GoodsSellStatus != enum.GOODS_UNDER.Code() {
				return errors.New("已下架, 无法生成订单")
			}
		}
		newBeeMallGoodsMap := make(map[int]manage.MallGoodsInfo)
		for _, mallGoods := range newBeeMallGoods {
			newBeeMallGoodsMap[mallGoods.GoodsId] = mallGoods
		}
		for _, shoppingCartItemVO := range myShoppingCartItems {
			if _, ok := newBeeMallGoodsMap[shoppingCartItemVO.GoodsId]; !ok {
				return errors.New("购物车数据异常!")
			}
			if shoppingCartItemVO.GoodsCount > newBeeMallGoodsMap[shoppingCartItemVO.GoodsId].StockNum {
				return errors.New("库存不足!")
			}
		}

		// 软删除购物项(并发安全: 只有未删除的行才能被更新)
		delResult := tx.Exec("UPDATE tb_newbee_mall_shopping_cart_item SET is_deleted = 1 WHERE cart_item_id IN ? AND is_deleted = 0", itemIdList)
		if delResult.Error != nil {
			return delResult.Error
		}
		if delResult.RowsAffected == 0 {
			return errors.New("购物车数据异常!")
		}

		// 扣减库存
		for _, cartItem := range myShoppingCartItems {
			result := tx.Exec(
				"UPDATE tb_newbee_mall_goods_info SET stock_num = stock_num - ? WHERE goods_id = ? AND stock_num >= ? AND goods_sell_status = 0",
				cartItem.GoodsCount, cartItem.GoodsId, cartItem.GoodsCount,
			)
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return errors.New("库存不足!")
			}
		}

		// 生成订单号
		orderNo = utils.GenOrderNo()
		priceTotal := 0
		var newBeeMallOrder manage.MallOrder
		newBeeMallOrder.OrderNo = orderNo
		newBeeMallOrder.UserId = userToken.UserId
		for _, newBeeMallShoppingCartItemVO := range myShoppingCartItems {
			priceTotal = priceTotal + newBeeMallShoppingCartItemVO.GoodsCount*newBeeMallShoppingCartItemVO.SellingPrice
		}
		if priceTotal < 1 {
			return errors.New("订单价格异常!")
		}
		newBeeMallOrder.CreateTime = common.JSONTime{Time: time.Now()}
		newBeeMallOrder.UpdateTime = common.JSONTime{Time: time.Now()}
		newBeeMallOrder.TotalPrice = priceTotal
		newBeeMallOrder.ExtraInfo = ""
		if err := tx.Create(&newBeeMallOrder).Error; err != nil {
			return errors.New("订单入库失败!")
		}

		// 生成订单收货地址快照
		var newBeeMallOrderAddress mall.MallOrderAddress
		copier.Copy(&newBeeMallOrderAddress, &userAddress)
		newBeeMallOrderAddress.OrderId = newBeeMallOrder.OrderId
		if err := tx.Create(&newBeeMallOrderAddress).Error; err != nil {
			return err
		}

		// 生成订单项快照
		var newBeeMallOrderItems []manage.MallOrderItem
		for _, newBeeMallShoppingCartItemVO := range myShoppingCartItems {
			var newBeeMallOrderItem manage.MallOrderItem
			copier.Copy(&newBeeMallOrderItem, &newBeeMallShoppingCartItemVO)
			newBeeMallOrderItem.OrderId = newBeeMallOrder.OrderId
			newBeeMallOrderItem.CreateTime = common.JSONTime{Time: time.Now()}
			newBeeMallOrderItems = append(newBeeMallOrderItems, newBeeMallOrderItem)
		}
		if err := tx.Create(&newBeeMallOrderItems).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil && orderNo == "" {
		return err, ""
	}
	return
}

// PaySuccess 支付订单
func (m *MallOrderService) PaySuccess(token string, orderNo string, payType int) (err error) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户")
	}
	var mallOrder manage.MallOrder
	err = global.GVA_DB.Where("order_no = ? and is_deleted=0", orderNo).First(&mallOrder).Error
	if err != nil {
		return errors.New("未查询到订单")
	}
	if mallOrder != (manage.MallOrder{}) {
		if mallOrder.UserId != userToken.UserId {
			return errors.New("禁止该操作!")
		}
		if mallOrder.OrderStatus != 0 {
			return errors.New("订单状态异常!")
		}
		mallOrder.OrderStatus = enum.ORDER_PAID.Code()
		mallOrder.PayType = payType
		mallOrder.PayStatus = 1
		mallOrder.PayTime = common.JSONTime{time.Now()}
		mallOrder.UpdateTime = common.JSONTime{time.Now()}
		err = global.GVA_DB.Save(&mallOrder).Error
	}
	return
}

// FinishOrder 完结订单
func (m *MallOrderService) FinishOrder(token string, orderNo string) (err error) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户")
	}
	var mallOrder manage.MallOrder
	if err = global.GVA_DB.Where("order_no=? and is_deleted = 0", orderNo).First(&mallOrder).Error; err != nil {
		return errors.New("未查询到记录!")
	}
	if mallOrder.UserId != userToken.UserId {
		return errors.New("禁止该操作!")
	}
	mallOrder.OrderStatus = enum.ORDER_SUCCESS.Code()
	mallOrder.UpdateTime = common.JSONTime{time.Now()}
	err = global.GVA_DB.Save(&mallOrder).Error
	return
}

// CancelOrder 关闭订单
func (m *MallOrderService) CancelOrder(token string, orderNo string) (err error) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户")
	}
	var mallOrder manage.MallOrder
	if err = global.GVA_DB.Where("order_no=? and is_deleted = 0", orderNo).First(&mallOrder).Error; err != nil {
		return errors.New("未查询到记录!")
	}
	if mallOrder.UserId != userToken.UserId {
		return errors.New("禁止该操作!")
	}
	if utils.NumsInList(mallOrder.OrderStatus, []int{enum.ORDER_SUCCESS.Code(),
		enum.ORDER_CLOSED_BY_MALLUSER.Code(), enum.ORDER_CLOSED_BY_EXPIRED.Code(), enum.ORDER_CLOSED_BY_JUDGE.Code()}) {
		return errors.New("订单状态异常!")
	}
	mallOrder.OrderStatus = enum.ORDER_CLOSED_BY_MALLUSER.Code()
	mallOrder.UpdateTime = common.JSONTime{time.Now()}
	err = global.GVA_DB.Save(&mallOrder).Error
	return
}

// GetOrderDetailByOrderNo 获取订单详情
func (m *MallOrderService) GetOrderDetailByOrderNo(token string, orderNo string) (err error, orderDetail mallRes.MallOrderDetailVO) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户"), orderDetail
	}
	var mallOrder manage.MallOrder
	if err = global.GVA_DB.Where("order_no=? and is_deleted = 0", orderNo).First(&mallOrder).Error; err != nil {
		return errors.New("未查询到记录!"), orderDetail
	}
	if mallOrder.UserId != userToken.UserId {
		return errors.New("禁止该操作!"), orderDetail
	}
	var orderItems []manage.MallOrderItem
	err = global.GVA_DB.Where("order_id = ?", mallOrder.OrderId).Find(&orderItems).Error
	if len(orderItems) <= 0 {
		return errors.New("订单项不存在!"), orderDetail
	}

	var newBeeMallOrderItemVOS []mallRes.NewBeeMallOrderItemVO
	copier.Copy(&newBeeMallOrderItemVOS, &orderItems)
	copier.Copy(&orderDetail, &mallOrder)
	_, OrderStatusStr := enum.GetNewBeeMallOrderStatusEnumByStatus(orderDetail.OrderStatus)
	_, payTapStr := enum.GetNewBeeMallOrderStatusEnumByStatus(orderDetail.PayType)
	orderDetail.OrderStatusString = OrderStatusStr
	orderDetail.PayTypeString = payTapStr
	orderDetail.NewBeeMallOrderItemVOS = newBeeMallOrderItemVOS

	return
}

// MallOrderListBySearch 搜索订单
func (m *MallOrderService) MallOrderListBySearch(token string, pageNumber int, status string) (err error, list []mallRes.MallOrderResponse, total int64) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户"), list, total
	}
	var newBeeMallOrders []manage.MallOrder
	db := global.GVA_DB.Model(&newBeeMallOrders)

	if status != "" {
		db.Where("order_status = ?", status)
	}
	err = db.Where("user_id =? and is_deleted=0", userToken.UserId).Count(&total).Error
	offset := 5 * (pageNumber - 1)
	err = db.Offset(offset).Order(" order_id desc").Find(&newBeeMallOrders).Error

	var orderListVOS []mallRes.MallOrderResponse
	if total > 0 {
		copier.Copy(&orderListVOS, &newBeeMallOrders)
		for _, newBeeMallOrderListVO := range orderListVOS {
			_, statusStr := enum.GetNewBeeMallOrderStatusEnumByStatus(newBeeMallOrderListVO.OrderStatus)
			newBeeMallOrderListVO.OrderStatusString = statusStr
		}
		var orderIds []int
		for _, order := range newBeeMallOrders {
			orderIds = append(orderIds, order.OrderId)
		}
		var orderItems []manage.MallOrderItem
		if len(orderIds) > 0 {
			global.GVA_DB.Where("order_id in ?", orderIds).Find(&orderItems)
			itemByOrderIdMap := make(map[int][]manage.MallOrderItem)
			for _, orderItem := range orderItems {
				itemByOrderIdMap[orderItem.OrderId] = []manage.MallOrderItem{}
			}
			for k, v := range itemByOrderIdMap {
				for _, orderItem := range orderItems {
					if k == orderItem.OrderId {
						v = append(v, orderItem)
					}
					itemByOrderIdMap[k] = v
				}
			}
			for _, newBeeMallOrderListVO := range orderListVOS {
				if _, ok := itemByOrderIdMap[newBeeMallOrderListVO.OrderId]; ok {
					orderItemListTemp := itemByOrderIdMap[newBeeMallOrderListVO.OrderId]
					var newBeeMallOrderItemVOS []mallRes.NewBeeMallOrderItemVO
					copier.Copy(&newBeeMallOrderItemVOS, &orderItemListTemp)
					newBeeMallOrderListVO.NewBeeMallOrderItemVOS = newBeeMallOrderItemVOS
					_, OrderStatusStr := enum.GetNewBeeMallOrderStatusEnumByStatus(newBeeMallOrderListVO.OrderStatus)
					newBeeMallOrderListVO.OrderStatusString = OrderStatusStr
					list = append(list, newBeeMallOrderListVO)
				}
			}
		}
	}
	return err, list, total
}
