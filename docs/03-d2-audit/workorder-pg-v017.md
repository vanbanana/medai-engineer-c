# D2 工作单、批量审核与本地性能闭环 v0.17

实际 PostgreSQL 16.16 / Go 1.23.12；合成规则，不代表医保政策。
SQL迁移 `backend/sql/002_workorder.sql`；c_workorder 以院区+ID为主键，保存工作单与科室；c_workorder_review 以院区+工单+请求ID去重，版本唯一与外键。Go事务行锁、CAS、复核记录与回放结果一并提交。相同请求同内容返回原结果，异内容/过期版本拒绝。未确认工单为NEW，人工确认CONFIRMED/误报FALSE_POSITIVE，主管才能重开。初始工单没有独立创建审计事件，当前审计是复核事件。

## 运行与交接
```sh
export PG_BIN=/path/to/pg16/bin PG_SHARE=/path/to/pg16/share
cd backend
./sql/verify-workorder.sh
```
脚本新建本地临时库和随机SCRAM口令，回环，真实SQL迁移，从空库跑实际 HTTP、停止重启和万例压力测试；不会执行生产数据迁移。可信身份来自 host resolver，不读取客户端 actor。主demo可选 `DEMO_WORKORDER_DSN` （已迁移专用合成库），严格回环；固定 demo 身份不是生产鉴权；只接 synthetic- 患者引用。
- POST /demo/audit/batch：version, workers, items[{caseRef,revision,case}]；固定版本批量执行，逐命中幂等落库。每个工作单独立事务；部分写失败返回503，可重放补齐；不宣称批次整体原子或异步生产任务。
- GET /demo/audit/workorders?deptId=X：院区/科室查询，最多200条本地预览。
- POST /demo/audit/workorders/{id}：requestId, expectedRevision, target, reason；调用方身份及主管权限由受信resolver；未提供trace时用requestId方便重放。
- GET /demo/audit/workorders/{id}/history：复核审计历史。
- 真实合成2例成功、1条命中，同院区重放不增加；A/B隔离，A确认后重启A rev2 / B rev1，1审计行。

## 本地性能硬门
冻结100次单病例HTTP P95 <800ms；固定20批×500=10000病例，10%年龄合成规则命中；10000成功、0失败/跳过、1000工作单实存，完整客户端HTTP+规则+PG写入 <10min。实际数据详见 docs/evidence/v017-workorder-pg.txt。测量包含真实回环网络、序列化、批次执行及PG插入；单病例接口不含医院上游资料查源。无真实HIS、正式规则、生产DB/网络、临床性能或真实一致率承诺；本地 QA03 B 通过、正式验收独立。

默认全量race-cover未设置外部DB/ClickHouse环境变量时会跳过环境依赖集成测试；其语句覆盖率不与之前版本比较。真正PG用例由上述脚本单独执行，并在备份恢复后重跑。
