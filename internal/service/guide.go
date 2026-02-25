package service

import (
	"context"
	"luggage-storage/internal/model"
)

type GuideService struct{}

func NewGuideService() *GuideService {
	return &GuideService{}
}

// GetStorageGuide 获取寄存指南
func (s *GuideService) GetStorageGuide(ctx context.Context) (*model.StorageGuide, error) {
	// 实际项目中从数据库或配置中心读取
	return &model.StorageGuide{
		Title: "行李寄存使用指南",
		Rules: []string{
			"单件行李尺寸不超过 28 寸",
			"禁止寄存易燃易爆、违禁物品",
			"贵重物品请随身携带",
			"寄存时长最长不超过 30 天",
		},
		Process: []string{
			"选择附近寄存点",
			"在线下单并支付",
			"到店出示订单码",
			"工作人员验收并寄存",
			"取件时出示订单码",
		},
		Notice: []string{
			"请提前确认寄存点营业时间",
			"超时取件可能产生额外费用",
			"如有损坏请当场确认并拍照",
			"遗失物品请联系客服处理",
		},
		FAQ: []model.FAQ{
			{Question: "可以寄存多久？", Answer: "最短 2 小时，最长 30 天，按天计费更优惠"},
			{Question: "如何取消订单？", Answer: "未到店前可随时取消，到店后不支持退款"},
			{Question: "行李丢失怎么办？", Answer: "我们提供最高 3000 元的保险赔付"},
		},
	}, nil
}
