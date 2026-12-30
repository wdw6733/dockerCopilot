# 改密码 + 多主机（fork 新增）

## 功能
- 改密码：打开面板 `/extra` 页，登录后填旧/新密码。持久化到 `/data/config/secret.json`（只存 sha256 哈希，0600）。
  优先级：持久化文件 > 环境变量 `secretKey`。改完旧 token 立即失效，须重新登录。
  忘记新密码：删掉 `/data/config/secret.json` 重启，即恢复环境变量密钥。
- 多主机：`/extra` 页添加远程主机（名称 + `tcp://IP:2375`），下拉切换查看容器列表/状态，启停/重启/日志。
  主机列表持久化 `/data/config/hosts.json`。远程容器「一键更新」未做（更新逻辑与本机镜像检查耦合），启停/日志已覆盖日常。
- 说明：前端源码不在本仓库（front/ 被 gitignore，官方单独仓库），故新增功能做成后端内嵌的 `/extra` 独立页，
  不动原前端。后续若拿到前端源码，可把表单迁进设置页，API 不变：
  `POST /api/auth/changePassword {oldKey,newKey}`、`GET/POST/DELETE /api/hosts`、
  `GET /api/hosts/:name/containers`、`POST /api/hosts/:name/container/:id/start|stop|restart`、
  `GET /api/hosts/:name/container/:id/logs`（均需 JWT）。

## 远程主机侧配置（Oracle，只绑 NetBird 私网，勿绑公网）
Docker 默认只听 unix socket，需让 dockerd 额外监听 NetBird 地址：
```bash
sudo mkdir -p /etc/systemd/system/docker.service.d
cat <<'EOF' | sudo tee /etc/systemd/system/docker.service.d/tcp.conf
[Service]
ExecStart=
ExecStart=/usr/bin/dockerd -H fd:// -H unix:///var/run/docker.sock -H tcp://10.99.29.134:2375
EOF
sudo systemctl daemon-reload && sudo systemctl restart docker
curl http://10.99.29.134:2375/version   # 验证
```
⚠️ 2375 无鉴权，谁能连到谁就能控制全部容器。只绑 NetBird 私网地址、不要绑 0.0.0.0，
OCI 安全列表不要放行 2375。更稳妥可上 TLS 2376（需给 dockerd 配证书，面板侧暂未支持客户端证书）。

## 面板侧部署（NAS）
compose 不变（host 网络 + docker.sock + /data 卷 + secretKey 环境变量作初始密码）。
构建：仓库无 front/，需先放官方前端构建产物到 front/ 再 `go build`，或用现有 CI。
Dockerfile 在 docker/ 下，镜像名自定（如 ghcr.io/wdw6733/dockercopilot:latest）。
部署后 Oracle 上原 dockercopilot 容器可删除，只留 NAS 一个面板。
