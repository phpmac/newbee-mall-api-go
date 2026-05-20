package test

// 汇总测试: 对比有认证 vs 无认证的接口行为差异
// 运行: go test ./test/ -v -timeout 120s -count=1 -run TestSummary
// 用于验证漏洞报告中关于认证中间件遗漏的判断
//
// 对比:
//   轮播图(有AdminJWTAuth) -> 应返回非200
//   商品列表(无AdminJWTAuth) -> 可能返回200(漏洞)
//   商品分类(有AdminJWTAuth) -> 应返回非200
//   首页配置(无AdminJWTAuth) -> 可能返回200(漏洞)

import (
	"testing"
)

func TestSummary_AuthComparison(t *testing.T) {
	t.Run("有认证_轮播图", func(t *testing.T) {
		resp := doReq(t, "GET", "/manage-api/v1/carousels", nil, "")
		r := parseResp(t, resp)
		t.Logf("轮播图(有AdminJWTAuth): code=%d, msg=%s", r.ResultCode, r.Message)
		if r.ResultCode == 200 {
			t.Logf("  [!] 有认证的接口也返回200, 可能是空列表而非认证通过")
		}
	})

	t.Run("无认证_商品", func(t *testing.T) {
		resp := doReq(t, "GET", "/manage-api/v1/goods/list", nil, "")
		r := parseResp(t, resp)
		t.Logf("商品列表(无AdminJWTAuth): code=%d, msg=%s", r.ResultCode, r.Message)
		if r.ResultCode == 200 {
			t.Logf("  [确认] 无认证也能读取商品数据")
		}
	})

	t.Run("有认证_商品分类", func(t *testing.T) {
		resp := doReq(t, "GET", "/manage-api/v1/categories", nil, "")
		r := parseResp(t, resp)
		t.Logf("商品分类(有AdminJWTAuth): code=%d, msg=%s", r.ResultCode, r.Message)
		if r.ResultCode == 200 {
			t.Logf("  [!] 有认证的接口也返回200, 可能是空列表而非认证通过")
		}
	})

	t.Run("无认证_首页配置", func(t *testing.T) {
		resp := doReq(t, "GET", "/manage-api/v1/indexConfigs", nil, "")
		r := parseResp(t, resp)
		t.Logf("首页配置(无AdminJWTAuth): code=%d, msg=%s", r.ResultCode, r.Message)
		if r.ResultCode == 200 {
			t.Logf("  [确认] 无认证也能读取首页配置")
		}
	})
}
