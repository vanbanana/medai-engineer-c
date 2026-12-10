# 系统架构与依赖
## 现状
Go 1.23 独立模块；d2audit 使用 YAML + expr；d3group 使用 JSON表 + 原子指针；d4coding 提供纯质控函数和 AI/Repository 接口。cintegration 使用 net/http 提供演示边界（实际项目 Gin 由 B 负责装配）。
```
HTTP demo / B Gin 适配器
           |
   application service (C)
     /        |        \
 d2audit   d3group    d4coding
 pure rules pure table  ports (AI/Repo)
     |        |         |
 config     config      B read views / D adapter
```
调用方向：外层依赖内层，领域不得引用网关、JWT、GORM、ClickHouse 连接等具体实现。C 传出错误语义，B 负责统一身份和授权；C 服务仍必须接收已验证的 actor/scope 并防止无范围操作。

## 拟拆目录（不是已实现）
- d2audit/{domain,application,rules,repository}：规则定义/编译、审核结果、工单命令、反馈与证据。
- d3group/{domain,grouper,formula,analysis,repository}：归组匹配、估算计算、报表读模型。
- d4coding/{domain,qc,application,port}：病案质量、编码流程、AI调用抽象。
- cintegration：仅 demo 适配；正式集成迁移到 B 认可的装配点，不引入第二套鉴权/迁移。
同一模块小型时可暂维持单包；文件长度/职责或依赖方向冲突才拆包，避免为了目录而拆。

## 非功能性
并发读规则与表使用不可变快照；每次请求锁住版本引用，切换不影响进行中的计算。规则更新先完整编译校验后原子替换。批量需 pin 版本、有限 worker pool、context 取消；结果按业务键去重并附版本。统计通过异步读模型，不能拖慢审核事务。同步接口不依赖 ClickHouse 写入成功。
