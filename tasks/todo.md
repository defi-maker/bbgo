# 更新 main 并重放 Backpack 提交

- [x] 检查当前分支、工作区、远端和目标提交关系
- [x] 获取 `origin/main` 最新提交
- [x] 将 `1f4bdab19b254c6724ab726a098d666bead58767` 重放到最新基线之上
- [x] 解决重放冲突并确认 Backpack 功能语义完整
- [x] 运行相关测试及完整 Go 测试
- [x] 检查最终提交顺序和工作区状态

## Review

- `origin/main` 更新至 `1edb49104`。
- 原提交重放为 `b508acf8f`，位于最新 `origin/main` 之后。
- `git range-diff` 显示原提交与重放提交补丁一致。
- `go test ./pkg/exchange/backpack/...` 通过。
- `go test ./pkg/service -skip` 通过。
- `go test ./...` 的已知失败：上游 `examples/max-withdraw` 编译错误；本机 Redis 认证配置导致 `TestRedisPersistentService` 失败。相关失败路径与 `origin/main` 无差异。

# 修复 OKX 新市场的本地 symbol 映射

- [x] 确认 `xHOODUSDT` 应使用交易所 canonical symbol `XHOODUSDT`
- [x] 确认缓存 markets 已包含 `XHOODUSDT -> XHOOD-USDT`
- [x] 补充缓存 markets 恢复 OKX local symbol 映射的回归测试
- [x] 实现 markets-loaded 同步逻辑
- [x] 运行定向测试、OKX 全包测试和完整 Go 测试
- [x] 检查最终 diff、敏感信息和工作区状态

## Review

- `ExchangeSession.SetMarkets` 现在会把已加载的 MarketMap 传给需要 hydration 的交易所 adapter。
- OKX 从实时查询、文件缓存或内存缓存加载 markets 后，都会重建 global symbol 到 local instId 的映射。
- 回归覆盖 `XHOODUSDT -> XHOOD-USDT` 以及 session 到 exchange 的传播路径。
- `go test ./pkg/bbgo` 与 `go test ./pkg/exchange/okex/...` 通过，`go build -o /tmp/bbgo-okex-fixed ./cmd/bbgo` 通过。
- `go test ./...` 仅有两项既存环境/基线失败：`examples/max-withdraw` 的 MAX API 编译错误，以及本机 Redis 配置导致的 `TestRedisPersistentService` 失败。
- 已检查改动文件无凭证，并补充根目录 `.env` 的忽略规则。
