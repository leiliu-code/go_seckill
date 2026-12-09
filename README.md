# 秒杀系统（MVP0）

go的秒杀项目，主要目的是为了一步一步学习go，了解go的并发，和go的后端开发，现在目前在MVP0，尚未竣工

## 1. 技术栈

- Go  1.27.3
- MySQL 26.10，库名 `seckill`
- 无需 Docker、无需 Redis（MVP0）

## 2. 目录结构

```text
go_seckill/
├── tests
|   └── bench
|       ├── main.go          # 并发压测程序主入口
|       └── assert.sql       # 压测结果断言语句
├── docs
|   └── 压测报告.md
├── main.go                  # 程序主入口，注册dsn，启动gin引擎
├── handler.go               # 处理http请求
├── repo.go                  # 调用数据库
├── service.go               # 事务下单
├── model.go                 # 结构体模板
└── migrations/01_init.sql   # 数据库初始化文件，加入products和orders两张表及10条商品信息
```

## 3. 初始化数据库

```powershell
# 做什么：建 products / orders 两张表（脚本自带 USE seckill; 和 IF NOT EXISTS，幂等：建表靠 IF NOT EXISTS；数据靠固定 id + ON DUPLICATE KEY UPDATE，重复执行条数不变）
cmd /c "mysql -u dev -p --default-character-set=utf8mb4 < migrations\01_init.sql"
```

## 4. 启动

```powershell
# 做什么：设置数据库密码（唯一需要的环境变量）
$env:DB_PASS = "<你的密码>"

# 做什么：编译并启动，监听 :8080；前台阻塞运行，Ctrl+C 停止
go run .
```

> 数据库用户 `dev`、地址 `127.0.0.1:3306`、库名 `seckill` 目前**写死在** `main.go`，要换需改代码。

## 5. 接口
> 下方 JSON 为便于阅读做了缩进，实际响应是单行紧凑 JSON。

### 5.1 商品列表 `GET /api/v1/products`

```powershell
# 做什么：取全部商品
curl.exe -s -w "`nHTTP %{http_code}`n" http://127.0.0.1:8080/api/v1/products
```

预期输出（**共 10 条，此处只截前 2 条示意，非原样输出**）：

```json
{
  "products": [
    { "id": 1, "name": "1", "price": 10000, "stock": 100, "version": 0, 
      "created_at": "2026-10-28T17:05:12+08:00", "updated_at": "2026-10-28T17:05:12+08:00" },
    { "id": 2, "name": "2", "price": 20000, "stock": 100, "version": 0,
      "created_at": "2026-10-28T17:05:12+08:00", "updated_at": "2026-10-28T17:05:12+08:00" }
  ]
}
HTTP 200
```
- `price` 单位是**分**（`price: 10000` = 100 元）
- 顶层键固定为 `products`；库为空时返回 `{"products":null}`

### 5.2 商品详情 `GET /api/v1/products/:id`

```powershell
# 做什么：查 id=1 的商品
curl.exe -s -w "`nHTTP %{http_code}`n" http://127.0.0.1:8080/api/v1/products/1
```

预期输出：

```json
{
  "product": {
    "id": 1, "name": "1", "price": 10000, "stock": 100, "version": 0,
    "created_at": "2026-10-28T17:05:12+08:00", "updated_at": "2026-10-28T17:05:12+08:00"
  }
}
HTTP 200
```

**异常情况**（4 条命令 + 预期，`error` 文案来自代码，可精确断言）：

| 场景 | 命令 | 状态码 | 预期响应体 |
|---|---|---|---|
| id 不存在 | `curl.exe -s -w "`nHTTP %{http_code}`n" http://127.0.0.1:8080/api/v1/products/999` | 404 | `{"error":"商品不存在"}` |
| id 非数字 | `... /api/v1/products/abc` | 400 | `{"error":"id 必须是数字"}` |
| 数据库不可用 | 先停 MySQL2610，再 `... /api/v1/products/1` | 500 | `{"error":"<驱动报错原文>"}`（内容随环境变化，断言状态码即可） |

> 说明：500 的 `error` 是数据库驱动返回的原始错误（可能是 `invalid connection` 或 `dial tcp ...: connect: connection refused`），**不做断言**。

### 5.3 商品下单 `POST /api/v1/orders`
```powershell
# 做什么：下单买商品 1（限量 1 件）
curl.exe -s -w "`nHTTP %{http_code}`n" -X POST "http://127.0.0.1:8080/api/v1/orders" -H "X-User-Id: 1001" -d '{\"product_id\":1,\"quantity\":1}'
```

