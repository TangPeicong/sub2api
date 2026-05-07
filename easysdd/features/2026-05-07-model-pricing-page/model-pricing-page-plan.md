# Fork 后实施模型报价页计划

## 摘要
- 使用 `PAT.txt` 里的 GitHub PAT 创建/复用 `Wei-Shaw/sub2api` 的 fork。
- 不在当前非 Git 目录直接开发，改为克隆 fork 到同级目录：`C:\Users\Administrator\Desktop\GPT项目\sub2api-fork`。
- 在 fork 仓库中实现“模型报价”原生页面，并保留当前已写好的中文方案文档作为需求依据。
- 全程不打印 PAT、不提交 `PAT.txt`，并在 fork 仓库中明确忽略该文件。

## GitHub 与仓库准备
- 读取 `PAT.txt` 仅用于 GitHub API/clone 认证，不在日志或提交中输出。
- 通过 GitHub REST API 检查 PAT 对应账号，并创建 fork：`POST /repos/Wei-Shaw/sub2api/forks`。
- 若 fork 已存在，则直接复用；若 fork 创建需要等待同步，则轮询到 fork 可访问。
- 克隆 fork 到 `C:\Users\Administrator\Desktop\GPT项目\sub2api-fork`，上游仓库配置为 `upstream=https://github.com/Wei-Shaw/sub2api.git`。
- 创建功能分支：`feature/model-pricing-page`。
- 将现有计划文档复制到 fork 仓库的 `easysdd/features/2026-05-07-model-pricing-page/model-pricing-page-plan.md`。

## 功能实现
- 后端新增登录用户只读接口：`GET /api/v1/model-prices/available`。
- 接口复用现有用户认证、可用分组、渠道可见性、用户专属倍率、`PricingService`、`BillingService`、`ModelPricingResolver`。
- 返回当前用户可用模型的实际报价，包含模型名、平台、可用分组、计费模式、standard 价格、fast 价格、缓存/图片/按次价格、区间价格和价格来源。
- 前端新增 `/model-prices` 页面，并在用户侧导航加入“模型报价”入口。
- 页面提供搜索、平台筛选、分组筛选、计费模式筛选、fast 支持筛选、缓存价格筛选和价格排序。
- 增加中英文 i18n 文案，桌面端使用高密度表格视图，移动端使用更易阅读的卡片布局。

## 验证与交付
- 后端测试覆盖未登录 401、用户可见范围、倍率计算、standard/fast 价格口径。
- 前端测试覆盖加载态、空状态、搜索、筛选、排序、价格格式化和响应式渲染。
- 执行后端相关测试、前端 typecheck/build。
- 提交到 fork 分支并推送，但暂不发布 Docker 镜像，除非后续明确要求。
- 推送后输出 fork 仓库地址、分支名、主要改动和验证结果。

## 安全假设
- `PAT.txt` 只作为本地临时凭据使用，不加入 Git、不复制到 fork、不写入文档。
- 当前 `sub2api-main` 保留为参考目录，不作为正式开发仓库。
- 后续自定义功能长期保留依赖 fork + 自维护 Docker 镜像，而不是继续使用官方镜像覆盖更新。
