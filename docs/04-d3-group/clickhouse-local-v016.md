# D3 ClickHouse 24.8 本地真实分析闭环
官方 ClickHouse 24.8.14.39 amd64 包源：
https://packages.clickhouse.com/deb/pool/main/c/clickhouse/clickhouse-common-static_24.8.14.39_amd64.deb
官方 stable amd64 Packages.gz 索引 SHA256 f0907dfa15250cbb0227777e083283e9954bd1d8c405bb5a596d6859b7c3bfe3，实际包146254524字节，校验通过。工具 `clickhouse local --version` 实际24.8.14.39 official build。

数据层：显式 Atomic 库、MergeTree 宽表；逻辑视图按地区/版本/病例ID分组，重复完全相同折叠、冲突拒绝。不会假设后台合并已发生。查询固定模板、参数绑定；基准冲突拒绝，零基准/部分缺失指数null，保留覆盖数量。两次不同本地进程查询同一数据库，证明确实持久。

执行：
```sh
export CLICKHOUSE_BIN=/path/to/verified/clickhouse
cd backend
./clickhouse/verify.sh
go test ./internal/cintegration -run TestClickHouseHTTP -v
```
实际三例：费用 13000 分，CMI 1.6、TI 1、CI 7/6（ClickHouse Float64容差1e-12）；科室X两例，11000分、CMI1.8、TI/CI .75；空集合计0，三指数null。不同版本排除、重复记录不重复计、冲突拒绝；明细三行金额加总13000。证据 docs/evidence/v016-clickhouse.txt。

可选主服务 `DEMO_CLICKHOUSE_BIN=/path/to/clickhouse DEMO_CLICKHOUSE_PATH=/path/to/seeded/db go run ./cmd/demo`；仅回环本地。GET /api/v1/group/analysis?region=demo&version=v1 获取真实引擎聚合；GET /demo/group/detail?region=demo&version=v1&deptId=X 下钻。真实 HTTP 集成测试用独立临时库，冲突503而非伪造数据。内存旧接口仍兼容。引擎结果字段为数字（与旧内存精确分数字符串区别），本地拟议，生产小数口径需B/C确认。

限制：课程合成，非真实医院；没有B宽表ETL、数据鉴权、生产ClickHouse server、真实时间/规模压测或正式导出权限。clickhouse-local按读取进程串行，非生产查询方案；不冒充临床一致率。 
