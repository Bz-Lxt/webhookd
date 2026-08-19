# webhookd

回呼投递器：把回调落到本机收件箱，用 SQLite 记录状态并用预写日志保证进程被杀死后仍能恢复。时钟默认北京时间。

## 运行

```bash
docker compose up -d --wait
curl -fsS http://127.0.0.1:18123/health
```

宿主端口写死 `18123`，映射到容器 `:8080`。运维页在 `http://127.0.0.1:18123/`。

## 接口

- `GET  /health` — 健康探针，返回 200。
- `GET  /` — 运维页（embed.FS）。
- `GET  /v1/endpoints` · `POST /v1/endpoints` — 登记端点 `{url, secret}`。
- `POST /v1/emit` — 入队一次投递 `{endpoint, body}`，返回带签名的投递。
- `POST /v1/flush?n=N` — 实际投递至多 N 条到收件箱，校验签名。
- `GET  /v1/inbox` · `POST /v1/inbox/{id}/ack` — 收件箱与确认。
- `GET  /v1/failures` — 列出耗尽重试的投递。
- `GET  /v1/stats` — 计数与状态分布。

## 持久化

数据落在容器 `/data`：`hook.sqlite` 与 `journal.wal`。重新打开同一目录会重放 WAL，使最后一次成功提交的投递重新可见。
