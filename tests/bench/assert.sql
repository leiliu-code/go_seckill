-- 用途：P0-4 压测完成后立刻执行，三条断言（需求 §6）
-- 执行：Get-Content -Raw .\tests\bench\assert.sql | mysql -h 127.0.0.1 -u dev -pdev seckill
-- 判定：断言1=0、断言3=0、断言2 的 expected_orders = order_cnt；且客户端成功数=100

-- 断言 1：库存不为负（超卖的直接证据）→ 期望 0
SELECT COUNT(*) AS oversold FROM seckill.products WHERE stock < 0;

-- 断言 2：成功单数 = 初始库存 - 剩余库存（漏单 / 多扣的证据）→ 期望 expected_orders = order_cnt
SELECT (100 - stock) AS expected_orders,
       (SELECT COUNT(*) FROM seckill.orders) AS order_cnt,
       stock AS stock_left
FROM seckill.products WHERE id = 1;

-- 断言 3：同一用户同一商品没有多单（幂等失效的证据）→ 期望 0
SELECT COUNT(*) AS dup_users FROM (
  SELECT user_id, product_id FROM seckill.orders
  GROUP BY user_id, product_id HAVING COUNT(*) > 1
) t;