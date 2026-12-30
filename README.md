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
