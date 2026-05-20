package mall

import (
	"github.com/gin-gonic/gin"
	"github.com/web3-mall/mall-server/global"
	"github.com/web3-mall/mall-server/model/common/response"
	"go.uber.org/zap"
)

type MallGoodsCategoryApi struct {
}

// 返回分类数据(首页调用)
func (m *MallGoodsCategoryApi) GetGoodsCategory(c *gin.Context) {
	err, list := mallGoodsCategoryService.GetCategoriesForIndex()
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败"+err.Error(), c)
	}
	response.OkWithData(list, c)
}
