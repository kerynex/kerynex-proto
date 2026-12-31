<p align="center">
  <img src=".github/kerynex.svg" width="88" height="88" alt="Kerynex">
</p>

<h1 align="center">Kerynex Protocol</h1>

<p align="center">Define messages and RPCs in Protobuf, then generate client bindings, server interfaces and API documentation from the same definitions.</p>

<p align="center"><a href="README.md">简体中文</a> · English</p>

[Quick start](#quick-start) · [Change a definition](#change-a-protocol-definition) · [Repository guide](#repository-guide) · [Contributing](CONTRIBUTING.md)

## Quick start

**Toolchain** · Go 1.26.2+

This project builds independently. Run the commands from the repository root.

```sh
go build ./...
go test ./...
```

The Go bindings are checked in. The build and error conversion tests require neither a running service nor code generation.

## Replies and threads

Each reply appears in the conversation timeline. Send only the immediate target in `reply_to_message_id`. The server resolves the target within the conversation and returns `thread_root_id`. Top-level messages omit both fields. The conversation ID and root message ID jointly identify a thread.

| Message ID | Direct target | Thread root | Timeline |
| --- | --- | --- | --- |
| 101 | — | — | Start a discussion |
| 102 | 101 | 101 | Reply to the original message |
| 103 | — | — | Start a separate discussion |
| 104 | 102 | 101 | Answer 102 in the same thread |
| 105 | 101 | 101 | Answer 101 directly |

`GetThreadHistory` returns the root separately. For root 101 and a limit of 2, the latest page contains 105 and 104. Passing `before_message_id = 104` returns 102. Passing `after_message_id = 102` returns 104 and 105. Page using reply IDs only. Hidden roots are omitted. Recalled roots retain a placeholder and replies keep their original thread. Neither history query marks messages as read.

On opening a conversation, keep the previous read position for scrolling and call `MarkAsRead` with the latest ID observed at entry. Moving from 100 to 300 clears 200 unread messages even if all are replies. Leaving early never resets the position to 100. A subsequent message 301 counts as one unread. Stream updates and edits reuse their message ID. Threads share the conversation read position.

Both history queries accept at most one cursor direction. Use `after_message_id = 0` for the oldest visible entries. A supplied `before_message_id` must be positive. An exhausted page is empty. If neither the root nor any reply is visible, the thread query returns `NOT_FOUND`.

Live and replayed events carry only the direct target ID in the reply context. Clients can render previews from messages visible to the active account or fetch them with an authenticated query. Clear previews of deleted or recalled targets. Read receipts report the committed position. Stale requests cannot move it backwards, and future IDs cannot acknowledge messages yet to arrive.

See the [service definition](proto/api/v1/message_service.proto) and [contract tests](contract/thread_test.go).

## Change a protocol definition

For a message change, compare the [service definition](proto/api/v1/message_service.proto) with the [shared message types](proto/shared/v1/message.proto). Install Make and the Buf CLI and put `protoc-gen-go` and `protoc-gen-connect-go` on `PATH`.

```sh
make generate
go test ./errors -run TestConnectErrorRoundTrip
go test ./...
```

Review the generated diff in `gen/go/`. The [Go](proto/buf.gen.go.yaml) and [Connect](proto/buf.gen.connect.yaml) templates control the output. Edit the source definitions directly.

## Update consumers

| Consumer | How to update |
| --- | --- |
| `kerynex-cli` · `kerynex-x` · `kerynex-server` | Use the local Go bindings and run `go test ./...` in each repository |
| `kerynex-android` | `./gradlew generateProtocol` |
| `kerynex-desktop` | `pnpm generate` |
| `kerynex-site` | `pnpm gen` |
| `kerynex-server` interservice messages | Run `make generate` if the interservice definitions change |

## Repository guide

| Path | Purpose |
| --- | --- |
| [`proto/api/v1/`](proto/api/v1/) | Service APIs and gateway frames |
| [`proto/shared/v1/`](proto/shared/v1/) | Messages, updates, error codes and field options |
| [`errors/`](errors/) | Go business errors and Connect status mapping |
| [`gen/go/`](gen/go/) | Generated Go types and Connect interfaces |

## Releases

Push a new stable `vMAJOR.MINOR.PATCH` tag on a commit already merged into `main`. The [workflow](.github/workflows/verify.yml) verifies the code, tag ancestry and version order before publishing a [GitHub Release](https://github.com/kerynex/kerynex-proto/releases). The source release includes verified Go bindings. Consumers can update their Go module versions or check out tags independently.

## Community

Project policies and issue forms are in Simplified Chinese.

[Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Security reporting](SECURITY.md)

## License

The source code and documentation are licensed under the [Mozilla Public License 2.0](LICENSE) (MPL-2.0). Third-party components retain their own licenses.

The license grants no trademark rights to the Kerynex name or logo. Please identify the publisher of any derivative distribution and avoid implying official endorsement.
