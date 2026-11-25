package main

import (
	"context" // 上下文处理
	"errors"  // 错误信息
	"fmt"     // 格式化输入输出

	"gorm.io/gorm" // ORM(关系对象映射)库
)

// 在repo这个存储着数据库一些信息的文件里面把GORM 的会话/连接池对象作为了这个结构体字段保存
type ProductRepo struct {
	db *gorm.DB
}

// 注入依赖
func NewProductRepo(db *gorm.DB) *ProductRepo {
	return &ProductRepo{db: db}
}

// 获取商品列表
func (r *ProductRepo) ListProducts(ctx context.Context) ([]Product, error) {
	var products []Product                             //定义一个空商品切片
	err := r.db.WithContext(ctx).Find(&products).Error // 传入上下文信息方便及时终止，.Find查询所有满足条件的数据
	if err != nil {
		return nil, fmt.Errorf("seckill databases,products table: %w", err) // 错误路径：nil + 包装后的错误
	}
	return products, nil
}

// 查单个商品
func (r *ProductRepo) GetProductByID(ctx context.Context, id uint64) (Product, bool, error) {
	var product Product // 承接数据库返回的那一行
	// First 按主键查一条；查不到时 GORM 会返回固定的错误值 gorm.ErrRecordNotFound
	err := r.db.WithContext(ctx).First(&product, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) { // 是不是"没查到"这个特定的错
		return Product{}, false, nil // 没找到：不是故障，交给上层决定回 404
	}
	if err != nil { // 其它错误（库连不上、SQL 错、超时）才算真故障
		return Product{}, false, fmt.Errorf("get product by id %d: %w", id, err)
	}
	return product, true, nil // 找到了
}
