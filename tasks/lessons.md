# Lessons

- 处理交易所新增市场的 `market is not defined` 时，不能只停在配置 symbol 大小写；还要继续验证缓存市场中的 `LocalSymbol` 是否被恢复到 adapter 的动态映射，并以修正后的下一条实际运行错误闭环判断。
