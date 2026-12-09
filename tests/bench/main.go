package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var c chan time.Duration = make(chan time.Duration, 2000)

type result struct {
	respNo   int32 // 实际请求数
	status   map[int]int
	netError int32 // 网络错误状态数量
	mu       sync.Mutex
}

func main() {
	result := &result{}
	result.status = map[int]int{200: 0, 400: 0, 404: 0, 409: 0, 500: 0}

	// 发请求
	var wg sync.WaitGroup // 定义计数器

	// 客户端拨号重试、连接池限制
	var d net.Dialer // 自己控制 dial，才能加重试
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			var err error
			for i := 0; i < 20; i++ { // 最多重拨 20 次
				var conn net.Conn
				conn, err = d.DialContext(ctx, network, addr)
				if err == nil {
					return conn, nil
				}
				time.Sleep(time.Duration(i+1) * 2 * time.Millisecond) // 线性退避
			}
			return nil, err
		},
		MaxIdleConns:        200, // 客户端连接池：够 1000 并发复用
		MaxIdleConnsPerHost: 100,
	}
	client := &http.Client{Transport: tr, Timeout: 3 * time.Second} //创建客户端并复用,延时设为3秒

	wallstart := time.Now() // 开始记录总耗时

	// 开始执行请求
	for i := 0; i < 1000; i++ { // 创建1000个goroutine，发2000个请求
		wg.Add(1) // 计数器+1
		go func() {
			defer wg.Done() // 该协程执行完毕前计数器-1

			for j := 0; j < 2; j++ {
				uid := uint64(rand.Intn(1_000_000) + 1) // 生成用户id
				dorequest(uid, result, client)          // 协程发起请求函数
			}
		}()
	}

	wg.Wait()             // 阻塞等待所有协程执行完毕
	wallend := time.Now() // 获取请求程序结束时间
	close(c)              //关闭通道

	// 打印结果
	fmt.Println("总请求数：", 2000, "实际完成数：", result.respNo, "目标完成数：100")
	fmt.Println("下单成功并创建订单数：", result.status[200])
	fmt.Println("失败统计：", "400：", result.status[400], "404：", result.status[404], "409：", result.status[409], "500：", result.status[500], "网络错误：", result.netError)

	// 延时统计
	lat := make([]time.Duration, 0) // 定义耗时切片
	for v := range c {
		lat = append(lat, v) // 获取每个请求的耗时
	}
	var p50, p95, p99 time.Duration
	if len(lat) != 0 {
		sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
		p50 = lat[len(lat)*50/100-1]
		p95 = lat[len(lat)*95/100-1]
		p99 = lat[len(lat)*99/100-1]
	}
	var sum time.Duration
	for _, v := range lat {
		sum += v
	}
	fmt.Println("延时统计：", "总耗时：", wallend.Sub(wallstart), "QPS：", 2000/wallend.Sub(wallstart).Seconds(),
		"2000次请求总延时:", sum, "p50:", p50, "p95:", p95, "p99:", p99, "max:", lat[len(lat)-1])
}

// 请求函数
func dorequest(uid uint64, result *result, client *http.Client) {
	start := time.Now() // 记录一次开始时间

	req, err := http.NewRequest(
		"POST", "http://127.0.0.1:8080/api/v1/orders",
		strings.NewReader(`{"product_id":1,"quantity":1}`),
	) // 设置请求方式，地址，body
	if err != nil {
		fmt.Printf("构建请求失败：%v", err)
		return
	}

	req.Header.Set("X-User-Id", strconv.FormatInt(int64(uid), 10)) // 设置请求头里面的用户，先把类型转为string
	req.Header.Set("Content-Type", "application/json")             // 设置数据类型为JSON

	// 发送请求并计数
	resp, err := client.Do(req) // 发起请求，接收响应，返回响应和错误
	if err != nil {
		fmt.Printf("发起请求失败：%v", err)
		result.mu.Lock()
		result.netError++ // 网络错误统计
		result.mu.Unlock()
		return
	}
	result.mu.Lock()
	result.respNo++

	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == 200 && bytes.Contains(b, []byte("order_id")) {
		result.status[200]++
	} else {
		switch resp.StatusCode {
		case 400:
			result.status[400]++
		case 404:
			result.status[404]++
		case 409:
			result.status[409]++
		case 500:
			result.status[500]++
		default:
		}
	}
	result.mu.Unlock()
	resp.Body.Close() // 关闭响应体防泄漏

	end := time.Now()   // 协程结束时间
	c <- end.Sub(start) // 一个协程耗时统计
}
