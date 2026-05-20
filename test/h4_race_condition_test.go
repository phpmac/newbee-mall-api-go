package test

// H4: 订单创建无事务保护 (竞态条件)
// 运行: go test ./test/ -v -timeout 120s -count=1 -run TestH4
//
// 漏洞根因: service/mall/mall_order.go:21-108 SaveOrder 函数
//   - 购物车查询/库存检查/库存扣减/订单创建/购物车清空 全部是独立DB操作
//   - 无 transaction 包裹, 任意步骤失败导致数据不一致
//   - 库存扣减使用 "先读后写" 模式: SELECT stockNum -> 计算新值 -> UPDATE
//     这是典型的 TOCTOU (Time of Check to Time of Use) 竞态

import (
	"fmt"
	"testing"
	"time"
)

// TestH4_OrderRaceCondition 并发下单测试
// 攻击链:
//   1. 用户添加购物车(只有1个商品)
//   2. 并发发送2个下单请求(使用同一个cartItemId)
//   3. 如果两个都成功 -> 购物车被重复消费, 无事务保护
func TestH4_OrderRaceCondition(t *testing.T) {
	user := uniqueName("rc")
	token := registerAndLogin(t, user, "password123")
	addrID := ensureAddress(t, token)

	// 添加购物车
	cartItemID := addCartItem(t, token, 10902, 1)

	// 查当前库存
	goodsData := parseRespRaw(t, doReq(t, "GET", "/api/v1/goods/detail/10902", nil, ""))
	var currentStock float64
	if d, ok := goodsData["data"].(map[string]interface{}); ok {
		if s, ok := d["stockNum"].(float64); ok {
			currentStock = s
		}
	}
	t.Logf("  当前库存: %.0f", currentStock)

	// 并发下单
	type orderResult struct {
		code    int
		message string
	}
	ch := make(chan orderResult, 2)

	for i := 0; i < 2; i++ {
		go func() {
			body := map[string]interface{}{"cartItemIds": []int{cartItemID}, "addressId": addrID}
			resp := doReq(t, "POST", "/api/v1/saveOrder", body, token)
			r := parseResp(t, resp)
			ch <- orderResult{r.ResultCode, r.Message}
		}()
	}

	results := make([]orderResult, 0, 2)
	for i := 0; i < 2; i++ {
		select {
		case r := <-ch:
			results = append(results, r)
		case <-time.After(10 * time.Second):
			t.Log("  并发请求超时")
		}
	}

	successCount := 0
	for _, r := range results {
		if r.code == 200 {
			successCount++
		}
		t.Logf("  并发下单结果: code=%d, msg=%s", r.code, r.message)
	}

	if successCount > 1 {
		t.Logf("[H4 确认] %d个并发下单同时成功! 购物车可被重复消费, 无事务保护", successCount)
		t.Logf("  源码: service/mall/mall_order.go:21-108 SaveOrder 无 transaction")
	} else if successCount == 1 {
		t.Logf("[H4] 1个成功1个失败, 购物车幂等性靠数据库层勉强保住")
		t.Logf("[H4 补充] 无事务的具体风险: 购车项已删但订单创建失败时, 数据不一致")
	}
}

// TestH4_StockCheckThenWrite 验证: 库存扣减使用"先读后写"模式
// 闭环: 并发读取同一商品库存 -> 同时计算新值 -> 更新 -> 检查最终库存是否正确
func TestH4_StockCheckThenWrite(t *testing.T) {
	// 先获取当前库存作为基准
	goodsData := parseRespRaw(t, doReq(t, "GET", "/api/v1/goods/detail/10902", nil, ""))
	var stockBefore float64
	if d, ok := goodsData["data"].(map[string]interface{}); ok {
		if s, ok := d["stockNum"].(float64); ok {
			stockBefore = s
		}
	}
	t.Logf("  基准库存: %.0f", stockBefore)

	// 用两个用户各自添加购物车并下单
	type result struct {
		success bool
		msg     string
	}
	ch := make(chan result, 2)

	for i := 0; i < 2; i++ {
		func(idx int) {
			user := uniqueName(fmt.Sprintf("sr%d", idx))
			token := registerAndLogin(t, user, "password123")
			aID := ensureAddress(t, token)
			cartID := addCartItem(t, token, 10902, 1)
			body := map[string]interface{}{"cartItemIds": []int{cartID}, "addressId": aID}
			resp := doReq(t, "POST", "/api/v1/saveOrder", body, token)
			r := parseResp(t, resp)
			ch <- result{r.ResultCode == 200, r.Message}
		}(i)
	}

	var successes int
	for i := 0; i < 2; i++ {
		select {
		case r := <-ch:
			if r.success {
				successes++
			}
			t.Logf("  并发下单[%d]: success=%v, msg=%s", i, r.success, r.msg)
		case <-time.After(15 * time.Second):
			t.Log("  并发请求超时")
		}
	}

	// 重新查询库存
	goodsData2 := parseRespRaw(t, doReq(t, "GET", "/api/v1/goods/detail/10902", nil, ""))
	var stockAfter float64
	if d, ok := goodsData2["data"].(map[string]interface{}); ok {
		if s, ok := d["stockNum"].(float64); ok {
			stockAfter = s
		}
	}

	expectedStock := stockBefore - float64(successes)
	t.Logf("  库存变化: %.0f -> %.0f (期望: %.0f)", stockBefore, stockAfter, expectedStock)

	if stockAfter < 0 {
		t.Logf("[H4 确认] 库存变为负数! 超卖漏洞: %.0f -> %.0f", stockBefore, stockAfter)
	} else if successes == 2 && stockAfter == stockBefore-float64(successes) {
		t.Logf("[H4] 两次下单都成功, 库存正确扣减(%.0f -> %.0f), 但仍无事务保护", stockBefore, stockAfter)
	}
}
