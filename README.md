# Wildcard Higress Controller

Kubernetes Controller 用于管理 Higress 泛域名路由。

## 功能特性

- 监听 Kubernetes Service 的所有生命周期事件
- 通过 `higress/type: instance` annotation 识别 Higress 实例 Service
- 自动打印 Service 信息和关联 Pod 信息

## 快速开始

### 1. 构建 Docker 镜像

```bash
docker build -t wildcard-higress:latest .
```

### 2. 使用 Helm 部署

```bash
# 创建 namespace
kubectl create namespace higress-manager

# 安装 chart
helm install wildcard-higress ./charts/wildcard-higress \
  --namespace higress-manager \
  --set image.repository=wildcard-higress \
  --set image.tag=latest
```

### 3. 使用 Kustomize 部署

```bash
# 应用配置
kubectl apply -k config/
```

### 4. 卸载

```bash
# Helm 卸载
helm uninstall wildcard-higress -n higress-manager

# Kustomize 卸载
kubectl delete -k config/
```

## 使用示例

创建带有正确 annotation 的 Service：

```yaml
apiVersion: v1
kind: Service
metadata:
  name: my-higress-instance
  annotations:
    higress/type: instance
spec:
  type: ClusterIP
  selector:
    app: my-app
  ports:
    - port: 80
      targetPort: 8080
```

Controller 会自动检测并打印该 Service 及其 Pod 的信息。

## 命令行参数

| 参数 | 默认值 | 描述 |
|------|--------|------|
| `--metrics-addr` | `:8080` | 指标端点地址 |
| `--health-probe-bind-address` | `:8081` | 健康检查端点地址 |
| `--leader-elect` | `false` | 是否启用 Leader 选举 |
| `--leader-election-id` | `wildcard-higress-controller-lock` | Leader 选举 ID |
| `--higress-manager-namespace` | `higress-manager` | Manager 命名空间 |

## 使用 Makefile

项目提供了 Makefile 支持常用操作：

```bash
# 显示帮助信息
make help

# 本地构建
make build

# 运行单元测试
make test

# 构建 Docker 镜像
make docker-build IMG=wildcard-higress:latest

# 推送 Docker 镜像
make docker-push IMG=wildcard-higress:latest

# Helm 安装
make helm-install

# Helm 卸载
make helm-uninstall

# Helm 模板渲染
make helm-template

# Helm lint 检查
make helm-lint

# Kustomize 部署
make deploy IMG=wildcard-higress:latest

# Kustomize 卸载
make undeploy

# 清理构建产物
make clean
```

## 开发

### 本地构建

```bash
go build -o manager main.go
```

### 运行测试

```bash
go test ./...
```

## 目录结构

```
wildcard-higress/
├── Makefile                # Makefile 构建脚本
├── Dockerfile              # Docker 构建文件
├── README.md               # 本文档
├── main.go                 # 程序入口
├── controllers/            # Kubernetes controllers
│   └── higressinstance_controller.go
├── charts/                 # Helm charts
│   └── wildcard-higress/
├── config/                 # Kustomize 配置
│   ├── manager/
│   │   └── manager.yaml
│   └── rbac/
│       └── role.yaml
└── docs/                   # 文档
    └── PRD.md
```
