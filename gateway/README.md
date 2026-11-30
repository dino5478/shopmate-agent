# MewHelp Go Gateway

> 把“服务层”用 Go 接管，AI 能力继续留在 Python。
> 对外只暴露 Go（8000），Python 退到内网（8001）。

## 路由归属

| 路由 | 由谁处理 |
|------|----------|
| `GET /health` | Go |
| `POST /users/register`、`POST /users/login` | Go |
| `GET /users/me` | Go（需登录） |
| `GET /orders`、`GET /orders/:id` | Go（需登录 + 归属校验） |
| `POST /feedback` | Go（需登录；点踩写问题池） |
| `GET /trace/recent`、`GET /trace/:id` | Go（读 audit_logs） |
| `GET /static/*`、`GET /` | Go（托管前端） |
| `/chat/*`、`/rag/*`、`/ops/*`、`/docs` | 反向代理给 Python |

## 认证透传

1. Go 校验 `Authorization: Bearer <JWT>`；
2. 校验通过后，转发时加上 `X-User-Id: <id>`；
3. Python 在 `TRUST_USER_ID_HEADER=true` 时直接信任这个头。

> Python 必须只监听内网/127.0.0.1，不能把 8001 暴露到公网，否则任何人都能伪造 `X-User-Id`。

## 启动

### 一键启动（Docker Compose）

```powershell
# 在仓库根目录
docker compose up -d --build
```

镜像包含：Go 网关（8000）、Python（内网 8001）、MySQL、Redis、Milvus。

首次还需要初始化数据：

```powershell
docker compose exec app uv run alembic upgrade head
docker compose exec app uv run python scripts/seed_data.py
docker compose exec app uv run python scripts/build_index.py
```

### 本地开发

```powershell
# 0) 起基础设施
cd D:\实习\mewhelp-agent
docker compose up -d mysql redis etcd seaweedfs milvus

# 1) 启动 Python（8001，信任网关头）
$env:TRUST_USER_ID_HEADER = "true"
python -m uv run uvicorn app.main:app --host 127.0.0.1 --port 8001

# 2) 另开一个终端，启动 Go 网关（8000）
cd D:\实习\mewhelp-agent\gateway
go build -o gateway.exe ./cmd/server
.\gateway.exe
```

打开 http://127.0.0.1:8000/ 即可。

## 快速验证（PowerShell）

```powershell
# 健康
curl.exe -s http://127.0.0.1:8000/health

# 登录（表单，和前端一致）
$login = Invoke-RestMethod -Method POST -Uri "http://127.0.0.1:8000/users/login" `
  -Body @{ username = "alice"; password = "alice123" }
$t = $login.access_token

# 本人订单
curl.exe -s -H "Authorization: Bearer $t" http://127.0.0.1:8000/orders/1

# Python 信任 X-User-Id（直连 8001、不带 Authorization）
curl.exe -s -H "X-User-Id: 1" http://127.0.0.1:8001/users/me

# SSE 经网关（应逐字输出）
curl.exe -N -s -X POST "http://127.0.0.1:8000/chat/stream" `
  -H "Content-Type: application/json" -H "Authorization: Bearer $t" `
  -d "{\"message\":\"运费是多少\"}"
```

## 实测结果

- 网关本地：health、表单登录、`/users/me`、订单 200 / 越权 403、`/feedback`、`/trace/*`
- 代理：`/docs`、`/ops/questions` 均 200
- SSE：经网关仍逐字输出
- Python：接 `X-User-Id` 直连 200

## 注意

- `/docs` 仍然是 Python 的 Swagger，不包含 Go 的 `/users`、`/orders`。
- 回滚：停掉 Go，直接用 Python 跑 8000 即可（前端不用改）。
- 表结构仍由 Python 的 Alembic 管理；Go 只读写它负责的表。
