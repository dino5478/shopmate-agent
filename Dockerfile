# 生产镜像：用 uv 安装依赖后跑 uvicorn
FROM python:3.12-slim

WORKDIR /app

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    UV_LINK_MODE=copy

# 用 pip 装 uv（固定版本，保证可复现；避免依赖 ghcr 镜像源）
RUN pip install --no-cache-dir uv==0.12.19

# 先只拷依赖清单，利用 Docker 层缓存
COPY pyproject.toml uv.lock ./
RUN uv sync --frozen --no-dev

# 再拷源码
COPY . .

EXPOSE 8000

CMD ["uv", "run", "uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
