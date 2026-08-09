# Net Stress Tool

一款基于 **Go + Wails + Vue 3 + ECharts** 构建的桌面 HTTP 压力测试工具。

## 功能特性

### 四种压测模式

| 模式 | 说明 |
|------|------|
| **固定请求数** | 指定总请求数和并发数，发送完毕后自动停止 |
| **固定时长** | 在指定时间内以固定并发数持续发送请求 |
| **阶梯加压** | 分多个阶段逐步增加并发数，观察不同压力下的系统表现 |
| **恒定 QPS** | 设定目标 QPS，工具自动调节发送速率维持恒定吞吐 |

### 实时监控

- 当前 QPS、平均延迟、P99 延迟、成功率等关键指标卡片
- QPS 实时曲线 & 延迟趋势折线图
- 延迟分布柱状图 & 状态码饼图
- 每 500ms 自动刷新数据

### 压测报告

- 请求统计：总数、成功/失败数、成功率、运行时长
- 吞吐量：平均 QPS、总传输字节、每秒传输速率
- 延迟统计：最小、最大、平均、P50/P90/P95/P99
- 状态码分布统计（状态码 0 显示为"超时/网络错误"）
- QPS 时间线 & 延迟时间线图表
- 支持导出 **JSON** / **CSV** 格式报告

### cURL 导入

支持粘贴 cURL 命令，自动解析并填充请求方法、URL、请求头、请求体等配置。

### 配置持久化

压测模式和 HTTP 请求配置自动保存到本地，下次启动时恢复上一次的配置。

## 技术栈

| 层 | 技术 |
|----|------|
| 后端 | Go 1.24+ |
| 桌面框架 | [Wails v2](https://wails.io/) |
| 前端 | Vue 3 + Vite |
| 图表 | [ECharts](https://echarts.apache.org/) |

## 项目结构

```
net_stress_tool/
├── app/                    # Go 后端
│   ├── models.go           # 数据模型定义
│   ├── metrics.go          # 线程安全指标收集器
│   ├── engine.go           # 压测引擎核心
│   ├── worker.go           # HTTP 请求执行器
│   ├── rate_limiter.go     # Token Bucket 速率控制
│   └── app.go              # Wails 绑定层
├── frontend/
│   └── src/
│       ├── App.vue         # 主布局 & 状态管理
│       ├── views/
│       │   ├── ConfigView.vue   # 配置页面
│       │   ├── LiveView.vue     # 实时监控页面
│       │   └── ReportView.vue   # 报告页面
│       └── components/
│           ├── RequestForm.vue  # 请求配置表单（含 cURL 解析）
│           ├── ModeSelector.vue # 压测模式选择器
│           └── LiveChart.vue    # ECharts 图表封装
├── main.go                 # 程序入口
├── go.mod
└── wails.json
```

## 构建 & 运行

### 环境要求

- Go 1.24+
- Node.js 18+
- [Wails CLI](https://wails.io/docs/gettingstarted/installation) v2

### 开发模式

```bash
wails dev
```

### 生产构建

```bash
wails build
```

构建产物位于 `build/bin/net-stress-tool.exe`。

## 截图

> TODO

## License

MIT
