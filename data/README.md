# 本机数据目录

仓库只跟踪本说明。首次运行 `./school init <邮箱>` 时会生成：

- `State/postgres/`：账号、模型配置、知识库元数据、切片和向量。
- `State/files/`：应用保存的文件；`State/redis/` 和 `State/docreader-auth/`：运行状态和服务凭据。
- `KnowledgeBase/`、`Database/`：供本机保留原始资料和目录信息。放入文件不会自动入库，请在知识库页面上传。

不要将这些目录提交到 Git。迁移时应保管原安装的 `runtime/.env`、`runtime/config/` 和完整数据；避免在数据库写入时直接复制数据目录。
