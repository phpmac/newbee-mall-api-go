package test

// C3 修复验证: 支付接口归属校验
// 运行: go test ./test/ -v -timeout 120s -count=1 -run TestFix_C3
//
// 正向: 用户只能支付自己的订单
// 反向: 跨账户支付应被拒绝
// 修复内容: PaySuccess 添加 token 参数和 userId 归属校验

import (
	"encoding/json"
	"testing"
)

// TestFix_C3_PaySuccessOwnership 验证: 支付接口现在校验订单归属
func TestFix_C3_PaySuccessOwnership(t *testing.T) {
	// 用户A注册+登录
	userA := uniqueName("payA")
	tokenA := registerAndLogin(t, userA, "password123")
	addrA := ensureAddress(t, tokenA)

	// 用户B注册+登录
	userB := uniqueName("payB")
	tokenB := registerAndLogin(t, userB, "password456")

	// 用户A下单
	cartA := addCartItem(t, tokenA, 10902, 1)
	orderBody := map[string]interface{}{"cartItemIds": []int{cartA}, "addressId": addrA}
	resp := doReq(t, "POST", "/api/v1/saveOrder", orderBody, tokenA)
	r := parseResp(t, resp)
	if r.ResultCode != 200 {
		t.Fatalf("用户A下单失败: %s", r.Message)
	}
	var orderNo string
	if err := json.Unmarshal(r.Data, &orderNo); err != nil {
		t.Fatalf("无法获取订单号: %v, data: %s", err, string(r.Data))
	}
	t.Logf("  用户A的订单号: %s", orderNo)

	// 反向测试: 用户B尝试支付用户A的订单(应被拒绝)
	t.Run("反向_跨账户支付应被拒绝", func(t *testing.T) {
		resp := doReq(t, "GET", "/api/v1/paySuccess?orderNo="+orderNo+"&payType=1", nil, tokenB)
		r := parseResp(t, resp)
		if r.ResultCode == 200 {
			t.Errorf("[C3 未修复] 用户B成功支付了用户A的订单!")
		} else {
			t.Logf("[C3 修复确认] 跨账户支付被拒绝: code=%d, msg=%s", r.ResultCode, r.Message)
		}
	})

	// 正向测试: 用户A支付自己的订单(应成功)
	t.Run("正向_本人支付应成功", func(t *testing.T) {
		resp := doReq(t, "GET", "/api/v1/paySuccess?orderNo="+orderNo+"&payType=1", nil, tokenA)
		r := parseResp(t, resp)
		if r.ResultCode == 200 {
			t.Logf("[C3 修复确认] 本人支付成功: code=%d", r.ResultCode)
		} else {
			t.Errorf("[C3] 本人支付失败: code=%d, msg=%s", r.ResultCode, r.Message)
		}
	})
}

// TestFix_C3_PaySuccessNoAuth 验证: 无登录态调支付接口应失败
func TestFix_C3_PaySuccessNoAuth(t *testing.T) {
	t.Run("反向_无token支付应被拒绝", func(t *testing.T) {
		resp := doReq(t, "GET", "/api/v1/paySuccess?orderNo=12345&payType=1", nil, "")
		r := parseResp(t, resp)
		if r.ResultCode == 200 {
			t.Errorf("[C3 未修复] 无token也能支付!")
		} else {
			t.Logf("[C3 修复确认] 无token支付被拒绝: code=%d, msg=%s", r.ResultCode, r.Message)
		}
	})
}
