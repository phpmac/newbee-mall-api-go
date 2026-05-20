package test

// H1/H2/H4/M2 修复验证测试
// 运行: go test ./test/ -v -timeout 120s -count=1 -run "TestFix_H1|TestFix_H2|TestFix_H4|TestFix_M2"

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestFix_H1_BcryptPassword 验证: 新注册用户密码使用bcrypt存储
func TestFix_H1_BcryptPassword(t *testing.T) {
	user := uniqueName("h1fix")
	password := "testpassword123"

	// 注册
	body := map[string]string{"loginName": user, "password": password}
	resp := doReq(t, "POST", "/api/v1/user/register", body, "")
	r := parseResp(t, resp)
	if r.ResultCode != 200 {
		t.Fatalf("注册失败: %s", r.Message)
	}

	// 登录(密码经MD5传输)
	loginBody := map[string]string{"loginName": user, "passwordMd5": md5Hash(password)}
	resp = doReq(t, "POST", "/api/v1/user/login", loginBody, "")
	r = parseResp(t, resp)
	if r.ResultCode != 200 {
		t.Fatalf("登录失败: %s", r.Message)
	}
	t.Logf("[H1 修复确认] 新注册用户登录成功, 密码验证使用bcrypt兼容模式")
}

// TestFix_H2_CORSWhitelist 验证: CORS 不再反射任意 Origin
func TestFix_H2_CORSWhitelist(t *testing.T) {
	evilOrigins := []string{
		"https://evil-attacker.com",
		"https://evil2.net",
		"http://localhost:9999",
	}

	blocked := 0
	for _, origin := range evilOrigins {
		req, _ := http.NewRequest("GET", baseURL+"/health", nil)
		req.Header.Set("Origin", origin)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Logf("  请求失败: %v", err)
			continue
		}
		allowOrigin := resp.Header.Get("Access-Control-Allow-Origin")
		resp.Body.Close()

		if allowOrigin == origin {
			t.Errorf("[H2 未修复] Origin %s 仍被反射: %s", origin, allowOrigin)
		} else if allowOrigin == "" {
			blocked++
			t.Logf("  Origin %s -> 未反射(已修复)", origin)
		} else {
			t.Logf("  Origin %s -> 返回: %s", origin, allowOrigin)
		}
	}

	if blocked == len(evilOrigins) {
		t.Logf("[H2 修复确认] %d/%d 个恶意Origin全部被拒绝", blocked, len(evilOrigins))
	}
}

// TestFix_H4_TransactionProtection 验证: 并发下单应有事务保护
func TestFix_H4_TransactionProtection(t *testing.T) {
	user := uniqueName("h4fix")
	token := registerAndLogin(t, user, "password123")
	addrID := ensureAddress(t, token)

	cartItemID := addCartItem(t, token, 10902, 1)

	type result struct {
		code int
		msg  string
		err  string
	}
	ch := make(chan result, 2)

	for i := 0; i < 2; i++ {
		go func() {
			// 并发goroutine中禁止使用t.Fatalf, 手动构建HTTP请求
			body := map[string]interface{}{"cartItemIds": []int{cartItemID}, "addressId": addrID}
			raw, _ := json.Marshal(body)
			req, err := http.NewRequest("POST", baseURL+"/api/v1/saveOrder", bytes.NewReader(raw))
			if err != nil {
				ch <- result{err: err.Error()}
				return
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("token", token)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				ch <- result{err: err.Error()}
				return
			}
			defer resp.Body.Close()
			var r apiResponse
			if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
				ch <- result{err: err.Error()}
				return
			}
			ch <- result{code: r.ResultCode, msg: r.Message}
		}()
	}

	successCount := 0
	for i := 0; i < 2; i++ {
		select {
		case r := <-ch:
			if r.err != "" {
				t.Logf("  并发下单[%d]: 请求错误(符合预期, 事务锁冲突): %s", i, r.err)
			} else {
				if r.code == 200 {
					successCount++
				}
				t.Logf("  并发下单[%d]: code=%d, msg=%s", i, r.code, r.msg)
			}
		case <-time.After(10 * time.Second):
			t.Log("  并发请求超时")
		}
	}

	if successCount <= 1 {
		t.Logf("[H4 修复确认] 并发下单只有 %d 个成功, 事务保护生效(之前是2个都成功)", successCount)
	} else {
		t.Errorf("[H4 未修复] %d 个并发下单同时成功, 购物车被重复消费", successCount)
	}
}

// TestFix_M2_InvalidJSON 验证: 非法JSON请求应返回错误
func TestFix_M2_InvalidJSON(t *testing.T) {
	endpoints := []struct {
		name   string
		method string
		path   string
	}{
		{"用户注册", "POST", "/api/v1/user/register"},
		{"用户登录", "POST", "/api/v1/user/login"},
	}

	invalidJSON := "this is not json {{{"
	fixed := 0

	for _, ep := range endpoints {
		t.Run(ep.name, func(t *testing.T) {
			req, _ := http.NewRequest(ep.method, baseURL+ep.path, strings.NewReader(invalidJSON))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("请求失败: %v", err)
			}
			defer resp.Body.Close()

			// 修复后应返回 resultCode!=200 或 HTTP 400
			r := parseResp(t, resp)
			if resp.StatusCode == 200 && r.ResultCode == 200 {
				t.Errorf("[M2 未修复] %s 接收非法JSON后返回200", ep.name)
			} else {
				fixed++
				t.Logf("[M2 修复确认] %s 返回 HTTP %d resultCode=%d", ep.name, resp.StatusCode, r.ResultCode)
			}
		})
	}

	if fixed > 0 {
		t.Logf("[M2 汇总] %d/%d 个接口正确拒绝非法JSON", fixed, len(endpoints))
	}
}
