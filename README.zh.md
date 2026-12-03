<div align="center">
  <img src="assets/logo.svg" width="64" height="64" alt="Coterie logo" />
  <h1>Coterie</h1>
  <p><strong>开源的数字服务共享平台。</strong></p>
</div>

<p align="center"><a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache--2.0-blue"></a> <a href="https://github.com/cuihairu/coterie/releases"><img alt="Status" src="https://img.shields.io/badge/status-early%20development-orange"></a> <a href="https://github.com/cuihairu/coterie/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/cuihairu/coterie/actions/workflows/ci.yml/badge.svg"></a> <a href="https://cuihairu.github.io/coterie/zh/"><img alt="Docs" src="https://img.shields.io/badge/%E6%96%87%E6%A1%A3-blue"></a> <img alt="Go" src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white"> <img alt="Docker" src="https://img.shields.io/badge/docker-compose%20ready-2496ED?logo=docker&logoColor=white"></p>

> [English](README.md) | **中文**

文档站：https://cuihairu.github.io/coterie/zh/

---

**把订阅、席位、成员和共享开销集中在一处管理。**

Coterie 面向可在多人之间合法共享的数字服务，例如流媒体、音乐、软件、AI 与云服务。

> **状态：Phase 4 后端已完成。**provider 插件接口(含
> policy/admission/usage 钩子)与通过 `PROVIDER_PLUGINS` 注册的真实
> `claude` 插件示例、经配置注册的沙箱支付渠道、自动出账滚动调度器
> (支持 monthly / yearly / 自定义天数周期)、按天折算(prorated)的分摊、
> 带有所有者裁决的出资争议、结算声誉(独立端点 + 市场目录中的
> Owner 信誉徽标)、只追加的审计日志、公开认证端点限速、
> 共享策略驱动的用量上限（每成员与全订阅口径）、计费用席位配额强制、Web Push 通知、
> 资源池共享、Stripe 支付渠道(异步适配器 + 签名公开 Webhook)、
> 市场支付闸门(入圈先付费)与防滥用收口(平台管理员角色、圈级拉黑、
> 管理员举报收件箱)。其下是 Phase 2 的用量跟踪、配额、市场、
> provider 目录、支付适配器与邮件/网页通知渠道之上。
> 距离真实收款只差可用的 Stripe 生产凭据。
> 完整的 REST API 已端到端可用:auth → catalog → subscription → coterie → seats →
> invitations → billing → payments → notifications → usage records →
> marketplace。React + TypeScript Web 客户端覆盖日常旅程:登录注册、
> 建圈向导、席位、账期与结算、含支付闸门的加入申请收件箱、带每账期
> 上限的用量记账、争议、市场与通知——与 API 打进同一二进制
> (服务器在同一端口提供 SPA 回退)
> ([设计文档 §9](docs/zh/design.md#9-api-设计))。

## 快速开始

需要 Go 1.26+ 与一个 PostgreSQL 15+ 实例(迁移会在启动时
自动执行)。

```bash
# 1. 配置(全部变量见 .env.example)
export DATABASE_URL=postgres://coterie:coterie@localhost:5432/coterie?sslmode=disable
export PORT=8080

# 2. 运行
go run ./apps/server
```

或者用 Docker Compose 跑整套环境(构建镜像,连同 PostgreSQL 一起启动):

```bash
docker compose -f deployments/docker-compose.yml up -d --build
```

服务器在同一端口同时提供 Web 客户端与 API——浏览器打开
`http://localhost:8080` 即进入界面,端点走 `/api/v1/...`。

部署细节(配置项、平台管理员、升级)见[文档站](https://cuihairu.github.io/coterie/zh/deployment)。

除 `GET /healthz`、`POST /api/v1/auth/register`、
`POST /api/v1/auth/login`、两个支付渠道 webhook
(`POST /api/v1/payments/webhooks/{method}` 与
`POST /api/v1/marketplace/webhooks/{method}` — 渠道签名即唯一
鉴权,不挂会话)以及目录类的公开读接口(`GET /api/v1/providers`、
`GET /api/v1/products`、`GET /api/v1/marketplace/coteries`)外,所有路由都需要
`Authorization: Bearer *** (token 在注册/登录时签发,
有效期为 30 天)。目录写接口另需平台管理员角色:provider/product
注册表由平台维护,注册用户无权增改删。

针对运行中的服务器,对 MVP 全流程(注册 → provider → 产品 →
订阅 → coterie → 席位 → 邀请 → 加入 → 出账 → 结算 →
通知)做一次完整的冒烟测试:

```bash
scripts/smoke.sh http://localhost:8080
```

`SMOKE_ADMIN_EMAIL` 与 `SMOKE_ADMIN_PASSWORD` 可把走查扩展到平台管理员
面(举报收件箱、举报裁决、审计台账);该账号必须是服务端经
`ADMIN_EMAILS` 提升过的用户。连续运行可能在第三次注册时触发鉴权
限速——两次运行之间等待一分钟。

## 下载

滚动 nightly 构建发布在[releases 页面](https://github.com/cuihairu/coterie/releases/tag/nightly);
`SHA256SUMS` 覆盖全部资产。nightly 是预发布——不要用于生产。

- **Linux tar.gz**:`tar -xzf coterie-nightly-linux-amd64.tar.gz &&
  ./coterie-linux-amd64`——需要一个 `DATABASE_URL` 可达的 PostgreSQL 15+ 实例,
  并把仓库的 `migrations/` 目录放到二进制旁(或用 `MIGRATIONS_DIR` 指过去);
  只有 deb/rpm 包自带迁移
- **Linux deb/rpm**:`sudo dpkg -i coterie-nightly-linux-amd64.deb` 或
  `sudo rpm -i coterie-nightly-linux-x86_64.rpm`——安装 `/usr/bin/coterie`、
  SQL 迁移脚本和 `coterie.service` 单元;先在 `/etc/default/coterie` 配置
  `DATABASE_URL`,再 `systemctl enable --now coterie`
- **Windows exe**:解压 `coterie-nightly-windows-x86_64.zip` 后运行
  `coterie.exe`——归档里只有 exe;把仓库的 `migrations/` 目录放到它旁边
  (否则服务器启动即退出)
- **Windows MSI**:运行 `coterie-nightly-windows-x86_64.msi` 把
  coterie.exe 安装到 Program Files——MSI 同样只装 exe;
  把 `MIGRATIONS_DIR` 指到装有仓库 `migrations/` 的目录

## API 概览(v1)

完整端点参考见[文档站](https://cuihairu.github.io/coterie/zh/api)。

| 领域 | 端点 |
|------|-----------|
| Auth | `POST /api/v1/auth/register` · `login` · `logout` · `GET me` |
| Catalog | `/api/v1/providers` · `/api/v1/products`(读接口公开;写接口仅限管理员;种子注册表随 migration 0006 提供) |
| Subscription | `/api/v1/subscriptions`(CRUD)· `/api/v1/subscriptions/{id}/seats` |
| Seats | `/api/v1/seats/{id}` · `assign` · `release` |
| Coterie | `/api/v1/coteries`(创建时指定容量、生命周期、成员、退出) |
| Invitations | `POST /api/v1/coteries/{id}/invitations` · `POST /api/v1/invitations/accept` |
| Billing | `/api/v1/subscriptions/{id}/billing-periods` · `generate`(equal / per_seat / fixed / usage / prorated)· `/api/v1/contributions/{id}` |
| Payments | `POST/GET /api/v1/contributions/{id}/payments`(手动,外加已配置的渠道)· `GET /api/v1/payments/{id}` · `GET /api/v1/payments/methods` · `POST /api/v1/payments/webhooks/{method}`(公开,仅签名鉴权) |
| Disputes | `POST /api/v1/contributions/{id}/disputes` · `POST /api/v1/disputes/{id}/decide`(所有者)· `GET /api/v1/subscriptions/{id}/disputes` |
| Reputation | `GET /api/v1/users/{id}/reputation`(推导的结算统计) |
| Usage | `POST/GET /api/v1/subscriptions/{id}/usage-records` · `GET /api/v1/usage-records/{id}` |
| Marketplace | `GET /api/v1/marketplace/coteries`(公开;条目附派生的 Owner 信誉徽标)· `POST/GET /api/v1/coteries/{id}/join-requests` · `POST /api/v1/join-requests/{id}/accept` · `decline` · `DELETE /api/v1/join-requests/{id}` · `POST /api/v1/join-requests/{id}/payments`(支付闸门)· `POST /api/v1/marketplace/webhooks/{method}`(公开) |
| Notifications | `GET /api/v1/notifications` · `POST /api/v1/notifications/{id}/read` · 推送端点 `POST/GET /api/v1/push/subscriptions` · `DELETE /api/v1/push/subscriptions/{id}` · `GET /api/v1/push/vapid-public-key`(订阅用公钥) |
| Audit | `GET /api/v1/subscriptions/{id}/audit-logs` · `GET /api/v1/coteries/{id}/audit-logs`(Owner 只读)· `GET /api/v1/admin/audit-logs`(管理员,平台全域) |
| Abuse | `POST /api/v1/coteries/{id}/report`(举报已公开列出的圈)· `GET/POST /api/v1/admin/reports`(管理员收件箱)· `PUT/DELETE /api/v1/coteries/{id}/blocks/{userID}`(Owner 拉黑名单) |

错误统一使用 `{"error": {"code", "message", "details?}}` 信封;
列表使用 `{"items": [...], "meta": {total, limit, offset}}`。详见
[设计文档](docs/zh/design.md)。

## 工作原理

```text
Provider
    ↓
Subscription
    ↓
Coterie
    ↓
Members
    ↓
Seats / Quota / Cost
```

- **Provider → Product**:任意服务厂商及其套餐,用普通元数据描述。
  核心代码中没有硬编码的 provider 逻辑。
- **Subscription**:一次真实购买,含价格、账单周期、续订日期、
  共享策略与席位容量,是成本与容量的唯一事实来源。
- **Coterie**:围绕且仅围绕一个订阅组织的共享圈,管成员、角色、邀请与费用分摊。
- **Member / Seat**:成员是平台用户;席位是订阅中可分配的单元,配额共享复用同一概念。
- **Contribution**:每个成员在每个账单周期应付的金额。Phase 1 手动记录与结算,真实支付走适配器,不进核心。

## 设计原则

| | |
|---|---|
| 通用优先 | Netflix 只是一个 provider,永远不是特例 |
| 订阅 ≠ 账号 | 订阅、席位、配额与凭证是彼此独立的概念 |
| Provider 无关 | 核心中没有 `if netflix`,provider 是可选的适配器 |
| 自托管优先 | 单个 Go 二进制 + PostgreSQL,`docker compose up -d` |
| 支付是适配器 | Phase 1 仅提供手动结算 |
| 密钥可选 | 默认不存储任何第三方密码 |

## 文档

| 文档 | 说明 |
|----------|-------------|
| [项目计划](docs/zh/project-plan.md) | 定位、愿景、原则、路线图 |
| [需求](docs/zh/requirements.md) | 功能/非功能需求、MVP 范围与非目标 |
| [设计](docs/zh/design.md) | 领域模型、共享模型、出账、架构、API、部署 |

> 文档为中英双语：仓库根目录为英文页，`docs/zh/` 为中文镜像（文档站发布为 `/coterie/zh/`）。

## 路线图

- **Phase 1(MVP,已完成)**:用户、provider、产品、订阅、coterie、
  成员、席位、出资、邀请、通知(手动结算)
- **Phase 2(已完成)**:市场、provider 目录、支付适配器、邮件、
  webhook、用量跟踪、配额
- **Phase 3(已完成)**:provider/支付/用量插件、自动化(自动出账滚动)、
  高级出账(按天折算分摊)、争议、声誉
- **Phase 4(已完成)**:审计日志、市场 Owner 信誉徽标、限速、自定义计费周期、
  每成员用量上限、资源共享模式、市场支付闸门(D25)、
  防滥用收口(平台管理员、举报与圈级拉黑,D26)
- **剩余**:Stripe 支付渠道(D24)——等外部凭据(Web Push 已完整:
  通道、订阅端点与 VAPID 公钥端点齐备,密钥由 `cmd/vapidkeygen` 生成)
- **Web 客户端(进行中)**:React + TypeScript SPA 嵌入 Go 二进制——
  认证与会话生命周期、建圈向导、席位(分配、释放、改名、停用、
  配额/资源计量)、账期写操作(全部五种拆分模式,D9)、
  含支付闸门的加入申请收件箱、Owner 拉黑名单、用量记账、
  争议、市场目录(含 Owner 的公开开关与申请历史)、邀请历史、
  订阅设置、管理员收件箱与平台审计台账,以及通知页的浏览器推送开关
  与已登记端点管理

## 技术栈

Go(标准库 `net/http`、GORM)· PostgreSQL(手写 SQL 迁移,
启动时由 golang-migrate 执行)· React + TypeScript(Vite、Tailwind
CSS、TanStack Query / Router),详见[设计
文档](docs/zh/design.md)。

## 参与贡献

见 [CONTRIBUTING.md](CONTRIBUTING.md)。也请阅读我们的
[行为准则](CODE_OF_CONDUCT.md)。

## 安全

见 [SECURITY.md](SECURITY.md)。

## 许可证

[Apache License 2.0](LICENSE)
