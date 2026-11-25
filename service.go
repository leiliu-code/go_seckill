package main

import (
	"context" // 上下文处理
	"errors"  // 错误处理
	"time"    // 获取时间

	"gorm.io/gorm" // ORM(关系对象映射)库
)

type OrderService struct {
	repo *ProductRepo
}

func NewOrderService(repo *ProductRepo) *OrderService { // 依赖repo
	return &OrderService{repo: repo}
}

var (
	ErrNoProduct    = errors.New("商品不存在") // 商品不存在
	ErrNoStock      = errors.New("库存不足")  // 库存不足
	ErrAlreadyOrder = errors.New("已下单")   // 已下单
)

func (s *OrderService) Order(ctx context.Context, userId uint64, rep CreateOrderRequest) (uint64, error) { // 返回订单ID和错误
	var neworder = Order{
		UserID:    userId,
		ProductID: rep.ProductID,
		Quantity:  rep.Quantity,
		Status:    0,
		CreatedAt: time.Now(),
	} //实例化订单，输入用户，商品名称，下单数量，0：待支付

	err := s.repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { // 开启事务，报错就回滚
		var product Product // 实例化product，查找数据库，对商品、库存

		err := tx.Where("ID =?", rep.ProductID).First(&product).Error // 查找商品
		if errors.Is(err, gorm.ErrRecordNotFound) {                   // 判断是否是查不到的错误
			return ErrNoProduct // 查不到商品
		}
		if err != nil {
			return err // 数据库查询异常，回滚
		}

		neworder.Amount = product.Price * uint64(rep.Quantity) // 金额=DB单价×件数，uint32 必须显式转 uint64

		res := tx.Model(&Product{}).Where("id =? AND stock >= ?", rep.ProductID, rep.Quantity).
			Updates(map[string]any{ //扣库存
				"updated_at": gorm.Expr("NOW()"),
				"stock":      gorm.Expr("stock - ?", rep.Quantity),
			})
		if res.Error != nil {
			return res.Error // 数据库错误
		}
		if res.RowsAffected == 0 { // 修改行数判断是否为0
			return ErrNoStock // 没修改到数据，库存不足
		}

		err = tx.Create(&neworder).Error
		if errors.Is(err, gorm.ErrDuplicatedKey) { // 唯一键冲突
			return ErrAlreadyOrder // 商品已下单
		}
		if err != nil { // 排查其他错误
			return err
		}
		return nil
	})
	if err != nil { // 判断事务执行，回溯了就返回错误信息
		return 0, err
	}
	return neworder.ID, nil // 订单ID，空错误信息
}
