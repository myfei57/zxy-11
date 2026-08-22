# ObjectStore

ObjectStore 是多租户对象存储平台：租户配额、存储桶、对象版本、分片上传、
生命周期归档、跨桶复制与操作审计，全部操作留审计。

## 功能

- 租户注册与容量配额
- 存储桶创建、删除、重建代际
- 对象版本链与删除标记
- 分片上传、封存、合并与完整性校验
- 生命周期归档与过期清理
- 跨桶复制
- 控制台页面与 HTTP API

## 运行

```bash
go build -mod=vendor -o objectstore ./cmd/server
./objectstore -addr :8080 -data ./data
```

打开 http://localhost:8080/ 查看总览，/console/buckets、/console/uploads、
/console/lifecycle、/console/audit 分别查看桶、上传、生命周期与审计页面。

## 测试

```bash
go test -mod=vendor ./...
```
