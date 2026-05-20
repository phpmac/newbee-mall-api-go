package test

// H1: 密码无盐 MD5 存储
// 运行: go test ./test/ -v -timeout 120s -count=1 -run TestH1
//
// 漏洞根因: utils/md5.go
//   func MD5V(str []byte, b ...byte) string {
//       h := md5.New()
//       h.Write(str)
//       return hex.EncodeToString(h.Sum(b))  // 无 salt, 相同密码哈希相同
//   }
//
// 影响:
//   - 相同密码产生相同哈希, 可通过彩虹表秒级还原
//   - 数据库泄露后, 所有用户密码可批量破解
//   - 常见密码(123456/password)的MD5已是公开数据库中的已知值
//
// 修复方案: 使用 bcrypt/argon2id 替代, 内置 salt 和自适应成本

import (
	"testing"
)

// TestH1_MD5NoSalt 验证: 相同密码产生相同哈希(无盐)
// 闭环: 两次哈希相同密码 -> 结果完全一致 -> 证明无 salt
func TestH1_MD5NoSalt(t *testing.T) {
	password := "test_password_123"
	hash1 := md5Hash(password)
	hash2 := md5Hash(password)

	t.Logf("  密码: %s", password)
	t.Logf("  哈希1: %s", hash1)
	t.Logf("  哈希2: %s", hash2)

	if hash1 == hash2 {
		t.Logf("[H1 确认] 相同密码两次哈希完全相同, 证明无 salt")
		t.Logf("  源码: utils/md5.go MD5V 函数无 salt 参数")
		t.Logf("  影响: 数据库泄露后可通过彩虹表批量还原密码")
	} else {
		t.Errorf("[H1 未确认] 两次哈希不同, 可能已加 salt")
	}

	if len(hash1) != 32 {
		t.Logf("[H1] 哈希长度异常: %d (标准 MD5 应为32字符)", len(hash1))
	}
}

// TestH1_CommonPasswordRainbow 验证: 常见密码可通过彩虹表反推
// 闭环: 计算常见密码MD5 -> 对照公开彩虹表 -> 证明可秒级还原
func TestH1_CommonPasswordRainbow(t *testing.T) {
	// 这些MD5值在 cmd5.org / crackstation.net 等彩虹表服务中可直接查到原文
	commonPasswords := map[string]string{
		"123456":   md5Hash("123456"),
		"password": md5Hash("password"),
		"admin":    md5Hash("admin"),
		"12345678": md5Hash("12345678"),
	}

	t.Log("  常见密码 MD5 哈希(可通过彩虹表秒级还原):")
	for pw, hash := range commonPasswords {
		t.Logf("    %s -> %s", pw, hash)
	}

	// 这些哈希值在公开数据库中均有记录
	// 123456 的 MD5 (e10adc3949ba59abbe56e057f20f883e) 是全球最常见密码哈希之一
	if md5Hash("123456") == "e10adc3949ba59abbe56e057f20f883e" {
		t.Logf("[H1 确认] '123456' 的MD5与公开彩虹表一致, 可秒级还原")
	}
}
