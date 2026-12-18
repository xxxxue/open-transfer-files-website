package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type app struct {
	msg     *ui.Signal[string]
	localIP *ui.Signal[string]
	port    *ui.Signal[int]
	list    *ui.Signal[[]string]
}

func newApp() *app {
	// 必须初始化，否则会出现空指针异常
	return &app{
		msg:     ui.NewSignal(""),
		localIP: ui.NewSignal(""),

		port: ui.NewSignalFunc(-1, nil), // 每次 set 都触发更新（值相同也可以），从而传递给 NewAsyncFunc。（两个都需要设置 nil）
		list: ui.NewSignalFunc([]string{}, nil),
	}
}

var (
	// of 可以把多个属性打包到一个变量中，在多个地方复用。
	page = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Gap(16), s.Padding(5))
)

func (v *app) view() {
	c := ui.Current()
	inputPort := ui.NewSignal("")
	ui.Column().Style(page).Children(func() {
		ui.Text("获取手机上可传输文件的网址").Style(s.MarginTop(10))
		//输入框
		ui.Row().Style(s.Gap(10)).Children(func() {
			ui.TextInput(inputPort).Style(s.TextAlign(s.Center))
			ui.Button("确定").OnClick(func() {
				port, err := strconv.Atoi(inputPort.Get())
				if err != nil {
					v.msg.Set(fmt.Sprintf("请输入有效的 int 值：%v", err))
					return
				}
				if port < 0 || 65535 < port {
					v.msg.Set("端口号范围必须是 0-65535")
					return
				}

				v.port.Set(port)

			})
		})
		// 快捷按钮
		ui.Row().Style(s.Gap(10)).Children(func() {
			ui.Button("文件闪传 2333").OnClick(func() {
				v.port.Set(2333)
				inputPort.Set(strconv.Itoa(2333))
			})
			ui.Button("MT管理器 8081").OnClick(func() {
				v.port.Set(8081)
				inputPort.Set(strconv.Itoa(8081))

			})
		})
		ui.Textf("本机 IP: %v", v.localIP).Hidden(func() bool {
			return len(v.localIP.Get()) == 0
		})
		ui.Text(v.msg).Hidden(func() bool {
			return len(v.msg.Get()) == 0
		})
		// 异步获取数据并展示加载文字
		ui.Errored(func(err error, reset func()) {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(err.Error()).Style(s.TextColor(s.Palette.Danger))
				ui.Button("重试").OnClick(reset)
			})
		}, func() {
			ui.Loading(func() {
				ui.Text("加载中...").Style(s.TextColor(s.Palette.TextMuted))
			}, func() {
				list := ui.NewAsyncFunc(v.port.Get, func(_ context.Context, port int) ([]string, error) {
					// fmt.Printf("%v\n", port)
					// 首次不获取数据
					if port == -1 {
						return []string{}, nil
					}
					if port < 0 || 65535 < port {
						return []string{}, errors.New("端口号范围必须是 0-65535")
					}
					// 发现局域网中手机的传输地址
					localIP, dataList := DiscoverMobilePhoneAddress(port)
					c.Post(func() {
						v.localIP.Set(localIP)
						v.msg.Set(fmt.Sprintf("数量: %v", len(dataList)))
					})
					return dataList, nil
				}, nil) // nil 让每次 set 都触发更新
				ui.Text("更新中...").Hidden(func() bool { return !ui.IsPending(func() { list.Get() }) })
				ui.ScrollView().Style(s.Width(s.Fill), s.GapY(4), s.Padding(0, 10, 0, 10)).Children(func() {
					// 渲染 列表，点击后 用默认浏览器打开
					ui.For(list, func(a string) string { return a }, func(item string) {
						ui.Button(item).OnClick(func() { c.OpenURL(item) })
					})
				})
			})
		})

	})
}

func main() {
	mygo.App.WhenReady(func() {
		a := newApp()
		mygo.NewWindow(mygo.WindowOptions{
			Title:       "打开文件传输网址",
			StateKey:    "打开文件传输网址",
			Width:       353,
			Height:      600,
			Content:     ui.View(a.view),
			AlwaysOnTop: true,
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
