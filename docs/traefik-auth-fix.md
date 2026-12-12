# Traefik Dashboard 安全加固方案

## 📊 问题说明

**风险等级**: 🔴 高危  
**影响**: 任何人都可以通过 `http://服务器 IP:8080` 访问 Traefik Dashboard，无需任何认证。

**当前配置**:
```bash
--api.insecure=true --api.dashboard=true
```

这导致:
- Dashboard 公开暴露
- 可查看/修改所有路由配置
- 可窃取 SSL 证书
- 可能被攻击者篡改服务路由

---

## ✅ 解决方案

### 方案 A: 启用 Basic Auth (推荐)

#### 步骤 1: 生成密码哈希
```bash
# 安装 Apache 工具包 (如果需要)
yum install -y httpd-tools

# 生成密码哈希
htpasswd -Bbn admin '你的强密码' > /traefik/conf/auth/traefik.auth
```

#### 步骤 2: 创建动态配置文件
```yaml
# /traefik/conf/dynamic.yml
api:
  dashboard: true
  insecure: false
  auth:
    users:
      - admin:$2y$05$...  # htpasswd 生成的哈希
```

#### 步骤 3: 重启 Traefik
```bash
docker stop lemon-traefik
docker rm lemon-traefik
docker run -d \
  --name lemon-traefik \
  --restart always \
  --network lemon-network \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  -v /traefik/conf:/traefik/conf:rw \
  -p 8443:8443 \
  -p 8080:8080 \
  traefik:v3.6.15 \
  --api.insecure=false \
  --api.dashboard=true \
  --log.level=INFO \
  --providers.docker=true \
  --providers.docker.endpoint=unix:///var/run/docker.sock \
  --providers.docker.exposedbydefault=false \
  --providers.docker.network=lemon-network \
  --providers.file.directory=/traefik/conf \
  --providers.file.watch=true \
  --entrypoints.web.address=:8443 \
  --entrypoints.traefik.address=:8080
```

#### 验证
访问 `http://服务器 IP:8080/api/dashboard` 时，浏览器会弹出 Basic Auth 对话框。

---

### 方案 B: 通过 Traefik 中间件实现 (更灵活)

#### 步骤 1: 创建中间件配置
```yaml
# /traefik/conf/middleware.yml
api:
  dashboard: true

middlewares:
  traefik-auth:
    basicAuth:
      users:
        - admin:$2y$05$...  # htpasswd 生成的哈希
```

#### 步骤 2: 更新 Traefik 启动参数
```bash
--providers.file.directory=/traefik/conf \
--providers.file.watch=true
```

#### 步骤 3: 通过 API 或 Docker 标签应用中间件
```yaml
# 在容器的 labels 中添加
labels:
  - "traefik.http.middlewares.traefik-auth.basicauth.users=admin:$2y$05$..."
  - "traefik.http.routers.traefik-dashboard.middlewares=traefik-auth"
```

---

## 🚀 快速修复脚本

```bash
#!/bin/bash
# /root/fix-traefik-auth.sh

set -e

# 1. 停止容器
docker stop lemon-traefik
docker rm lemon-traefik

# 2. 生成密码哈希 (使用你的强密码)
PASSWORD="你的强密码"
HASH=$(htpasswd -Bbn admin "$PASSWORD" | cut -d: -f2)

# 3. 创建动态配置
cat > /traefik/conf/dynamic.yml <<EOF
api:
  dashboard: true
  insecure: false
  auth:
    users:
      - admin:$HASH
EOF

# 4. 重启容器
docker run -d \
  --name lemon-traefik \
  --restart always \
  --network lemon-network \
  -v /var/run/docker.sock:/var/run/docker.sock:ro \
  -v /traefik/conf:/traefik/conf:rw \
  -p 8443:8443 \
  -p 8080:8080 \
  traefik:v3.6.15 \
  --api.insecure=false \
  --api.dashboard=true \
  --log.level=INFO \
  --providers.docker=true \
  --providers.docker.endpoint=unix:///var/run/docker.sock \
  --providers.docker.exposedbydefault=false \
  --providers.docker.network=lemon-network \
  --providers.file.directory=/traefik/conf \
  --providers.file.watch=true \
  --entrypoints.web.address=:8443 \
  --entrypoints.traefik.address=:8080

# 5. 验证
echo "✅ Traefik Dashboard 已启用 Basic Auth"
echo "📝 访问 http://服务器 IP:8080/api/dashboard"
echo "👤 用户名：admin"
echo "🔑 密码：$PASSWORD"
```

---

## 📋 安全最佳实践

1. **使用强密码**: 至少 16 位，包含大小写字母、数字、特殊字符
2. **定期更换密码**: 每 90 天更换一次
3. **限制访问 IP**: 通过 Nginx 反向代理，仅允许特定 IP 访问 Dashboard
4. **启用 HTTPS**: Traefik Dashboard 也应使用 HTTPS 加密
5. **监控日志**: 定期检查 `docker logs lemon-traefik` 查看异常访问

---

## 🔍 验证方法

```bash
# 1. 检查是否启用 Basic Auth
curl -v http://localhost:8080/api/dashboard 2>&1 | grep "WWW-Authenticate"

# 2. 验证带密码访问
curl -u admin:你的密码 http://localhost:8080/api/dashboard

# 3. 查看 Traefik 状态
docker logs lemon-traefik | grep -i "insecure"
```

---

## 🚨 紧急回滚

如果修复后 Dashboard 无法访问:

```bash
# 1. 临时恢复不安全模式
docker run -d \
  --name lemon-traefik \
  --restart always \
  traefik:v3.6.15 \
  --api.insecure=true \
  --api.dashboard=true \
  --log.level=INFO \
  --providers.docker=true \
  --providers.docker.endpoint=unix:///var/run/docker.sock \
  --providers.docker.exposedbydefault=false \
  --providers.docker.network=lemon-network \
  --entrypoints.web.address=:8443 \
  --entrypoints.traefik.address=:8080

# 2. 检查日志
docker logs lemon-traefik
```

---

## 📚 参考资料

- [Traefik Dashboard 文档](https://doc.traefik.io/traefik/https/dashboard/)
- [HTPasswd 工具使用](https://httpd.apache.org/docs/2.4/programs/htpasswd.html)
- [Basic Auth 安全指南](https://developer.mozilla.org/en-US/docs/Web/HTTP/Authentication)
