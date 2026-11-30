# Go 网络编程课程

需要 Go 1.24 或更高版本。所有命令从仓库根目录运行。客户端与服务端分别在两个终端启动。

| 顺序 | 章节 | 观察重点 |
| --- | --- | --- |
| 1 | [基础 TCP](tcp/basic/) | 连接、字节流和换行边界 |
| 2 | [基础 UDP](udp/basic/) | 数据报收发和发送者地址 |
| 3 | [并发 TCP](tcp/concurrent/) | 用 goroutine 处理多个连接 |
| 4 | [TCP 分帧](tcp/framing/) | 分隔符、长度前缀、分段到达和多帧连续到达 |
| 5 | [TCP 重连](tcp/reconnect/) | 连接失败、服务重启和重试 |
| 6 | [TCP 代理](tcp/proxy/) | 双向转发、半关闭及错误传播 |

## 1. 基础 TCP

```sh
go run ./tcp/basic/server 1234
go run ./tcp/basic/client 127.0.0.1:1234
```

客户端每发送一行，服务端返回当前时间。输入 `STOP` 结束双方。服务端一次处理一个连接，连接结束后退出。两边均可省略参数，默认使用端口 `1234`。

## 2. 基础 UDP

```sh
go run ./udp/basic/server 1236
go run ./udp/basic/client 127.0.0.1:1236
```

客户端每发送一个数据报，服务端向发送者返回一个随机整数。输入 `STOP` 结束双方。

## 3. 并发 TCP

```sh
go run ./tcp/concurrent/server 1234
go run ./tcp/basic/client 127.0.0.1:1234
```

可以同时运行多个客户端。服务端返回累计接受的连接数，某个客户端发送 `STOP` 只会结束自己的连接。用 Ctrl+C 停止服务端。

## 4. TCP 分帧

### 分隔符

```sh
go run ./tcp/framing/delimiter/server
go run ./tcp/framing/delimiter/client
```

服务端默认监听 `1235`。客户端每两秒发送一批三条以 `$` 结尾的消息。服务端逐帧读取并转成大写回复。可以分别给服务端传入端口，给客户端传入 `host:port`。

### 长度前缀

```sh
go test -v ./tcp/framing/lengthprefix
```

[编解码](tcp/framing/lengthprefix/packet.go)沿用原有二进制格式。前四个字节包含版本和负载长度，[Scanner 拆帧函数](tcp/framing/lengthprefix/scanner.go)据此等待一帧完整到达。测试把四帧串在同一个字节流里分段读取，还覆盖了截断数据。

## 5. TCP 重连

```sh
go run ./tcp/reconnect/client 127.0.0.1:1234
go run ./tcp/basic/server 1234
```

先启动客户端，观察连接失败后的重试。启动服务端后发送一行，确认收到时间。输入 `STOP` 让服务端退出，再启动服务端，观察客户端重新连上。客户端每隔三秒重试，可用 Ctrl+C 退出。

## 6. TCP 代理

先运行后端，再任选一种代理，最后运行客户端。

```sh
go run ./tcp/basic/server 1234
go run ./tcp/proxy/independent 127.0.0.1:3306 127.0.0.1:1234
go run ./tcp/basic/client 127.0.0.1:3306
```

对比另一种代理时，停止原代理，再启动后端和下面的代理，重新连接客户端。

```sh
go run ./tcp/proxy/coordinated 127.0.0.1:3306 127.0.0.1:1234
```

- [各方向独立处理](tcp/proxy/independent/relay.go)使用 `sync.WaitGroup` 等待两边转发结束，由各方向处理自己的错误。
- [集中协调](tcp/proxy/coordinated/relay.go)使用 channel 报告转发结果，由连接处理函数决定何时关闭连接。

两个版本都在某一方向收到 EOF 时向该方向的对端转发半关闭，另一方向仍可继续发送数据。两个位置参数依次为监听地址和后端地址。省略时使用原示例的 `:3306` 和 `172.100.1.100:3306`。

## Go 运行机制实验

```sh
go run ./experiments/blockingmain
```

空的 `main` 会立即返回。可以在这里对比 `main` 直接返回和等待 goroutine 完成的行为。

## 验证

```sh
go build ./...
go test ./...
go vet ./...
```

TCP 和 UDP 入门示例参考 [Developing UDP and TCP Clients and Servers in Go](https://www.linode.com/docs/guides/developing-udp-and-tcp-clients-and-servers-in-go/)。
