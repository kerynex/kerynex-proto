<p align="center">
  <img src=".github/kerynex.svg" width="88" height="88" alt="Kerynex">
</p>

<h1 align="center">Kerynex Protocol</h1>

<p align="center">客户端、服务端和官网共用的 Protobuf 定义。修改一次消息结构或 RPC 接口，即可重新生成各端类型和 API 参考。</p>

<p align="center">简体中文 · <a href="README.en.md">English</a></p>

[快速开始](#快速开始) · [修改协议](#修改协议) · [源码导览](#源码导览) · [贡献指南](CONTRIBUTING.md)

## 快速开始

**开发环境** · Go 1.26.2+

本项目可以单独构建。在本仓库根目录执行下列命令。

```sh
go build ./...
go test ./...
```

仓库已包含 Go 绑定。首次编译和错误转换测试无需启动服务或重新生成协议。

## 回复与话题

每条回复都进入会话消息流。发送时只传直接目标 `reply_to_message_id`，服务端在同一会话内定位目标并返回 `thread_root_id`。顶层消息省略这两个字段。话题以会话 ID 和根消息 ID 共同定位。

| 消息 ID | 直接回复目标 | 话题根消息 | 主会话中的行为 |
| --- | --- | --- | --- |
| 101 | — | — | 发起讨论 |
| 102 | 101 | 101 | 回复原消息 |
| 103 | — | — | 另一个话题 |
| 104 | 102 | 101 | 回答 102，仍属于 101 |
| 105 | 101 | 101 | 直接回答 101 |

查询 `GetThreadHistory` 时，根消息单独返回。以上例中的 101 为根、每页 2 条，首页返回 105、104，按 `before_message_id = 104` 续查得到 102。用 `after_message_id = 102` 向前追赶新消息时得到 104、105。只使用回复 ID 翻页。隐藏的根消息不返回，撤回的根消息显示撤回占位，回复保留原归属。两种历史查询都不触发已读。

进入会话时先保留旧阅读位置用于滚动，再用 `MarkAsRead` 标记到进入时的最新消息。上次读到 100、进入时最新为 300，即使全部新增消息都是回复，也显示 200 条未读。进入后退出不会回退到 100。此后收到 301 时只有 1 条未读。流式更新和编辑沿用原消息 ID，话题没有独立的已读位置。

两个历史查询都只接受一个翻页方向。可以传 `after_message_id = 0` 从最早的可见记录开始。`before_message_id` 必须是正数。查询已结束时返回空页。根消息和所有回复都不可见时返回 `NOT_FOUND`。

实时和离线事件的回复上下文只携带直接目标 ID。客户端可从当前账号的可见消息中显示引用，缺少原文时按权限查询。目标已删除或撤回时清除预览。已读回执采用服务端保存的位置，过期回执不会使位置倒退，超出末尾的请求不会预读未来消息。

详见[接口定义](proto/api/v1/message_service.proto)和[协议测试](contract/thread_test.go)。

## 修改协议

以发送消息为例，先对照 [消息接口](proto/api/v1/message_service.proto) 和 [消息结构](proto/shared/v1/message.proto)。修改定义后，安装 Make、Buf CLI、`protoc-gen-go` 和 `protoc-gen-connect-go`，确保插件位于 `PATH`。

```sh
make generate
go test ./errors -run TestConnectErrorRoundTrip
go test ./...
```

生成规则见 [Go 模板](proto/buf.gen.go.yaml) 和 [Connect 模板](proto/buf.gen.connect.yaml)。检查 `gen/go/` 的变更，避免手动编辑生成文件。

## 更新使用方

| 使用方 | 更新方式 |
| --- | --- |
| `kerynex-cli` · `kerynex-x` · `kerynex-server` | 通过本地 Go 模块读取新绑定，在各仓库运行 `go test ./...` |
| `kerynex-android` | `./gradlew generateProtocol` |
| `kerynex-desktop` | `pnpm generate` |
| `kerynex-site` | `pnpm gen` |
| `kerynex-server` 服务间协议 | 涉及服务间定义时运行 `make generate` |

## 源码导览

| 路径 | 用途 |
| --- | --- |
| [`proto/api/v1/`](proto/api/v1/) | 服务接口和网关帧 |
| [`proto/shared/v1/`](proto/shared/v1/) | 消息、更新、错误码和字段选项 |
| [`errors/`](errors/) | Go 业务错误与 Connect 状态转换 |
| [`gen/go/`](gen/go/) | 生成的 Go 类型和 Connect 接口 |

## 版本发布

维护者在合并到 `main` 的提交上推送新的稳定标签 `vMAJOR.MINOR.PATCH`。[工作流](.github/workflows/verify.yml)验证代码、标签来源和版本顺序后，自动创建 [GitHub Release](https://github.com/kerynex/kerynex-proto/releases)。发布协议源码与已验证的 Go 绑定。依赖此协议的仓库可独立更新使用的模块版本或检出标签。

## 参与项目

[贡献指南](CONTRIBUTING.md) · [行为准则](CODE_OF_CONDUCT.md) · [安全报告](SECURITY.md)

## 许可证

项目源码和文档采用 [Mozilla Public License 2.0](LICENSE)（MPL-2.0）。第三方组件遵循各自的许可证。

许可证不授予 Kerynex 名称或标志的商标权。发布衍生版本时，请清楚标明发布者，避免暗示获得官方认可。
