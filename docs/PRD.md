# PRD：Wildcard Higress 泛域名路由管理

## 需求
实现一个K8S的Controller
- 监听K8S的service所有生命周期，metadata的annotations包含（higress/type: instance），需要打印service信息和service的pod信息

## 要求
- Controller可以使用helm部署

## 参考资料

- [Higress 源码](https://github.com/alibaba/higress)
- [Higress 技术博客](https://higress.cn/zh-cn/blog/)