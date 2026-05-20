# mall-server 安全漏洞清单

> 来源: 黑盒测试 + 白盒代码审计, 测试文件位于 test/ 目录
> 运行: `go test ./test/ -v -timeout 120s -count=1`

---

## C1: 商品管理接口无认证

- **严重程度**: 严重
- **源码**: `router/manage/manage_goods_info.go` 路由组缺少 `AdminJWTAuth()` 中间件
- **对比**: `router/manage/manage_carousel.go` 正确使用了 `.Use(middleware.AdminJWTAuth())`

### 漏洞原理

商品管理的增删改查接口属于后台管理功能, 路由前缀为 `/manage-api/v1/goods/`.
正常情况下, 所有 `/manage-api/` 路由应受 `AdminJWTAuth()` 中间件保护, 要求管理员登录后才能操作.
但商品路由组在注册时遗漏了该中间件, 导致任何人无需登录即可:

1. **GET** `/manage-api/v1/goods/list` -- 获取全部商品数据
2. **POST** `/manage-api/v1/goods` -- 创建商品(可注入钓鱼商品)
3. **PUT** `/manage-api/v1/goods` -- 修改商品(可篡改价格/库存)
4. **DELETE** `/manage-api/v1/deleteMallGoodsInfo` -- 删除商品

### 攻击链

攻击者无需任何认证, 直接调用后台管理接口:
1. 读取商品列表 -- 获取所有商品信息(价格/库存/分类)
2. 修改商品价格 -- 将高价商品改为1元
3. 配合 C3(支付绕过) -- 下单后直接调 paySuccess 实现0元购

### 测试结果

- C1_List: 通过 -- 无需后台管理员登录, 直接获取商品列表
- C1_Create: 通过 -- 无需后台管理员登录, 请求到达业务逻辑层
- C1_Update: 通过 -- 无需后台管理员登录, 请求到达业务逻辑层
- C1_Delete: 通过 -- 无需后台管理员登录, 直接删除商品

---

## C2: 首页配置接口无认证

- **严重程度**: 严重
- **源码**: `router/manage/manage_index_config.go` 路由组缺少 `AdminJWTAuth()` 中间件
- **与 C1 同源**: 路由组定义时遗漏了 `.Use(middleware.AdminJWTAuth())`

### 漏洞原理

首页配置(推荐位/热门商品/新品上线等)属于后台管理功能.
路由组注册时未添加认证中间件, 导致任何人可以:

1. **GET** `/manage-api/v1/indexConfigs` -- 读取首页配置(了解推荐逻辑)
2. **POST** `/manage-api/v1/indexConfigs` -- 创建配置(将恶意商品推到首页)
3. **DELETE** `/manage-api/v1/indexConfigs/delete` -- 删除配置(移除正常推荐)

### 攻击链

配合 C1 形成完整攻击:
1. C1 创建恶意商品(钓鱼链接/虚假价格)
2. C2 将该商品推到首页推荐位
3. 普通用户浏览商城首页看到推荐, 点击购买

### 测试结果

- C2_List: 通过 -- 无需后台管理员登录, 直接读取首页配置
- C2_Create: 通过 -- 无需后台管理员登录, 请求到达业务逻辑层
- C2_Delete: 通过 -- 无需后台管理员登录, 直接删除首页配置

---

## C3: 支付接口绕过(跨账户支付)

- **严重程度**: 严重
- **源码**: `service/mall/mall_order.go:111-126` PaySuccess 函数

### 漏洞原理

PaySuccess 函数签名: `PaySuccess(orderNo string, payType int)`
- 无 userId/token 参数, 不校验订单归属
- 直接通过 orderNo 查询订单并标记为已支付
- 无支付回调验证, 无金额校验, 无第三方支付网关对接

任何登录用户只要知道订单号, 就能调用 `/api/v1/paySuccess?orderNo=xxx&payType=1` 将任意订单标记为已支付.

### 攻击链

