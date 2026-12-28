<p align="center">
  <img src="src/frontend/src/assets/img/ecnu-sophia.svg" alt="华师思辨 · ECNU / Sophia" width="220">
</p>

# 思辨 Sophia · 哲学与人文设计知识库

**设计之前，先思考。** *Before we design, we think.*

思辨 Sophia 是一个面向哲学阅读与设计讨论的学生协作项目。我们在 [WeKnora v0.9.3](https://github.com/Tencent/WeKnora/tree/v0.9.3) 的工作台上，把原典、论文和研读笔记放在一起。比如，讨论建筑里的「留白」时，可以先查《道德经》第十一章，再对照不同译本，分清哪些是原文，哪些是自己的设计解读。

[快速部署](#快速部署) · [模型和资料](#模型和资料) · [个人产物](#个人产物) · [日常操作](#日常操作) · [目录结构](#目录结构) · [参与开发](#参与开发) · [反馈问题](https://github.com/rangeegnar/ecnu-sophia/issues)

![思辨 Sophia 登录页：左侧为双语题签和四个阅读主题，右侧使用本机账号登录](src/docs/sophia-login.png)

> 这是独立学习项目，不是华东师范大学官方系统。请使用本机实例的账号和独立密码，不要输入校园统一身份认证密码。模型只接入学校批准的 API，不需要本地 GPU。

## 快速部署

使用 Linux 或 Windows 的 WSL2（Ubuntu）。准备好 Git、Bash、Python 3、curl、Docker 和支持 `include`、`!override`、`!reset` 的 Docker Compose 插件。首次构建需要访问镜像仓库和 npm。WSL 用户请在 Linux 主目录中操作，不要把数据库放在 Windows 挂载盘上。

```bash
git clone https://github.com/rangeegnar/ecnu-sophia.git
cd ecnu-sophia
./school start
```

1. **初始化。** 按提示填写准备注册的管理员邮箱，无需邮箱密码。非交互部署可先运行 `./school init your-email@example.org`，再运行 `./school start`。数据库密码、签名密钥和加密密钥在本机生成。
2. **注册。** 终端显示地址后，打开[本机登录页](http://127.0.0.1:18780/login)，选择「创建账户」，用上一步的邮箱注册。尚无系统管理员时，首个匹配该邮箱的账号将获得系统管理员权限。**没有默认账号或密码。**
3. **关闭公开注册。** 创建好所需账号后运行 `./school lock`，再用 `./school check` 检查服务。默认只监听本机回环地址，不要将开放注册的实例暴露到公网。

**只看见「登录」？** 上图是已关闭公开注册的实例。已有实例请使用已创建的账号，或联系该实例的管理员。克隆仓库不会同步其他同学的账号、文档、向量或 API 密钥。

## 模型和资料

### 接入校园 API

管理员打开[设置 → 模型管理](http://127.0.0.1:18780/platform/settings?section=models)，或点击知识库「待配置」提示旁的「模型管理」。选择「添加模型 → API」，按用途填写学校提供的 **Base URL、模型 ID 和 API Key**。这里添加的是接口配置，不需要上传模型权重。

| 用途 | 什么时候用 | 配置要点 |
| --- | --- | --- |
| 对话 | 根据资料回答问题、比较观点、生成摘要 | 在知识库设置里选择用于摘要的模型 |
| Embedding | 将文本转为向量，用于语义检索 | 建库前核对模型输出维度与索引维度 |
| ReRank | 给初步召回的段落重新排序 | 按需配置，不替代 Embedding |

纯文本研读无需视觉模型。没有获批的接口就保持相应功能停用。部署脚本限制本地模型来源、非 HTTPS 地址和常见本地域名，但**不会核验服务商是否获学校批准**。请勿将密钥写入源码、`VITE_*`、截图或 Issue。

<details>
<summary>查看模型管理界面 · 尚未添加模型时</summary>

![管理员可直接选择对话、Embedding 或 ReRank，进入对应的 API 配置表单](src/docs/sophia-models.png)

</details>

### 从文档到研读

1. **选择知识库。** 在左侧「知识库」新建或打开目标库。标有「待配置」时，先在该库设置里选择所需模型。仅在全局添加模型不会自动完成每个库的配置。
2. **添加文档。** 有编辑权限的成员可在「文档 → 添加文档」上传获准使用的资料。看不到入口时，请先核对当前空间和知识库权限。只读成员可查看授权内容，不能上传。把文件放进 `data/KnowledgeBase/` 不会自动入库。
3. **核对来源。** 等待文档处理完成，在「新对话」选定知识库后提问。例如：「只根据所选资料，对比两份译本对『无之以为用』的处理，分别列出原文和解释。」再打开引用的段落核对版本与上下文。

<details>
<summary>查看新对话界面 · 研读工作台</summary>

![思辨研读工作台：左侧为知识库和会话导航，中央是提问输入框](src/docs/sophia-chat.png)

</details>

**换了向量模型，旧文档怎么办？** 更换模型或维度后，旧向量不能直接当作新模型的检索索引。先保留原库和原始资料，确认可用的导出或重新解析方式，再估算调用量。建议另建匹配维度的知识库，先用少量文档验证检索效果，再决定是否批量导入。详见[本机数据说明](data/README.md)。

## 个人产物

登录后打开左侧[「产物」](http://127.0.0.1:18780/platform/artifacts)，点击文件名预览，点击右侧的下载按钮保存到电脑。**知识库放供检索的资料，「产物」放智能体为你生成的文件。** 保存为产物不会自动入库或向量化。

启用个人文件工具后，可以让两个智能体接着完成一份笔记：

1. 在「智能推理」中说：「把刚才对『留白』的讨论整理成原文、译文、设计解读三栏，实际保存为 `留白研读.md`。」
2. 同一账号、同一工作区，换一个已启用工具的智能体，新开对话说：「读取我的 `留白研读.md`，把标题『设计解读』改为『设计解读与疑问』，保存后读回核对。」
3. 回到「产物」查看结果。同一会话内的修改按版本归组；换会话编辑时，新版归属当前回答，原会话保留原件。按文件名读取时取自己可见的最新版本。

不同账号可以各自保存同名文件。服务端按工作区、登录用户和会话归属检查权限，下载时再次鉴权。**同学之间请使用独立账号**，不要共用登录信息。工具只处理自己通过这些工具创建的 UTF-8 文本文件（`.md`、`.txt`、`.csv`、`.tsv`、`.json`），单个文件最大 2 MiB。不需要开启沙箱，也不提供对主机目录的访问。

<details>
<summary>维护者：如何在新安装中启用个人文件工具</summary>

默认的上游后端镜像不包含这组工具，单独执行 `./school build` 只会构建前端。以下步骤适用于**已初始化的新安装**；已迁移且锁定镜像的实例不要套用。

1. 在仓库根目录从本项目源码构建后端，并将指向模板的符号链接换成本机配置副本。已有的普通文件无需复制。

   ```bash
   docker build -f src/docker/Dockerfile.app -t ecnu-sophia-app:local src
   if [ -L runtime/api.yaml ]; then
     cp --remove-destination runtime/templates/api.yaml runtime/api.yaml
   fi
   ```

2. 编辑本机 `runtime/api.yaml` 中已有的 `services.app`，合并以下字段，保留其他配置。示例中的 `42` 是虚构的工作区 ID，请替换为本机实际值；每个智能体都要写完整的 `工作区ID:智能体ID`，多个条目用英文逗号分隔，不加空格。

   ```yaml
   services:
     app:
       image: ecnu-sophia-app:local
       environment:
         SOPHIA_PERSONAL_FILE_AGENTS: "42:builtin-smart-reasoning,42:builtin-wiki-researcher"
         WEKNORA_SANDBOX_DOCKER_ENABLED: "false"
   ```

3. 执行 `./school start`，再执行 `./school check`。只对列出的智能体、网页端普通会话和智能推理模式生效。新建智能体不会自动加入；移除配置项并重新启动即可停用工具，不会删除已有产物。

[权限回归测试](src/internal/handler/session/personal_files_test.go)使用两个测试身份和内存存储，不调用校园 API。已安装 Go 1.26 和 C 编译器的开发者可在仓库根目录运行：

```bash
(cd src && go test ./internal/handler/session -run '^TestPersonalFilesOwnership$' -count=1)
```

</details>

## 日常操作

在仓库根目录运行 `./school`，不要直接启动 `src/docker-compose.yml`。下表适用于按上文新安装的实例。

| 命令 | 作用 |
| --- | --- |
| `./school start` | 初始化或复用现有配置，构建前端并启动服务 |
| `./school status` | 查看容器状态和端口 |
| `./school check` | 检查登录页、[后端健康接口](http://127.0.0.1:18781/health)和数据库模型约束 |
| `./school lock` | 关闭公开注册并应用配置 |
| `./school build` | 只构建前端镜像；再次运行 `./school start` 才会更新站点 |
| `./school logs` | 查看近期日志，分享前请移除私人信息 |
| `./school stop` | 停止服务，保留数据 |

- **Windows 入口**：可在 WSL 的项目目录双击 `Start.cmd` 或 `Stop.cmd`。`Import.cmd` 只打开知识库页，不会自动上传或调用模型。
- **更新代码**：保存本地工作后，在 `main` 上执行 `git pull --ff-only`，再运行 `./school start`。端口冲突时同步调整 `runtime/.env` 中的 `FRONTEND_PORT`、`FRONTEND_BASE_URL` 和 `APP_PORT`，以终端显示的地址为准。
- **迁移过的旧站**：沿用原有镜像、注册设置和数据挂载。`./school start` 不会自动换成新版前端，`init`、`build` 和 `lock` 也不会覆盖旧部署。需要验证新版时，请在独立目录安装并使用不同端口。不要删除或重新生成旧数据库配套的密钥。

## 目录结构

```text
ecnu-sophia/
├── school                  # 启动、停止和检查服务
├── compose.yaml            # 加载本机 runtime 配置
├── Start.cmd / Stop.cmd / Import.cmd
├── runtime/
│   ├── bootstrap.py        # 首次安装与注册策略
│   ├── templates/          # 环境、端口、Nginx 和模型策略模板
│   ├── api-only.sql        # 限制本地模型配置
│   └── .env、config/       # 本机生成，不入库
├── data/                   # 仓库中只保留说明
│   ├── State/              # 数据库、上传文件、Redis、解析服务凭据
│   ├── KnowledgeBase/      # 本机原始资料
│   └── Database/           # 本机目录信息
└── src/
    ├── frontend/src/       # Vue 页面、主题、图标与多语言文案
    ├── internal/           # Go 服务
    └── docreader/          # 文档解析
```

## 参与开发

先在 [Issues](https://github.com/rangeegnar/ecnu-sophia/issues) 认领任务，再从最新的 `main` 建分支。没有写权限的同学请先 Fork，具体流程见[协作指南](CONTRIBUTING.md)。

```bash
git switch main
git pull --ff-only
git switch -c feat/reading-layout
```

前端沿用 WeKnora 的布局、权限和操作入口。修改[页面](src/frontend/src/views/)时，请复用[主题变量](src/frontend/src/assets/theme/theme.css)，同步更新[多语言文案](src/frontend/src/i18n/locales/)。在自己的新安装中运行 `./school build` 和 `./school start`，检查桌面、窄屏和明暗主题。默认后端和解析服务使用预构建镜像，修改 Go 或解析器源码需另行构建对应镜像。

提交前检查 `git diff --cached`。PR 请附脱敏的真实界面截图与验证步骤，不要提交账号、密钥、课程资料或数据库。请另一位同学复核后再合并到 `main`。

---

项目保留 WeKnora 的上游版权、[许可证](LICENSE)和[第三方声明](THIRD_PARTY_NOTICES.md)。通用功能见[上游中文说明](src/README_CN.md)，本项目的部署方式以本页为准。
