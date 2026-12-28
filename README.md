<p align="center">
  <img src="src/frontend/src/assets/img/ecnu-sophia.svg" alt="华师思辨 · ECNU / Sophia" width="240">
</p>

# 思辨 Sophia · 哲学与人文设计知识库

**设计之前，先思考。** Sophia 是一个基于 [Tencent WeKnora v0.9.3](https://github.com/Tencent/WeKnora/tree/v0.9.3) 的学生协作项目。我们把原典阅读、文献检索和设计讨论放在一个工作台里。例如，研究“留白”时，先找到《道德经》第十一章的原句，再讨论它与空间设计的关系。

界面保留 WeKnora 的登录、知识库、智能体和模型管理流程，使用华师主题。**这是独立学习项目，不是校方系统。请勿使用校园统一身份认证密码。**

[快速部署](#快速部署) · [目录结构](#目录结构) · [模型和资料](#模型和资料) · [协作开发](CONTRIBUTING.md) · [提交问题](https://github.com/rangeegnar/ecnu-sophia/issues)

![思辨登录页与创建账户入口](src/docs/sophia-login.png)

## 快速部署

目标环境为 Linux 或 Windows 的 WSL2（Ubuntu）。需要 Git、Bash、Python 3、curl、Docker 和支持 `include`、`!override`、`!reset` 的 Compose 插件。验证环境使用 Compose v5。WSL 请在 Linux 主目录内操作，不要把数据库放在挂载的 Windows 盘上。首次构建需要访问 Docker 镜像仓库和 npm，不需要 GPU 或本地模型。

```bash
git clone https://github.com/rangeegnar/ecnu-sophia.git
cd ecnu-sophia
./school start
```

1. 根据提示填写**准备注册的管理员邮箱**，不是邮箱密码。非交互运行可先执行 `./school init <管理员邮箱>`，然后执行 `./school start`。脚本只在本机生成数据库密码、签名密钥和加密密钥。
2. 等终端出现登录地址，打开 [正式站](http://127.0.0.1:18780/login)，选择「创建账户」。使用刚才填写的邮箱注册，第一个匹配的账号在尚无管理员时获得系统管理员权限。**没有默认账号或密码。**
3. 创建所需账号后执行 `./school lock` 关闭公开注册，再执行 `./school check`。启动只监听本机回环地址，不要在开放注册时将站点暴露到公网。

该部署只启动一套正式站。前端由本仓库的源码构建，后端和文档解析使用 WeKnora v0.9.3 镜像，数据写入本机 `data/State/`。克隆代码不会带来原站点的用户、文档、模型密钥或向量。

## 目录结构

```text
ecnu-sophia/
├── school                  # 在仓库根目录启动、停止和检查正式站
├── compose.yaml            # Compose 入口，加载初始化后的 runtime 配置
├── Start.cmd / Stop.cmd / Import.cmd
├── runtime/
│   ├── bootstrap.py        # 新安装的本机初始化
│   ├── templates/          # 环境、端口、Nginx、模型策略模板
│   ├── api-only.sql        # 限制本地模型配置
│   └── .env、config/       # 仅在本机生成，不入库
├── data/                   # Git 中只保留说明；以下目录由脚本创建
│   ├── State/              # 数据库、上传文件、Redis、解析服务凭据
│   ├── KnowledgeBase/      # 本机原始资料
│   └── Database/           # 本机目录信息
└── src/                    # 应用源码与上游文档
    ├── frontend/           # Vue 页面、主题、图标
    ├── internal/           # Go 服务
    └── docreader/          # 文档解析
```

仓库根目录是 `ecnu-sophia/`，不是 `src/`。请使用根目录的 `./school` 加载部署配置。不要直接运行 `src/docker-compose.yml` 或把旧仓库整个复制进 `src/`。

## 日常操作

| 命令 | 作用 |
| --- | --- |
| `./school start` | 首次初始化或在保留数据的前提下启动；自动构建前端 |
| `./school status` | 查看容器状态和端口 |
| `./school check` | 检查登录页、[后端健康接口](http://127.0.0.1:18781/health)和数据库模型约束 |
| `./school lock` | 关闭公开注册并应用配置 |
| `./school build` | 只构建前端镜像，运行中的界面在下一次 start 后更新 |
| `./school logs` | 查看近期日志；分享前移除私人信息 |
| `./school stop` | 停止服务，不删除数据 |

Windows 可在 WSL 的项目目录双击 `Start.cmd` 或 `Stop.cmd`。`Import.cmd` 只打开知识库页，不会自动上传或产生模型费用。若修改默认端口，请用终端显示的地址。

- **更新**：先保存本地修改，执行 `git pull --ff-only`，再执行 `./school start`。启动时会复用已有配置。使用旧版平铺源码目录的同学，建议在旁边重新克隆，避免把原站数据或环境文件一起移动。
- **配置**：新安装会在 `runtime/` 生成指向仓库模板的相对链接，并复制一份可写的应用配置。端口冲突时同步调整 `runtime/.env` 中的 `FRONTEND_PORT`、`FRONTEND_BASE_URL` 和 `APP_PORT`。不要删除或重新生成已有数据库配套的密钥。
- **已迁入的旧站**：保留原有镜像校验、注册设置和数据挂载，不会切换到新镜像；不支持自动覆盖式初始化、构建或更改注册策略。新安装不需要这些私有文件。

## 模型和资料

登录后进入 [设置 → 模型管理](http://127.0.0.1:18780/platform/settings?section=models)，选择「添加模型 → API」。按需配置学校批准的对话、Embedding 和 Rerank 服务，密钥只在本机填写。项目不启动本地推理服务，拒绝本地模型来源、非 HTTPS 地址和常见本地域名。这不等于校方域名白名单。

选择向量模型后再创建知识库，通过「文档 → 添加文档」上传获准使用的资料。把文件放入 `data/KnowledgeBase/` 不会自动入库。切换向量模型或维度时需要重新向量化；建议另建知识库并先估算用量。详见[本机数据说明](data/README.md)。

## 参与开发

从最新的 `main` 建分支，修改 `src/frontend/src/`，在自己的安装中运行 `./school build` 验证。若修改 Go 或解析服务源码，需要另行构建对应镜像。提交前阅读[协作指南](CONTRIBUTING.md)，检查暂存区，勿上传真实数据、配置或密钥。

本项目基于 WeKnora v0.9.3 的源码快照，保留上游版权、[许可证](LICENSE)和[第三方声明](THIRD_PARTY_NOTICES.md)。[上游中文说明](src/README_CN.md)介绍通用功能，本项目的启动方式以本页为准。
