package main

import (
	"errors"   // 错误信息
	"net/http" // 网络服务
	"strconv"  // 处理http的各种参数

	"github.com/gin-gonic/gin" // web框架gin
)

type ProductHandler struct {
	repo    *ProductRepo
	service *OrderService
}

// 依赖repo和service
func NewProductHandler(repo *ProductRepo, service *OrderService) *ProductHandler {
	return &ProductHandler{repo: repo, service: service}
}

func (h *ProductHandler) List(ctx *gin.Context) { // 查询所有商品信息
	list, err := h.repo.ListProducts(ctx.Request.Context()) // 传上下文给repo查商品信息
	if err != nil {                                         // 处理错误
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}) // 返回服务端错误500
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"products": list}) // 返回成功200
}

// 做什么：GET /api/v1/products/:id —— 取 id → 查商品 → 按结果给 400/404/500/200
func (h *ProductHandler) Get(ctx *gin.Context) {
	idStr := ctx.Param("id")                    // 路径里的那一段，例如 "1" / "999" / "abc"，类型为string
	id, err := strconv.ParseUint(idStr, 10, 64) // string 转 uint64
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "id 必须是数字"}) // 客户端传错 → 400
		return
	}

	product, found, err := h.repo.GetProductByID(ctx.Request.Context(), id) // 接受商品信息、是否查询到、错误信息
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}) // 返回服务端错误->500
		return
	}
	if !found { // 查得到、但没这条数据 → 404
		ctx.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"product": product}) // 成功 → 200
}

func (h *ProductHandler) CreateOrder(ctx *gin.Context) {
	var user = ctx.GetHeader("X-User-ID")          // 接收请求头里的Userid
	userId, err := strconv.ParseUint(user, 10, 64) // 将Userid转化为uint64类型
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "用户不合法"}) // 请求参数错误-400
		return
	}

	var rep CreateOrderRequest
	if err := ctx.ShouldBindJSON(&rep); err != nil { // 解析请求体内容，获取rep相关信息，并存入rep
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "输入参数错误"}) // 请求参数错误-400
		return
	}
	if rep.Quantity != 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "限购数为1"}) // 请求参数错误-400
		return
	}

	orderId, err := h.service.Order(ctx.Request.Context(), userId, rep) // 调用Order函数执行下单事务，传入上下文，用户ID，和rep结构体
	if err != nil {
		switch {
		case errors.Is(err, ErrNoProduct):
			ctx.JSON(http.StatusNotFound, gin.H{"error": ErrNoProduct.Error()}) // 商品不存在，资源不存在404
			return
		case errors.Is(err, ErrNoStock):
			ctx.JSON(http.StatusConflict, gin.H{"error": ErrNoStock.Error()}) // 库存不足，冲突409
			return
		case errors.Is(err, ErrAlreadyOrder):
			ctx.JSON(http.StatusConflict, gin.H{"error": ErrAlreadyOrder.Error()}) // 已下单，冲突409
			return
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()}) // 服务端错误500
			return
		}
	}
	ctx.JSON(http.StatusOK, gin.H{"order_id": orderId}) // 成功200，给出订单编号
}
