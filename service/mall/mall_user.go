package mall

import (
	"errors"
	"github.com/jinzhu/copier"
	"github.com/web3-mall/mall-server/global"
	"github.com/web3-mall/mall-server/model/common"
	"github.com/web3-mall/mall-server/model/mall"
	mallReq "github.com/web3-mall/mall-server/model/mall/request"
	mallRes "github.com/web3-mall/mall-server/model/mall/response"
	"github.com/web3-mall/mall-server/utils"
	"gorm.io/gorm"
	"strconv"
	"strings"
	"time"
)

type MallUserService struct {
}

// RegisterUser 注册用户(先MD5再bcrypt加密, 与登录流程一致)
func (m *MallUserService) RegisterUser(req mallReq.RegisterUserParam) (err error) {
	if !errors.Is(global.GVA_DB.Where("login_name =?", req.LoginName).First(&mall.MallUser{}).Error, gorm.ErrRecordNotFound) {
		return errors.New("存在相同用户名")
	}
	// 先MD5再bcrypt, 登录时前端传MD5值, 校验时用MD5值与bcrypt比对
	hashedPwd, err := utils.HashPassword(utils.MD5V([]byte(req.Password)))
	if err != nil {
		return errors.New("密码加密失败")
	}
	return global.GVA_DB.Create(&mall.MallUser{
		LoginName:     req.LoginName,
		PasswordMd5:   hashedPwd,
		IntroduceSign: "随新所欲, 蜂富多彩",
		CreateTime:    common.JSONTime{Time: time.Now()},
	}).Error
}

func (m *MallUserService) UpdateUserInfo(token string, req mallReq.UpdateUserInfoParam) (err error) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户")
	}
	var userInfo mall.MallUser
	err = global.GVA_DB.Where("user_id =?", userToken.UserId).First(&userInfo).Error
	if err != nil {
		return errors.New("用户信息获取失败")
	}
	// 若密码为空字符, 则表明用户不打算修改密码
	if req.PasswordMd5 != "" {
		hashedPwd, err := utils.HashPassword(req.PasswordMd5)
		if err != nil {
			return errors.New("密码加密失败")
		}
		userInfo.PasswordMd5 = hashedPwd
	}
	userInfo.NickName = req.NickName
	userInfo.IntroduceSign = req.IntroduceSign
	err = global.GVA_DB.Where("user_id =?", userToken.UserId).UpdateColumns(&userInfo).Error
	return
}

func (m *MallUserService) GetUserDetail(token string) (err error, userDetail mallRes.MallUserDetailResponse) {
	var userToken mall.MallUserToken
	err = global.GVA_DB.Where("token =?", token).First(&userToken).Error
	if err != nil {
		return errors.New("不存在的用户"), userDetail
	}
	var userInfo mall.MallUser
	err = global.GVA_DB.Where("user_id =?", userToken.UserId).First(&userInfo).Error
	if err != nil {
		return errors.New("用户信息获取失败"), userDetail
	}
	err = copier.Copy(&userDetail, &userInfo)
	return
}

// UserLogin 用户登录(兼容旧MD5, 登录成功后自动升级为bcrypt)
func (m *MallUserService) UserLogin(params mallReq.UserLoginParam) (err error, user mall.MallUser, userToken mall.MallUserToken) {
	// 先按用户名查找
	err = global.GVA_DB.Where("login_name=?", params.LoginName).First(&user).Error
	if err != nil || user == (mall.MallUser{}) {
		return errors.New("用户名或密码错误"), user, userToken
	}
	// 校验密码(兼容旧MD5)
	match, _ := utils.CheckPassword(params.PasswordMd5, user.PasswordMd5)
	if !match {
		return errors.New("用户名或密码错误"), user, userToken
	}
	// 旧MD5哈希自动升级为bcrypt
	if !utils.IsBcryptHash(user.PasswordMd5) {
		hashedPwd, hashErr := utils.HashPassword(params.PasswordMd5)
		if hashErr == nil {
			global.GVA_DB.Model(&user).Update("password_md5", hashedPwd)
			user.PasswordMd5 = hashedPwd
		}
	}

	token := getNewToken(time.Now().UnixNano()/1e6, int(user.UserId))
	global.GVA_DB.Where("user_id", user.UserId).First(&token)
	nowDate := time.Now()
	// 48小时过期
	expireTime, _ := time.ParseDuration("48h")
	expireDate := nowDate.Add(expireTime)
	// 没有token新增, 有token则更新
	if userToken == (mall.MallUserToken{}) {
		userToken.UserId = user.UserId
		userToken.Token = token
		userToken.UpdateTime = nowDate
		userToken.ExpireTime = expireDate
		if err = global.GVA_DB.Save(&userToken).Error; err != nil {
			return
		}
	} else {
		userToken.Token = token
		userToken.UpdateTime = nowDate
		userToken.ExpireTime = expireDate
		if err = global.GVA_DB.Save(&userToken).Error; err != nil {
			return
		}
	}
	return nil, user, userToken
}

func getNewToken(timeInt int64, userId int) (token string) {
	var build strings.Builder
	build.WriteString(strconv.FormatInt(timeInt, 10))
	build.WriteString(strconv.Itoa(userId))
	build.WriteString(utils.GenValidateCode(6))
	return utils.MD5V([]byte(build.String()))
}
