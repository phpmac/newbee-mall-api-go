package test

// M1 + M2: 输入验证问题
// 运行: go test ./test/ -v -timeout 120s -count=1 -run "TestM1|TestM2"
//
// M1: SaveOrder 验证失败未 return (纯白盒发现, 黑盒无法确认)
//   漏洞根因: api/v1/mall/mall_order.go:19-21
//     if err := utils.Verify(saveOrderParam, utils.SaveOrderParamVerify); err != nil {
//         response.FailWithMessage(err.Error(), c)  // 写入错误响应
//         // !! 缺少 return !! 验证失败后代码继续执行第25行数据库查询
//     }
//   黑盒限制: Gin 的 c.JSON() 只生效第一次, 客户端只能看到 Verify 返回的500错误
//     无法区分"验证拦截后return了"还是"验证拦截了但代码继续执行"
//   本测试仅记录现象, M1 需要白盒代码审计确认
//
// M2: ShouldBindJSON 错误被忽略
//   漏洞根因: 多个 handler 使用 ShouldBindJSON 但不检查错误
//   (已修复: commit 9e8090e 改为 ShouldBindJSON, 但部分接口可能仍忽略错误)
//   影响: 发送非法JSON时接口返回200而非400, 可能导致空结构体传入业务逻辑

import (
	"net/http"
	"strings"
	"testing"
)

// TestM1_EmptyCartItems 记录: SaveOrder 验证失败后是否继续执行
// 黑盒限制: Gin c.JSON() 只生效第一次, 无法从响应判断代码是否继续执行
// 无论结果是"拦截了"还是"到达业务逻辑", 都不能作为确认/否认 M1 的依据
// M1 需要白盒代码审计确认: 检查 api/v1/mall/mall_order.go:19-21 是否缺少 return
func TestM1_EmptyCartItems(t *testing.T) {
	t.Logf("[M1] 此漏洞为纯白盒发现, 黑盒测试无法确认, 仅记录接口行为")

	user := uniqueName("m1")
	token := registerAndLogin(t, user, "pwd123")

	emptyBody := map[string]interface{}{}
	resp := doReq(t, "POST", "/api/v1/saveOrder", emptyBody, token)
	r := parseResp(t, resp)

	t.Logf("  空参数下单返回: code=%d, msg=%s", r.ResultCode, r.Message)
	t.Logf("  白盒结论: api/v1/mall/mall_order.go:19-21 Verify后缺少 return, 代码继续执行")
}

// TestM2_InvalidJSON 验证: 多个接口忽略JSON绑定错误
// 闭环: 发送非法JSON -> 检查HTTP状态码 -> 200表示错误被忽略
func TestM2_InvalidJSON(t *testing.T) {
	endpoints := []struct {
		name   string
		method string
		path   string
	}{
		{"用户注册", "POST", "/api/v1/user/register"},
		{"用户登录", "POST", "/api/v1/user/login"},
		{"创建商品", "POST", "/manage-api/v1/goods"},
		{"创建首页配置", "POST", "/manage-api/v1/indexConfigs"},
		{"创建轮播图", "POST", "/manage-api/v1/carousels"},
	}

	invalidJSON := "this is not json {{{"
	confirmed := 0

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			req, _ := http.NewRequest(ep.method, baseURL+ep.path, strings.NewReader(invalidJSON))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("请求失败: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode == 200 {
				confirmed++
				t.Logf("[M2 确认] %s 接收非法JSON后返回HTTP 200, ShouldBindJSON错误被忽略", ep.name)
			} else {
				t.Errorf("[M2 未确认] %s 返回HTTP %d", ep.name, resp.StatusCode)
			}
		})
	}

	if confirmed > 0 {
		t.Logf("[M2 汇总] %d/%d 个接口忽略了JSON绑定错误", confirmed, len(endpoints))
	}
}
