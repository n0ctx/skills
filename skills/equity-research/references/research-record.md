# 历史记录
在用户指定目录或当前可写工作区下使用 `research/<市场-代码>/<UTC时间戳>/`，保存 report.html 和 record.json；不得覆盖旧记录。无写权限则交付可保存内容并说明。无需数据库或后台服务。

record.json 建议字段：schema_version, instrument, as_of, price, currency, objective, constraints, horizon, action, sizing, execution, thesis, implied_expectations, evidence, assumptions, competing_hypotheses, forecasts, invalidation, risks, alternatives, flow_hypotheses, confidence, prior_record, changes, verification。证据包含来源和日期；预测包含观察指标、期限、条件及结果（未知为 null）；资金假设包含参与者类型、行为、行为置信度、身份置信度、数据等级、可在后续数据或披露中核对的预测；缺失值用 null 而非虚构。记录应精简、可独立理解。

后续先读最新记录和必要旧记录，核实数据时效；比较现实变化、原逻辑证实或证伪、当前价格下的新决策。记录新版本并引用旧版本，不修改旧预测。复盘按当时可获得信息评价推理与风险控制，区分运气和能力，识别系统性偏差；资金假设在定期报告或股东名单披露后核对命中情况。
