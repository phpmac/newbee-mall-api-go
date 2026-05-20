## 概述

我们对 newbee-mall-api-go 进行了完整的安全审计, 发现除已报告的 C1(商品接口权限缺失, #15-#18) 和 C2(配置接口权限缺失, #19-#23) 之外, 还存在 **5 项未被公开的业务逻辑层面问题**.

Issue #15-#23 仅覆盖了路由层面的访问控制缺失, 以下涉及业务逻辑层, 影响更严重.

---

## C3 [Critical]: 支付接口可被任意用户操作

**源码位置**: `service/mall/mall_order.go` `PaySuccess` 方法

```go
func (m *MallOrderService) PaySuccess(orderNo string, payType int) (err error) {
    var mallOrder manage.MallOrder
    err = global.GVA_DB.Where("order_no = ? and is_deleted=0 ", orderNo).First(&mallOrder).Error
    if mallOrder != (manage.MallOrder{}) {
        if mallOrder.OrderStatus != 0 {
            return errors.New("订单状态异常！")
        }
        mallOrder.OrderStatus = enum.ORDER_PAID.Code()
        // ... 直接标记为已支付
    }
    return
}
```

**问题**: 函数签名 `PaySuccess(orderNo string, payType int)` 没有 `token` 或 `userId` 参数, 不校验订单归属. 只要知道 orderNo 就能操作任何人的订单.

**复现步骤**:
1. 用户A 注册 -> 登录 -> 下单 -> 获得 orderNo
2. 用户B 注册 -> 登录 -> 用A的orderNo调用 `GET /api/v1/paySuccess?orderNo=xxx&payType=1`
3. A的订单被标记为已支付, B实现了绕过真实支付

**影响**: 配合C1(篡改商品价格), 可形成完整的0元购链.

**修复方案**: 从 token 中获取当前 userId, 校验订单归属:
```go
func (m *MallOrderService) PaySuccess(token string, orderNo string, payType int) (err error) {
    var userToken mall.MallUserToken
    err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
    if err != nil {
        return errors.New("不存在的用户")
    }
    // 查询订单...
    if mallOrder.UserId != userToken.UserId {
        return errors.New("禁止该操作!")
    }
    // ...
}
```

---

## H1 [High]: 密码使用无盐 MD5 存储

**源码位置**: `utils/md5.go`

```go
func MD5V(str []byte, b ...byte) string {
    h := md5.New()
    h.Write(str)
    return hex.EncodeToString(h.Sum(b))
}
```

**问题**: 密码直接 MD5 哈希, 无 salt, 相同密码产生相同哈希值.

**实际影响**:
- 管理员密码 `123456` -> MD5: `e10adc3949ba59abbe56e057f20f883e` (公开数据库可秒级还原)
- 数据库泄露后, 所有用户密码可批量还原

**修复方案**: 使用 bcrypt 替代:
```go
import "golang.org/x/crypto/bcrypt"

// 注册
hashed, _ := bcrypt.GenerateFromPassword([]byte(md5Password), bcrypt.DefaultCost)

// 登录
err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(inputMD5Password))
```

---

## H2 [High]: CORS 直接反射任意 Origin

**源码位置**: `middleware/cors.go`

```go
c.Header("Access-Control-Allow-Origin", origin)        // 直接反射!
c.Header("Access-Control-Allow-Credentials", "true")   // 允许携带凭据!
```

**问题**: `Allow-Origin` 直接设置为请求的 Origin 值, 任意域名都被允许.

**影响**: 攻击者部署恶意页面, 受害者访问后, 攻击者可跨域读取用户数据.

**修复方案**: 改为配置化白名单:
```go
for _, allowed := range config.AllowOrigins {
    if origin == allowed {
        c.Header("Access-Control-Allow-Origin", origin)
        break
    }
}
```

---

## H4 [High]: 订单创建无事务保护

**源码位置**: `service/mall/mall_order.go` `SaveOrder` 方法

**问题**: 购物车查询/库存检查/库存扣减/订单创建/购物车清空 全部是独立DB操作, 无事务包裹:

```go
// 1. 查询购物车 (无锁)
global.GVA_DB.Where("goods_id in ?", goodsIds).Find(&newBeeMallGoods)

// 2. 软删除购物项 (TOCTOU竞态)
global.GVA_DB.Where("cart_item_id in ?", itemIdList).Updates(...)

// 3. 扣减库存 (先读后写)
global.GVA_DB.Where("goods_id =?", ...).First(&goodsInfo)
global.GVA_DB.Where(...).Updates(manage.MallGoodsInfo{StockNum: goodsInfo.StockNum - ...})

// 4. 创建订单
global.GVA_DB.Save(&newBeeMallOrder)
```

**复现步骤**:
1. 用户添加1个商品到购物车(库存仅1件)
2. 并发发送2个下单请求(同一cartItemId)
3. 两个请求同时读到库存=1 -> 都判断充足 -> 都扣减 -> 库存变为-1

**影响**: 购物车可被重复消费, 库存可被超卖, 任意步骤失败导致数据不一致.

**修复方案**: 整个流程包裹在事务中:
```go
err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
    delResult := tx.Exec(
        "UPDATE ... SET is_deleted = 1 WHERE cart_item_id IN ? AND is_deleted = 0",
        itemIdList,
    )
    if delResult.RowsAffected == 0 {
        return errors.New("购物车数据异常!")
    }
    // 扣减库存(原子操作)...
    // 创建订单...
    return nil
})
```

---

## M1 [Medium]: SaveOrder 验证失败后缺少 return

**源码位置**: `api/v1/mall/mall_order.go`

```go
if err := utils.Verify(saveOrderParam, utils.SaveOrderParamVerify); err != nil {
    response.FailWithMessage(err.Error(), c)
    // 缺少 return!
}
```

**问题**: 验证拦截了但没 return, 代码继续执行后续数据库操作.

**修复**: 在 `FailWithMessage` 后添加 `return`.

---

## M2 [Medium]: ShouldBindJSON 错误被忽略

**源码位置**: `api/v1/mall/mall_order.go` 第18行

```go
_ = c.ShouldBindJSON(&saveOrderParam)  // 错误被忽略!
```

**修复**:
```go
if err := c.ShouldBindJSON(&saveOrderParam); err != nil {
    response.FailWithMessage("参数错误:" + err.Error(), c)
    return
}
```

---

## 汇总

| ID | 严重程度 | 描述 | 官方已有Issue |
|----|---------|------|-------------|
| C3 | Critical | 支付接口可被任意用户操作 | 无 (新发现) |
| H1 | High | 密码无盐MD5存储 | 无 (新发现) |
| H2 | High | CORS反射任意Origin | 无 (新发现) |
| H4 | High | 订单创建无事务保护 | 无 (新发现) |
| M1 | Medium | 验证失败后缺少return | 无 (新发现) |
| M2 | Medium | JSON绑定错误忽略 | #14 (部分相关) |

**关联Issue**: #15 #16 #17 #18 #19 #20 #21 #22 #23
