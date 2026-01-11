# 贡献指南

感谢您对 Wildcard Higress Controller 项目的关注！我们欢迎所有形式的贡献。

## 行为准则

本项目采用了贡献者公约定义的行为准则。参与本项目即表示您同意遵守其条款。

## 如何贡献

### 报告 Bug

如果您发现了 bug，请通过 [GitHub Issues](https://github.com/yourusername/wildcard-higress/issues) 报告。

在提交 bug 报告时，请包含：

- 清晰的标题和描述
- 重现步骤
- 预期行为和实际行为
- 环境信息（Kubernetes 版本、Go 版本等）
- 相关日志或截图

### 提出功能建议

我们欢迎新功能建议！请通过 [GitHub Issues](https://github.com/yourusername/wildcard-higress/issues) 提交。

在提交功能建议时，请包含：

- 功能的详细描述
- 使用场景
- 可能的实现方案
- 是否愿意实现该功能

### 提交代码

#### 开发流程

1. **Fork 仓库**
   ```bash
   # 在 GitHub 上 Fork 仓库，然后克隆到本地
   git clone https://github.com/your-username/wildcard-higress.git
   cd wildcard-higress
   ```

2. **创建分支**
   ```bash
   # 从 main 分支创建新分支
   git checkout -b feature/your-feature-name
   ```

3. **开发和测试**
   ```bash
   # 安装依赖
   go mod download
   
   # 运行测试
   make test
   
   # 代码格式化
   make fmt
   
   # 代码检查
   make vet
   ```

4. **提交更改**
   ```bash
   # 添加更改
   git add .
   
   # 提交（请使用有意义的提交信息）
   git commit -m "feat: add new feature"
   ```

5. **推送到 GitHub**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **创建 Pull Request**
   - 在 GitHub 上创建 Pull Request
   - 填写 PR 模板
   - 等待代码审查

#### 提交信息规范

我们使用 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

- `feat:` 新功能
- `fix:` Bug 修复
- `docs:` 文档更新
- `style:` 代码格式调整（不影响代码逻辑）
- `refactor:` 代码重构
- `test:` 测试相关
- `chore:` 构建过程或辅助工具的变动

示例：
```
feat: add ConfigMap controller for domain management
fix: resolve service discovery issue in multi-namespace
docs: update README with new examples
```

#### 代码规范

- 遵循 Go 官方代码规范
- 使用 `gofmt` 格式化代码
- 使用 `golangci-lint` 进行代码检查
- 为新功能添加单元测试
- 保持测试覆盖率在 80% 以上
- 添加必要的注释和文档

#### Pull Request 要求

- PR 标题清晰明了
- 描述中说明更改的内容和原因
- 关联相关的 Issue
- 确保所有测试通过
- 确保代码通过 lint 检查
- 更新相关文档

### 文档贡献

文档改进同样重要！您可以：

- 修复文档中的错误
- 改进文档的清晰度
- 添加使用示例
- 翻译文档

## 开发环境设置

### 前置要求

- Go 1.21+
- Docker
- kubectl
- kind 或其他 Kubernetes 集群

### 本地开发

```bash
# 1. 克隆仓库
git clone https://github.com/yourusername/wildcard-higress.git
cd wildcard-higress

# 2. 安装依赖
go mod download

# 3. 运行测试
make test

# 4. 本地运行
go run main.go
```

### 运行测试

```bash
# 运行所有测试
make test

# 运行特定包的测试
go test ./controllers/...

# 生成覆盖率报告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 发布流程

项目维护者负责发布新版本：

1. 更新 CHANGELOG.md
2. 创建版本标签
3. 构建和推送 Docker 镜像
4. 发布 GitHub Release

## 获取帮助

如果您有任何问题，可以：

- 查看 [文档](docs/)
- 搜索或创建 [Issue](https://github.com/yourusername/wildcard-higress/issues)
- 参与 [Discussions](https://github.com/yourusername/wildcard-higress/discussions)

## 许可证

通过向本项目提交代码，您同意您的贡献将在 Apache License 2.0 下授权。

