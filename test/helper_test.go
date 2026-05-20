package test

// 通用测试工具 -- 所有漏洞测试文件共享
// 运行: go test ./test/ -v -timeout 120s -count=1
// 运行单个: go test ./test/ -v -timeout 120s -run TestC1
// 前提: Docker 服务已启动 (docker compose up -d), 监听 localhost:8888

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

const baseURL = "http://localhost:8888"

// apiResponse 通用响应结构, 与服务端 response.Response 对齐
type apiResponse struct {
	ResultCode int             `json:"resultCode"`
	Data       json.RawMessage `json:"data"`
	Message    string          `json:"message"`
}

// doReq 发送 HTTP 请求, 自动序列化 body 和设置 token
func doReq(t *testing.T, method, path string, body interface{}, token string) *http.Response {
	t.Helper()
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("序列化失败: %v", err)
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, baseURL+path, bodyReader)
	if err != nil {
		t.Fatalf("创建请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	return resp
}

// parseResp 解析 JSON 响应为 apiResponse
func parseResp(t *testing.T, resp *http.Response) apiResponse {
	t.Helper()
	defer resp.Body.Close()
	var r apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("解析响应失败: %v, body: %s", err, string(body))
	}
	return r
}

// parseRespRaw 解析响应为通用 map
func parseRespRaw(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer resp.Body.Close()
	var r map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&r)
	return r
}

// md5Hash 模拟服务端 utils.MD5V -- 标准 MD5 无盐
// 对应源码: utils/md5.go
func md5Hash(input string) string {
	h := md5.New()
	h.Write([]byte(input))
	return hex.EncodeToString(h.Sum(nil))
}

// uniqueName 生成唯一用户名, 不超过11字符(login_name varchar(11))
func uniqueName(prefix string) string {
	ts := time.Now().UnixNano() / 1e6 % 10000 // 取后4位毫秒
	return fmt.Sprintf("%s%d", prefix, ts)
}

// registerAndLogin 注册用户并登录, 返回 token
// 攻击链基础: 模拟真实用户注册 -> MD5哈希密码 -> 获取认证token
func registerAndLogin(t *testing.T, loginName, password string) string {
	t.Helper()
	t.Logf("  注册用户: %s", loginName)

	// 注册
	body := map[string]string{"loginName": loginName, "password": password}
	resp := doReq(t, "POST", "/api/v1/user/register", body, "")
	r := parseResp(t, resp)
	if r.ResultCode != 200 {
		t.Fatalf("注册失败(%d): %s", r.ResultCode, r.Message)
	}

	// 登录 -- 密码经 MD5 哈希后传输
	loginBody := map[string]string{"loginName": loginName, "passwordMd5": md5Hash(password)}
	resp = doReq(t, "POST", "/api/v1/user/login", loginBody, "")
	r = parseResp(t, resp)
	if r.ResultCode != 200 {
		t.Fatalf("登录失败(%d): %s", r.ResultCode, r.Message)
	}
	var token string
	if err := json.Unmarshal(r.Data, &token); err != nil {
		t.Fatalf("解析 token 失败: %v, data: %s", err, string(r.Data))
	}
	t.Logf("  登录成功, token: %s...%s", token[:8], token[len(token)-4:])
	return token
}

// addCartItem 添加商品到购物车, 返回购物车项ID
func addCartItem(t *testing.T, token string, goodsID, count int) int {
	t.Helper()
	cartBody := map[string]interface{}{"goodsId": goodsID, "goodsCount": count}
	resp := doReq(t, "POST", "/api/v1/shop-cart", cartBody, token)
	r := parseResp(t, resp)
	if r.ResultCode != 200 {
		t.Fatalf("添加购物车失败: %s", r.Message)
	}

	// 查询购物车获取 cartItemId
	resp = doReq(t, "GET", "/api/v1/shop-cart", nil, token)
	r = parseResp(t, resp)
	if r.ResultCode != 200 {
		t.Fatalf("获取购物车失败: %s", r.Message)
	}
	var cartItems []map[string]interface{}
	if err := json.Unmarshal(r.Data, &cartItems); err != nil || len(cartItems) == 0 {
		t.Fatalf("购物车为空或解析失败: %v", err)
	}
	cartItemID := int(cartItems[0]["cartItemId"].(float64))
	t.Logf("  购物车项ID: %d", cartItemID)
	return cartItemID
}

// ensureAddress 确保用户有收货地址并返回地址ID(下单前置条件)
// 对应源码: model/mall/request/mall_order.go SaveOrderParam.AddressId
func ensureAddress(t *testing.T, token string) int {
	t.Helper()
	addrBody := map[string]interface{}{
		"userName":      "test",
		"userPhone":     "13800138000",
		"defaultFlag":   1,
		"provinceName":  "广东省",
		"cityName":      "深圳市",
		"regionName":    "南山区",
		"detailAddress": "科技园路1号",
	}
	resp := doReq(t, "POST", "/api/v1/address", addrBody, token)
	r := parseResp(t, resp)
	if r.ResultCode == 200 {
		t.Logf("  收货地址创建成功")
	} else {
		t.Logf("  地址创建返回 %d: %s (可能已存在)", r.ResultCode, r.Message)
	}

	// 查询地址列表获取 addressId
	resp = doReq(t, "GET", "/api/v1/address/default", nil, token)
	r = parseResp(t, resp)
	if r.ResultCode == 200 && r.Data != nil {
		var addr map[string]interface{}
		if err := json.Unmarshal(r.Data, &addr); err == nil {
			if id, ok := addr["addressId"].(float64); ok {
				t.Logf("  默认地址ID: %d", int(id))
				return int(id)
			}
		}
	}

	// 回退: 从列表获取
	resp = doReq(t, "GET", "/api/v1/address", nil, token)
	r = parseResp(t, resp)
	if r.ResultCode == 200 {
		var addrs []map[string]interface{}
		if err := json.Unmarshal(r.Data, &addrs); err == nil && len(addrs) > 0 {
			id := int(addrs[0]["addressId"].(float64))
			t.Logf("  地址ID(从列表): %d", id)
			return id
		}
	}

	t.Fatal("无法获取用户地址ID")
	return 0
}
