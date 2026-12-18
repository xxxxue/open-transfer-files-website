package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

func GetLocalIP() string {
	netList, _ := net.Interfaces()
	for _, v := range netList {
		// fmt.Printf("%v\n", v)
		if v.Flags&net.FlagUp != 0 &&
			v.MTU != -1 &&
			v.Flags&net.FlagRunning != 0 &&
			v.Flags&net.FlagBroadcast != 0 && // tun 网卡不具备这些标志
			v.Flags&net.FlagMulticast != 0 {
			addr, _ := v.Addrs()
			for _, v2 := range addr {
				ipNet, ok := v2.(*net.IPNet)
				if !ok {
					continue
				}
				ip := ipNet.IP.To4()
				if ip != nil {
					return ip.String()
				}
			}
		}

	}
	panic("获取失败")
}

func ScanIPList(ipList []string, port int, timeout time.Duration, maxWorkers int) []string {
	// 准备并发扫描
	var wg sync.WaitGroup
	// 使用带缓冲的 channel 作为信号量，控制最大并发数
	semaphore := make(chan struct{}, maxWorkers)
	// 用于接收扫描结果的 channel
	resultChan := make(chan string, 254)
	localIP := net.ParseIP(GetLocalIP())
	for _, v := range ipList {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()

			// 获取信号量（如果已达 maxWorkers，这里会阻塞等待）
			semaphore <- struct{}{}
			defer func() { <-semaphore }() // 执行完毕后释放信号量

			// 拼接 IP 和 端口
			address := net.JoinHostPort(ip, strconv.Itoa(port))

			// 尝试建立 TCP 连接
			// conn, err := net.DialTimeout("tcp", address, timeout)
			// net.DialTimeout 内部用的也是这些函数，但没有指定 LocalAddr，系统会从 路由表 中决定出口，
			// 但 路由表 已经被 vpn 的 tun 劫持，所以会一直给 tun 发送请求，
			// 发送的所有 tcp 都被 tun 给回应，导致误以为所有地址都在线。
			// 指定 LocalAddr 后，规定了出口网卡的IP，系统会用匹配的网卡进行发送请求，
			// 这样就不再受 tun 的影响，请求才可以发送到局域网的其他设备上，收到回应，就代表设备在线。
			dialer := &net.Dialer{
				Timeout:   timeout,
				LocalAddr: &net.TCPAddr{IP: localIP},
			}
			conn, err := dialer.Dial("tcp", address)

			if err == nil {
				conn.Close() // 探测成功，立即关闭连接
				resultChan <- "http://" + address
			}
		}(v)
		// go v1.22 后可以直接用外部变量，不再需要这样手动创建副本或传参。之前是共享，协程还没启动，变量已经被循环给修改。
	}

	// 等待所有扫描协程结束，并关闭结果 channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	res := make([]string, 0)
	for v := range resultChan {
		res = append(res, v)
	}
	return res
}

// DiscoverMobilePhoneAddress 发现局域网中的地址
//
// @return 本地IP,目标地址
func DiscoverMobilePhoneAddress(port int) (string, []string) {
	ip := GetLocalIP()

	ipArr := strings.Split(ip, ".")
	if len(ipArr) != 4 {
		panic(fmt.Sprintf("%v", " IP 不符合规范,"+ip))
	}
	ipPrefix := strings.Join(ipArr[:3], ".")
	// 取出第 4 个值
	ipSuffix, err := strconv.Atoi(ipArr[3]) // 字符串转数字
	if err != nil {
		panic(fmt.Sprintf("%v", err))
	}
	ipList := []string{}
	// 生成前后各 10 个 ip（一般同一个路由器的设备 IP 都是连续的)
	for i := 1; i <= 10; i++ {
		ipList = append(ipList, fmt.Sprintf("%s.%d", ipPrefix, ipSuffix+i))
		ipList = append(ipList, fmt.Sprintf("%s.%d", ipPrefix, ipSuffix-i))
	}
	res := ScanIPList(ipList, port, 1*time.Second, 20)
	return ip, res
}