1. [用户A] 注册 -> 登录 -> 下单(获得 orderNo)
2. [用户B] 注册 -> 登录 -> 用A的 orderNo 调用 paySuccess
3. [结果] 用户B成功支付了用户A的订单, 整个过程无需真实付款

配合 C1 可实现0元购:
1. C1 修改商品价格为1分
2. 下单购买
3. 直接调 paySuccess 标记已支付

### 测试结果

- TestC3_PaySuccessNoOwnership: 通过 -- 攻击者成功支付了受害者的订单

---

## H1: 密码无盐 MD5 存储

- **严重程度**: 高
- **源码**: `utils/md5.go` MD5V 函数

### 漏洞原理

```go
func MD5V(str []byte, b ...byte) string {
    h := md5.New()
    h.Write(str)
    return hex.EncodeToString(h.Sum(b))  // 无 salt, 相同密码哈希相同
}
```

密码哈希流程: 明文 -> 标准 MD5 -> 存储. 无 salt 意味着:

1. **相同密码产生相同哈希** -- 可通过彩虹表秒级还原
2. **常见密码已知** -- `123456` -> `e10adc3949ba59abbe56e057f20f883e` 是公开数据库中的已知值
3. **批量破解** -- 数据库泄露后, 所有用户密码可通过 cmd5.org / crackstation.net 等服务批量还原

### 测试结果

- TestH1_MD5NoSalt: 通过 -- 相同密码两次哈希完全相同, 证明无 salt
- TestH1_CommonPasswordRainbow: 通过 -- 常见密码 MD5 与公开彩虹表一致

---

## H2: CORS Origin 反射 + Credentials=true

- **严重程度**: 高
- **源码**: `middleware/cors.go:12-13`

### 漏洞原理

```go
c.Header("Access-Control-Allow-Origin", origin)       // 直接反射请求的 Origin
c.Header("Access-Control-Allow-Credentials", "true")  // 允许携带 Cookie
```

CORS 中间件直接将请求的 `Origin` 头原样返回到响应的 `Access-Control-Allow-Origin`, 且设置 `Credentials: true`.
没有白名单过滤, 任意 Origin 都被接受.

### 攻击场景

1. 攻击者部署恶意页面 evil.com
2. 受害者已登录商城, 浏览器存有认证信息
3. 受害者访问 evil.com -> 页面中的 JS 向商城发起跨域请求
4. 服务端返回 `Allow-Origin: evil.com` + `Credentials: true`
5. 浏览器允许 JS 读取响应 -> 攻击者获取用户数据

注: 本项目 token 通过 HTTP Header 传递而非 Cookie, 实际 CSRF 风险略低. 但 CORS 配置错误仍可能配合 XSS 等漏洞利用.

### 测试结果

- TestH2_CORSReflectOrigin: 通过 -- 恶意 Origin 被直接反射
- TestH2_CORSAllowAnyOrigin: 通过 -- 4/4 个恶意 Origin 全部被反射

---

## H4: 订单创建无事务保护(竞态条件)

- **严重程度**: 高
- **源码**: `service/mall/mall_order.go:21-108` SaveOrder 函数

### 漏洞原理

SaveOrder 函数的数据库操作链:

```
1. 查询购物车项(SELECT)
2. 检查库存(SELECT stockNum)
3. 计算总价
4. 扣减库存(UPDATE stockNum = stockNum - count)  -- 先读后写, TOCTOU 竞态
5. 创建订单(INSERT)
6. 清空购物车(DELETE)
```

以上 6 步全部是独立 DB 操作, **无 transaction 包裹**.

库存扣减使用"先读后写"模式: `SELECT stockNum` -> 计算新值 -> `UPDATE`, 这是典型的 TOCTOU(Time of Check to Time of Use) 竞态条件.

### 攻击场景

**场景1: 购物车重复消费**
1. 用户添加购物车(1个商品)
2. 并发发送2个下单请求(同一个 cartItemId)
3. 两个请求同时读到同一个购物车项 -> 都成功下单 -> 购物车被重复消费

