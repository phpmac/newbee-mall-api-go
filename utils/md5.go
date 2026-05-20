package utils

import (
	"crypto/md5"
	"encoding/hex"
	"golang.org/x/crypto/bcrypt"
)

// MD5V 标准MD5哈希(仅用于兼容旧数据)
func MD5V(str []byte, b ...byte) string {
	h := md5.New()
	h.Write(str)
	return hex.EncodeToString(h.Sum(b))
}

// HashPassword 使用bcrypt加密密码
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 校验密码(兼容旧MD5哈希)
// bcrypt哈希以$2a$开头, 旧MD5哈希是32位十六进制
func CheckPassword(password, hash string) (bool, error) {
	if len(hash) > 4 && hash[:4] == "$2a$" {
		err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
		return err == nil, nil
	}
	// 兼容旧MD5: 比对MD5(password) == hash
	return MD5V([]byte(password)) == hash, nil
}

// IsBcryptHash 判断是否为bcrypt哈希
func IsBcryptHash(hash string) bool {
	return len(hash) > 4 && (hash[:4] == "$2a$" || hash[:4] == "$2b$")
}
