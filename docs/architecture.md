# 架构设计文档

## 概述

Wildcard Higress Controller 是一个 Kubernetes Operator，用于自动化管理 Higress 泛域名路由和实例配置。

## 架构图

```mermaid
graph TB
    subgraph "Kubernetes Cluster"
        subgraph "Wildcard Higress Controller"
            Main[Main Process]
            SC[Service Controller]
            CC[ConfigMap Controller]
            Main --> SC
            Main --> CC
        end
        
        subgraph "Watched Resources"
            Service[Service<br/>higress/type: instance]
            ConfigMap[ConfigMap<br/>higress.io/config-map-type: domain]
        end
        
        subgraph "Created Resources"
            Ingress[Ingress<br/>higress-manager namespace]
        end
        
        SC -.监听.-> Service
        CC -.监听.-> ConfigMap
        CC -.创建/删除.-> Ingress
        Ingress -.引用.-> Service
    end
```

## 组件说明

### 1. Main Process

主进程负责：
- 初始化 Kubernetes 客户端
- 注册 API Scheme
- 启动 Manager
- 配置健康检查和指标端点
- 启动 Controllers

### 2. Service Controller

监听带有 `higress/type: instance` annotation 的 Service 资源。

**功能**:
- 监听 Service 的创建、更新、删除事件
- 打印 Service 和关联 Pod 的信息
- 为后续功能提供实例发现能力

**工作流程**:
```mermaid
sequenceDiagram
    participant K8s as Kubernetes API
    participant SC as Service Controller
    participant Log as Logger
    
    K8s->>SC: Service Event
    SC->>SC: Check annotation<br/>higress/type: instance
    alt Has annotation
        SC->>K8s: List Pods
        K8s->>SC: Pod List
        SC->>Log: Print Service & Pod Info
    else No annotation
        SC->>Log: Skip
    end
```

### 3. ConfigMap Controller

监听带有 `higress.io/config-map-type: domain` 标签的 ConfigMap 资源。

**功能**:
- 监听 ConfigMap 的创建、更新、删除事件
- 自动创建对应的 Ingress 资源
- 自动发现并绑定 instance Service
- 使用 Finalizer 确保资源正确清理

**工作流程**:
```mermaid
sequenceDiagram
    participant K8s as Kubernetes API
    participant CC as ConfigMap Controller
    participant NS as Namespace
    
    K8s->>CC: ConfigMap Created
    CC->>CC: Check label<br/>higress.io/config-map-type: domain
    CC->>CC: Add Finalizer
    CC->>NS: Find Service with<br/>higress/type: instance
    NS->>CC: Service Info
    CC->>K8s: Check Ingress exists
    alt Ingress not exists
        CC->>K8s: Create Ingress
    end
    
    Note over K8s,CC: ConfigMap Deletion
    K8s->>CC: ConfigMap Deleted
    CC->>K8s: Delete Ingress
    CC->>K8s: Remove Finalizer
```

## 数据流

### Ingress 创建流程

1. 用户创建带有特定标签的 ConfigMap
2. ConfigMap Controller 检测到事件
3. Controller 在 ConfigMap 的 namespace 查找 instance Service
4. Controller 在 higress-manager namespace 检查是否已存在 Ingress
5. 如果不存在，创建新的 Ingress 资源

### Ingress 删除流程

1. 用户删除 ConfigMap
2. Finalizer 阻止立即删除
3. Controller 查找并删除对应的 Ingress
4. Controller 移除 Finalizer
5. ConfigMap 被删除

## 资源关系

```mermaid
erDiagram
    ConfigMap ||--o{ Ingress : creates
    Service ||--o{ Ingress : referenced-by
    ConfigMap {
        string namespace
        string domain
        label config-map-type
    }
    Service {
        string namespace
        string name
        annotation higress-type
    }
    Ingress {
        string namespace "higress-manager"
        annotation instance-ns
        annotation exact-match-header-Host
        annotation destination
    }
```

## RBAC 权限

### Service Controller

- Services: get, list, watch
- Pods: get, list, watch

### ConfigMap Controller

- ConfigMaps: get, list, watch, update, patch
- Services: get, list, watch
- Ingresses: get, list, watch, create, update, patch, delete

## 配置项

| 配置项 | 环境变量 | 默认值 | 说明 |
|--------|----------|--------|------|
| Metrics Address | - | :8080 | Prometheus 指标端点 |
| Health Probe Address | - | :8081 | 健康检查端点 |
| Leader Election | - | false | 是否启用 Leader 选举 |
| Higress Manager Namespace | HIGRESS_MANAGER_NAMESPACE | higress-manager | Ingress 创建的目标 namespace |

## 扩展性

### 水平扩展

- 支持多副本部署
- 使用 Leader Election 确保只有一个实例处理事件
- 无状态设计，易于扩展

### 垂直扩展

- 资源限制可配置
- 支持调整 CPU 和内存限制

## 监控和可观测性

### 指标

- Controller 运行时指标
- 资源处理延迟
- 错误率统计

### 日志

- 结构化日志输出
- 可配置日志级别
- 包含关键事件追踪

### 健康检查

- Liveness Probe: /healthz
- Readiness Probe: /readyz

## 安全性

### RBAC

- 最小权限原则
- 细粒度的资源访问控制

### Finalizer

- 防止资源泄漏
- 确保级联删除

## 未来规划

1. **多集群支持**: 支持跨集群的 Ingress 管理
2. **Webhook 验证**: 添加 ValidatingWebhook 进行资源验证
3. **自定义 CRD**: 定义专用的 CRD 替代 ConfigMap
4. **高级路由**: 支持更复杂的路由规则
5. **自动扩缩容**: 根据流量自动调整实例数量

