package mall

// TableName 订单地址快照表名
func (MallOrderAddress) TableName() string {
	return "tb_newbee_mall_order_address"
}

type MallOrderAddress struct {
	OrderId int `json:"orderId"`

	UserName string `json:"userName"`

	UserPhone string `json:"userPhone"`

	ProvinceName string `json:"provinceName"`

	CityName string `json:"cityName"`

	RegionName string `json:"regionName"`

	DetailAddress string `json:"detailAddress"`
}