**场景2: 库存超卖**
1. 商品库存剩余1个
2. 两个用户同时下单
3. 两个请求同时读到 stockNum=1 -> 都判断库存充足 -> 都执行 UPDATE -> 库存变为负数

**场景3: 部分失败数据不一致**
1. 库存扣减成功但订单创建失败 -> 库存减少了但没有对应订单
2. 购物车清空成功但订单创建失败 -> 购物车丢失但没有订单

### 测试结果

- TestH4_OrderRaceCondition: 通过 -- 2个并发下单同时成功, 购物车被重复消费
- TestH4_StockCheckThenWrite: 通过 -- 并发下单后库存数据记录

---

## M1: SaveOrder 验证失败未 return(纯白盒发现)

- **严重程度**: 中
- **源码**: `api/v1/mall/mall_order.go:19-21`
- **发现方式**: 白盒代码审计

### 漏洞原理

```go
if err := utils.Verify(saveOrderParam, utils.SaveOrderParamVerify); err != nil {
    response.FailWithMessage(err.Error(), c)
    // !! 缺少 return !! 验证失败后代码继续执行
}
token := c.GetHeader("token")
// ... 继续执行数据库查询
```

验证函数 `utils.Verify` 检测到无效参数后, 调用 `response.FailWithMessage` 写入错误响应, 但没有 `return`.
代码继续执行后续的数据库查询和订单创建逻辑.

### 黑盒测试限制

Gin 框架的 `c.JSON()` 只有第一次调用生效. 客户端只能看到 Verify 返回的 `resultCode=500` 错误.
无法从 HTTP 响应区分"验证拦截后 return 了"还是"验证拦截了但代码继续执行".
此漏洞需要白盒代码审计确认.

### 测试结果

- TestM1_EmptyCartItems: 通过(仅记录接口行为, 白盒结论: 缺少 return)

---

## M2: ShouldBindJSON 错误被忽略

- **严重程度**: 中
- **源码**: 多个 handler 使用 `ShouldBindJSON` 但不检查错误
- **背景**: commit 9e8090e 从 `c.BindJSON()` 改为 `c.ShouldBindJSON()`, 但未处理返回的错误

### 漏洞原理

```go
var saveOrderParam mallReq.SaveOrderParam
_ = c.ShouldBindJSON(&saveOrderParam)  // 错误被丢弃
```

当客户端发送非法 JSON(如 `this is not json {{{`)时:
1. `ShouldBindJSON` 返回错误, `saveOrderParam` 保持零值
2. 代码不检查错误, 继续用零值结构体执行业务逻辑
3. 接口返回 HTTP 200(因为业务逻辑可能正常处理了零值), 而不是 HTTP 400

### 影响范围

5/5 个接口存在此问题:
- 用户注册 POST `/api/v1/user/register`
- 用户登录 POST `/api/v1/user/login`
- 创建商品 POST `/manage-api/v1/goods`
- 创建首页配置 POST `/manage-api/v1/indexConfigs`
- 创建轮播图 POST `/manage-api/v1/carousels`

### 测试结果

- TestM2_InvalidJSON: 通过 -- 5/5 个接口接收非法 JSON 后返回 HTTP 200

---

## 漏洞汇总

| 编号 | 漏洞 | 严重程度 | 类型 | 确认方式 |
|------|------|----------|------|----------|
| C1 | 商品管理接口无认证 | 严重 | 认证缺失 | 黑盒 |
| C2 | 首页配置接口无认证 | 严重 | 认证缺失 | 黑盒 |
| C3 | 支付接口绕过 | 严重 | 业务逻辑 | 黑盒 |
| H1 | 密码无盐 MD5 | 高 | 密码学 | 黑盒 |
| H2 | CORS Origin 反射 | 高 | 配置错误 | 黑盒 |
| H4 | 订单竞态条件 | 高 | 并发安全 | 黑盒 |
| M1 | 验证失败未 return | 中 | 代码缺陷 | 白盒 |
| M2 | JSON 绑定错误忽略 | 中 | 输入校验 | 黑盒 |
