<p align="center">
  <img src="frontend/src/assets/img/ecnu-sophia.svg" alt="华师思辨 · ECNU / Sophia" width="240">
</p>

# 思辨 Sophia · 哲学与人文设计知识库

**设计之前，先思考。** Sophia 是一个基于 [Tencent WeKnora v0.9.3](https://github.com/Tencent/WeKnora/tree/v0.9.3) 的学生协作项目。我们想把原典阅读、文献检索和设计讨论放在同一个工作台里。例如，研究“留白”时，先找到《道德经》第十一章的原句，再讨论它与空间设计的关系。

项目保留 WeKnora 的登录页、侧栏、知识库和模型管理流程。华师主题包含中英文字标、明暗配色、图标与研读示例。**这是独立学习项目，不是校方系统，登录不使用校园统一身份认证。**

[快速启动](#快速启动) · [配置模型](#配置模型) · [参与开发](#参与开发) · [提交问题](https://github.com/rangeegnar/ecnu-sophia/issues)

![思辨登录页：左侧展示研读示例，右侧为本地账号登录表单](docs/sophia-login.png)

## 快速启动

适用于 Linux、macOS 和 Windows 的 WSL2。请先安装 Git、Bash、OpenSSL 及带 Compose 插件的 Docker。推荐使用 Docker Compose v5；使用 v2 时需支持 `!override` 和 `!reset`。在 WSL 中建议放在 `~/` 下。

```bash
git clone https://github.com/rangeegnar/ecnu-sophia.git
cd ecnu-sophia
./dev up
```

首次启动会生成仅保存在本机的 `.env`、拉取镜像并安装前端依赖。**不需要 GPU、模型权重或校园密钥即可启动界面。** 如果镜像或 npm 包下载较慢，可用 `./dev ps` 和 `./dev logs` 查看进度。

1. 打开 [本机开发站](http://127.0.0.1:5173/login)，点击「创建账户」，用自己的测试邮箱注册开发账号。不要填写学校密码。
2. 打开「知识库」看页面和交互。新环境是空库，仓库不含任何同学的文档、账号、聊天记录或向量数据。
3. 修改 `frontend/src/` 下的 Vue 组件，保存后 Vite 会刷新页面。开发后端健康检查：[127.0.0.1:18881/health](http://127.0.0.1:18881/health)。

| 命令 | 用途 |
| --- | --- |
| `./dev check` | 检查 Compose 配置，必要时生成本地环境文件 |
| `./dev up` | 启动独立的开发环境 |
| `./dev ps` / `./dev logs` | 检查服务状态 / 前端日志 |
| `./dev build` | 在运行中的前端容器里验证生产构建 |
| `./dev stop` | 停止开发环境，保留本地数据卷 |

开发项目名为 `ecnu-sophia-dev`。请用上述命令启动，原生 `docker-compose.yml` 单独运行不会加载协作配置。不要把自己已有的部署配置复制过来，也不要在保留数据库的同时随意删除 `.env`。

## 配置模型

项目约定只使用获批的校园 API。登录后进入 **设置 → 模型管理 → 添加模型 → API**，按用途分别填写学校提供的模型 ID、Base URL 和密钥。

- **对话**：问答和摘要。**Embedding**：文档和问题向量化。**Rerank**：需要时重排候选结果。
- 在新建知识库时选好模型，再去「文档 → 添加文档」。建议用一小段允许共享的文字验证检索与引文。
- 已有文档的知识库会锁定 Embedding 模型。切换不同模型或维度时，应在新库中重新生成向量，不能直接复用旧向量。
- 开发配置不启动本地推理服务。校园 API 是团队使用约定，不是后端强制白名单。未获授权时不要上传私人材料或发起计费调用。

## 参与开发

| 想调整的内容 | 代码入口 |
| --- | --- |
| 登录、注册与示例轮播 | [Login.vue](frontend/src/views/auth/Login.vue) · [图标与字标](frontend/src/assets/img/) |
| 导航与主题色 | [menu.vue](frontend/src/components/menu.vue) · [theme.css](frontend/src/assets/theme/theme.css) |
| 知识库和模型设置 | [knowledge](frontend/src/views/knowledge/) · [settings](frontend/src/views/settings/) |
| 多语言文案 | [locales](frontend/src/i18n/locales/) |
| 前端请求和后端路由 | [api](frontend/src/api/) · [router](internal/router/) |

默认开发环境运行**当前工作区的前端**，后端使用 WeKnora v0.9.3 预构建镜像。仓库也保留 Go 服务、文档解析服务及只读引文上下文接口的源码；更改 Go 代码不会被 Vite 热更新。旧版独立阅读桌、模型文件和个人部署脚本不在协作范围内。

请先阅读[协作指南](CONTRIBUTING.md)，再从 `main` 新建分支。没有写权限时先 Fork，再从个人仓库发起 Pull Request。

```bash
git switch -c feat/reading-card
# 修改代码后执行
./dev build
git add -p
git commit -m "feat: 调整研读卡片"
git push -u origin feat/reading-card
```

提交时说明改了什么、如何验证。界面改动请附桌面和窄屏截图，遮住邮箱、密钥和资料内容。切勿提交 `.env`、数据库、访问令牌或未获授权的文献。

## 来源与许可

本仓库基于 WeKnora v0.9.3 的源码快照，保留上游版权、[许可证](LICENSE)和[第三方声明](THIRD_PARTY_NOTICES.md)。[上游中文说明](README_CN.md)介绍通用功能；本仓库的启动方式及端口以本页为准。
