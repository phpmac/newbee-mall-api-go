package test

// H2: CORS 反射 Origin + Credentials=true
// 运行: go test ./test/ -v -timeout 120s -count=1 -run TestH2
//
// 漏洞根因: middleware/cors.go:12-13
//   c.Header("Access-Control-Allow-Origin", origin)       // 直接反射请求的Origin
//   c.Header("Access-Control-Allow-Credentials", "true")  // 允许携带Cookie
//
// 攻击链:
//   1. 攻击者部署恶意页面 evil.com, 包含JS代码向 localhost:8888 发请求
//   2. 受害者已登录商城, 浏览器存有 token Cookie
//   3. 受害者访问 evil.com -> JS发起跨域请求 -> 浏览器携带 Cookie
//   4. 服务端返回 Access-Control-Allow-Origin: evil.com + Credentials: true
//   5. 浏览器允许 JS 读取响应 -> 攻击者获取用户数据/执行操作
//
// 注: 本项目 token 通过 HTTP Header 传递而非 Cookie, 实际 CSRF 风险略低
// 但 CORS 配置错误仍可能导致其他攻击(如结合 XSS 窃取 token)

import (
	"net/http"
	"testing"
)

// TestH2_CORSReflectOrigin 验证: 服务端直接反射恶意 Origin
// 闭环: 发送恶意Origin -> 检查响应头是否原样返回 -> 确认CORS配置错误
func TestH2_CORSReflectOrigin(t *testing.T) {
	evilOrigin := "https://evil-attacker.com"

	req, _ := http.NewRequest("GET", baseURL+"/health", nil)
	req.Header.Set("Origin", evilOrigin)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	allowOrigin := resp.Header.Get("Access-Control-Allow-Origin")
	allowCreds := resp.Header.Get("Access-Control-Allow-Credentials")

	t.Logf("  请求Origin: %s", evilOrigin)
	t.Logf("  响应Allow-Origin: %s", allowOrigin)
	t.Logf("  响应Allow-Credentials: %s", allowCreds)

	if allowOrigin == evilOrigin {
		t.Logf("[H2 确认] CORS 直接反射恶意 Origin: %s", allowOrigin)
		t.Logf("  源码: middleware/cors.go:12 c.Header(\"Access-Control-Allow-Origin\", origin)")
	} else if allowOrigin == "*" {
		t.Logf("[H2 确认] CORS 允许通配符 Origin: *")
	} else if allowOrigin == "" {
		t.Errorf("[H2 未确认] 未返回 Allow-Origin (可能已修复)")
	} else {
		t.Errorf("[H2 未确认] Allow-Origin: %s (可能已白名单)", allowOrigin)
	}

	// 加重: 反射Origin + Credentials=true = 完整CSRF条件
	if allowCreds == "true" && (allowOrigin == evilOrigin || allowOrigin == "*") {
		t.Logf("[H2 加重] 反射Origin + Credentials=true, 可构造 CSRF 攻击")
		t.Logf("  源码: middleware/cors.go:13 c.Header(\"Access-Control-Allow-Credentials\", \"true\")")
	}
}

// TestH2_CORSAllowAnyOrigin 验证: 任意 Origin 都被接受
// 闭环: 发送多个不同Origin -> 全部被反射 -> 确认无白名单过滤
func TestH2_CORSAllowAnyOrigin(t *testing.T) {
	origins := []string{
		"https://evil1.com",
		"https://evil2.net",
		"null",
		"http://localhost:9999",
	}

	reflected := 0
	for _, origin := range origins {
		req, _ := http.NewRequest("GET", baseURL+"/health", nil)
		req.Header.Set("Origin", origin)
		resp, _ := http.DefaultClient.Do(req)
		allowOrigin := resp.Header.Get("Access-Control-Allow-Origin")
		resp.Body.Close()

		if allowOrigin == origin {
			reflected++
			t.Logf("  Origin %s -> 反射: %s", origin, allowOrigin)
		} else {
			t.Logf("  Origin %s -> 未反射: %s", origin, allowOrigin)
		}
	}

	if reflected == len(origins) {
		t.Logf("[H2 确认] %d/%d 个Origin全部被反射, 无任何白名单过滤", reflected, len(origins))
	} else if reflected > 0 {
		t.Logf("[H2] %d/%d 个Origin被反射", reflected, len(origins))
	}
}
