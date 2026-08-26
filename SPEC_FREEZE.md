# Foundation 规格冻结表

| 维度 | 冻结结论 |
|---|---|
| 业务边界 | 学生、学校教师、企业导师与安全人员协同实习全生命周期；不做电商、考勤 OA、库存或报表产品。 |
| 档位与容量 | `compact_10`；冻结基础项目最多 10 道后续题；本次 `task_count=10`。 |
| 持久化 | SQLite 真实关系数据库；启动执行版本化 migration，12 张关联表、外键、唯一约束和业务索引。 |
| migration | `schema_migrations` 记录版本；空库建表，已有库逐版本升级，重复启动幂等。 |
| 事务 | 岗位占用、实习安排和审计在同一事务；状态流转与审计同事务；失败 rollback。 |
| 状态机 | draft→signed→training→active→completed/terminated，非法迁移拒绝。 |
| 并发 | 岗位容量使用条件 UPDATE；实习 version 乐观锁；race 测试覆盖竞争。 |
| context | HTTP、service、repository、worker 全链路传播取消与超时。 |
| worker | jobs 表持久化任务、attempts、退避时间、永久错误记录；支持停止和重启恢复。 |
| 错误传播 | domain sentinel 错误经 `%w` 保留，HTTP 映射稳定错误码和状态。 |
| HTTP | 登录/撤销/过期会话，角色鉴权，请求 ID、恢复中间件、健康与就绪。 |
| 审计 | actor、action、entity、result、request_id、时间字段写入 audit_events。 |
| 测试 | 领域、服务、事务回滚、真实数据库迁移/重启、HTTP、并发、worker、分页、时间边界均覆盖。 |
| Docker | Go 1.23 多阶段构建，真实根入口 `.`，默认启动 `/app/apprenticeship`，8080 健康/就绪。 |
| 后续容量边界 | 岗位容量竞争、版本冲突、状态前置、证据与学分门禁、审计事务、worker 重试、会话生命周期、安全事件权限、分页过滤、重启恢复，共 10 个独立运行时边界。 |
