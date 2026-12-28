# 参与思辨 Sophia

请先阅读 [README](README.md) 并从仓库根目录用 `./school start` 启动自己的本机实例。团队在这里维护哲学与设计研读界面；如果发现上游通用问题，可以在 [WeKnora](https://github.com/Tencent/WeKnora) 单独反馈。

## 分工和评审

1. 在 [Issues](https://github.com/rangeegnar/ecnu-sophia/issues) 中描述使用场景、现有表现和期望结果。开始前认领任务，避免重复修改。
2. 从最新的 `main` 建立 `feat/…`、`fix/…` 或 `docs/…` 分支。无写权限请先 Fork，用自己的仓库地址克隆。
3. 每次 PR 聚焦一个问题。沿用现有组件、主题变量和多语言文案，避免另起一套导航或登录页。
4. 在 `src/frontend/src/` 修改界面，保存后从仓库根目录用 `./school build` 验证前端，执行 `./school start` 更新自己的站点。检查窄屏、桌面及明暗主题；后端改动请另附覆盖该改动的测试结果。默认的预构建镜像不会加载你修改的 Go 代码。
5. 向本仓库的 `main` 发起 PR，关联 Issue。请另一位同学复核后再合并。

## 代码和数据边界

- 公开讨论仅使用可公开的样例。截图请遮盖真实邮箱、模型密钥、内网地址、课程资料和聊天记录。
- 只提交必要的源文件。先执行 `git diff --cached --stat` 和 `git diff --cached`；不要强制添加被忽略的文件。
- 不要向浏览器注入 API 密钥，尤其不要使用 `VITE_*` 存放密钥。不要在自动化测试中使用真实校园额度。
- 本项目独立于学校和 WeKnora 官方；保留上游版权、许可和依赖声明。