预期输出：

```json
{"order_id": 123} 
HTTP 200
```
123 仅为示例单号，实际是自增的订单 id

| 场景 | 命令 | 状态码 | 预期响应体 |
|---|---|---|---|
|请求头错误|curl.exe -s -w "`nHTTP %{http_code}`n" -X POST "127.0.0.1:8080/api/v1/orders"-H "X-User-Id: a" -d {\"product_id\":1,\"quantity\":1}|400|{"error": "用户不合法"}|
|参数输入错误|curl.exe -s -w "`nHTTP %{http_code}`n" -X POST "127.0.0.1:8080/api/v1/orders"-H "X-User-Id: 1" -d {\"product_id\":a,\"quantity\":1}|400|{"error": "输入参数错误"}|
|下单数量超出限购|curl.exe -s -w "`nHTTP %{http_code}`n" -X POST "127.0.0.1:8080/api/v1/orders"-H "X-User-Id: 1" -d {\"product_id\":1,\"quantity\":2}|400|{"error": "限购数为1"}|
|商品不存在|curl.exe -s -w "`nHTTP %{http_code}`n" -X POST "127.0.0.1:8080/api/v1/orders"-H "X-User-Id: 1" -d {\"product_id\":999,\"quantity\":1}|404|{"error": "商品不存在"}|
|库存不足|curl.exe -s -w "`nHTTP %{http_code}`n" -X POST "127.0.0.1:8080/api/v1/orders"-H "X-User-Id: 1" -d {\"product_id\":1,\"quantity\":1}|409|{"error": "库存不足"}|
|已下单|curl.exe -s -w "`nHTTP %{http_code}`n" -X POST "127.0.0.1:8080/api/v1/orders"-H "X-User-Id: 1" -d {\"product_id\":1,\"quantity\":1}|409|{"error": "已下单"}|

## 6. 压测（P0-4）

目标：库存 100、1000 并发下证明 0 超卖、0 重复、成功数 = 100。客户端与服务端同机，数字含客户端开销。

前置：MySQL（服务 `MySQL2610`）已启动、服务端已在 `:8080` 运行（第 4 节）。

### 6.1 重置数据

```powershell
# 做什么：清空订单 + 库存回到 100（压测前必做；会删掉 orders 全部行，确认没有要留的订单再跑）
mysql -u dev -pdev -h 127.0.0.1 seckill -e "DELETE FROM orders; UPDATE products SET stock = 100, updated_at = NOW() WHERE id = 1;"
```

### 6.2 跑压测客户端

```powershell
# 做什么：2000 个请求 / 1000 并发打 POST /api/v1/orders（user_id 随机），打印完成数、成功数、失败分桶、QPS、p50/p95/p99
go run ./tests/bench
```

示例输出（2026-12-09 在本机实测）：

```text
总请求数： 2000 实际完成数： 2000
下单成功并创建订单数： 100
失败统计： 400： 0 404： 0 409： 1900 500： 0 网络错误： 0
延时统计： 总耗时： 517.9533ms QPS： 3861.35
2000次请求总延时: 7m7.1128911s
p50: 189.5611ms p95: 466.4875ms p99: 499.8973ms max: 513.1363ms
```

### 6.3 跑三条断言

```powershell
# 做什么：查 ① 是否超卖 ② 扣减数与订单数是否对账 ③ 同一用户是否重复下单
Get-Content -Raw -Encoding UTF8 .\tests\bench\assert.sql | mysql -u dev -p --default-character-set=utf8mb4 seckill
```

> 等价写法（不经过 PowerShell 编码，更稳）：`cmd /c "mysql -u dev -p --default-character-set=utf8mb4 seckill < tests\bench\assert.sql"`

期望：`oversold = 0`、`expected_orders = 100 / order_cnt = 100 / stock_left = 0`、`dup_users = 0`。

完整数字与结论见 [docs/压测报告.md](docs/压测报告.md)：成功 100、409 1900、0 超卖 0 重复；瓶颈是 InnoDB 单行锁（2000 个事务抢 `products.id = 1` 同一行，只能串行），p99 抖动来自排队，属预期。

## 7. 当前限界（MVP0）

- 无 Redis 预扣/缓存
- 无限流
- 无异步落库
- 无超时关单
- 无单元测试
- 无 Docker
- 压测仅同机单机口径，QPS 不能当服务端性能宣传