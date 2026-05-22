# young-book — 达人接单发笔记平台

> 商家发布商单 · 博主认证接单 · 管理后台审核

## 项目结构

```
young-book/
├── service/      # 后端 HTTP 接口（Go + Kratos）
├── admin/        # 管理后台（Vue3 + Element Plus）
├── miniapp/      # 小程序（uni-app + Vue3）
└── docs/         # 产品需求文档
```

## 快速启动

### service — 后端接口

```bash
cd service
go run ./cmd/young-book      # 启动于 :8000
```

### admin — 管理后台

```bash
cd admin
npm install
npm run dev                  # 启动于 :3000（代理 /api → :8000）
```

### miniapp — 小程序

```bash
cd miniapp
npm install
npm run dev:h5               # H5 预览于 :5173
npm run dev:mp-weixin        # 微信开发者工具（dist/dev/mp-weixin）
```

## 依赖服务

- MySQL：`127.0.0.1:13306`，数据库 `young_book`
- Redis：`127.0.0.1:6379`

配置文件：`service/configs/config.yaml`
