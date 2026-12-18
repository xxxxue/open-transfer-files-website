# open-transfer-files-website

扫描局域网中的手机传输文件的网址，比如 文件闪传、MT管理器

![alt text](img.assets/image.png)

## 备注

```bash
# 不要 go install 全局安装，不同的项目一定要用自己内部同版本的 mygo cli）

# 创建项目
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.4 init -template native my-app

# 启动开发环境
go tool mygo dev

# 发布 Release 程序（跳过生成 windows 安装包），打包后 10 MB 左右。
go tool mygo build -skip-installer

# 如果有 pnpm、npm，可以在根目录创建 package.json，把 mygo 的命令写进去。
```

[https://mygo.run/zh/docs/ui/data](https://mygo.run/zh/docs/ui/data#%E4%B8%8E-solid-2-%E7%9A%84%E5%AF%B9%E5%BA%94)

mygo 和 react/solid 2 基本对应（信号、副作用之类的），

样式布局 和 css 类似，

界面使用 go 描述（比其他语言好用很多）。

| API               | 说明                                                                                          |
| ----------------- | --------------------------------------------------------------------------------------------- |
| ui.NewSignal      | 信号，一定要在 func 中去 get() 才能在被修改后通知更新                                         |
| ui.NewMemo        |                                                                                               |
| ui.NewStore       |                                                                                               |
| ui.Show           | 显示、隐藏                                                                                    |
| ui.For            | 循环列表                                                                                      |
| ui.Dynamic        | 在 UI 中用代码处理逻辑，动态的显示一些组件，类似 jsx                                          |
| ui.Watch          | 监听一个信号                                                                                  |
| ui.Effect         | 监听内部用到的的所有信号                                                                      |
| ui.Untrack        | 在 Effect 中可以忽略信号的跟踪                                                                |
| ui.OnCleanup      | 清理                                                                                          |
| ui.NewSelector    |                                                                                               |
| ui.Errored        | 报错后显示的内容                                                                              |
| ui.Loading        | 只有首次加载，用来显示 loading                                                                |
| ui.NewAsync       | 异步请求（在界面中显示 loading）                                                              |
| ui.IsPending      | 判断 NewAsync 的状态，用来显示 loading                                                        |
| ui.Refresh        |                                                                                               |
| ui.Flush          |                                                                                               |
| .Hidden(func)     | 组件的隐藏                                                                                    |
| c := ui.Current() | 挂载了很多函数，比如 toast 之类的                                                             |
| c.Post            | 让 UI 主线程执行一段代码，比如修改信号的值<br/>（耗时操作一定要新开一个协程，否则会卡住界面） |
| c.After           | 类似 setTimeout，同 Post                                                                      |
| ...               |                                                                                               |
