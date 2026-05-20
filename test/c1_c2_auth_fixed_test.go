package test

// C1/C2 修复验证: 路由认证中间件
// 运行: go test ./test/ -v -timeout 120s -count=1 -run TestFix_C1C2
//
// 正向: 无token访问管理接口应返回认证错误(非200)
// 反向: 有token时正常操作(如果有管理token的话)
// 修复内容: manage_goods_info.go 和 manage_index_config.go 添加 AdminJWTAuth()

import (
	"testing"
)

// TestFix_C1_GoodsAuthRequired 验证: 商品管理接口现在需要认证
func TestFix_C1_GoodsAuthRequired(t *testing.T) {
	t.Run("正向_无token应拒绝_商品列表", func(t *testing.T) {
		resp := doReq(t, "GET", "/manage-api/v1/goods/list", nil, "")
		r := parseResp(t, resp)
		if r.ResultCode == 416 {
			t.Logf("[C1 修复确认] 商品列表无token返回 %d(未登录), 认证中间件生效", r.ResultCode)
		} else if r.ResultCode == 200 {
			t.Errorf("[C1 未修复] 无token仍能获取商品列表, resultCode=200")
		} else {
			t.Logf("[C1] 返回码: %d, msg: %s", r.ResultCode, r.Message)
		}
	})

	t.Run("正向_无token应拒绝_创建商品", func(t *testing.T) {
		body := map[string]interface{}{"goodsName": "hack", "goodsIntro": "test"}
		resp := doReq(t, "POST", "/manage-api/v1/goods", body, "")
		r := parseResp(t, resp)
		if r.ResultCode == 416 {
			t.Logf("[C1 修复确认] 创建商品无token返回 %d(未登录), 认证中间件生效", r.ResultCode)
		} else if r.ResultCode == 200 {
			t.Errorf("[C1 未修复] 无token仍能创建商品, resultCode=200")
		} else {
			t.Logf("[C1] 返回码: %d, msg: %s", r.ResultCode, r.Message)
		}
	})

	t.Run("正向_无token应拒绝_删除商品", func(t *testing.T) {
		body := map[string]interface{}{"goodsId": 99999}
		resp := doReq(t, "DELETE", "/manage-api/v1/deleteMallGoodsInfo", body, "")
		r := parseResp(t, resp)
		if r.ResultCode == 416 {
			t.Logf("[C1 修复确认] 删除商品无token返回 %d(未登录), 认证中间件生效", r.ResultCode)
		} else if r.ResultCode == 200 {
			t.Errorf("[C1 未修复] 无token仍能删除商品, resultCode=200")
		} else {
			t.Logf("[C1] 返回码: %d, msg: %s", r.ResultCode, r.Message)
		}
	})
}

// TestFix_C2_IndexConfigAuthRequired 验证: 首页配置接口现在需要认证
func TestFix_C2_IndexConfigAuthRequired(t *testing.T) {
	t.Run("正向_无token应拒绝_配置列表", func(t *testing.T) {
		resp := doReq(t, "GET", "/manage-api/v1/indexConfigs", nil, "")
		r := parseResp(t, resp)
		if r.ResultCode == 416 {
			t.Logf("[C2 修复确认] 首页配置无token返回 %d(未登录), 认证中间件生效", r.ResultCode)
		} else if r.ResultCode == 200 {
			t.Errorf("[C2 未修复] 无token仍能获取首页配置, resultCode=200")
		} else {
			t.Logf("[C2] 返回码: %d, msg: %s", r.ResultCode, r.Message)
		}
	})

	t.Run("正向_无token应拒绝_创建配置", func(t *testing.T) {
		body := map[string]interface{}{"configName": "hack", "configType": 1}
		resp := doReq(t, "POST", "/manage-api/v1/indexConfigs", body, "")
		r := parseResp(t, resp)
		if r.ResultCode == 416 {
			t.Logf("[C2 修复确认] 创建配置无token返回 %d(未登录), 认证中间件生效", r.ResultCode)
		} else if r.ResultCode == 200 {
			t.Errorf("[C2 未修复] 无token仍能创建配置, resultCode=200")
		} else {
			t.Logf("[C2] 返回码: %d, msg: %s", r.ResultCode, r.Message)
		}
	})
}
