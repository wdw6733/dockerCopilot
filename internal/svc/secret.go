package svc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-jwt/jwt"
	"github.com/zeromicro/go-zero/rest"
)

// 密钥优先级：持久化文件 /data/config/secret.json（前端改密码后写入）> 环境变量 secretKey。
// 文件中只存 sha256 哈希，不存明文。JWT 签名密钥 = 当前生效密钥的哈希，
// 改密码后旧 token 立即失效。
func secretFile() string {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "/data"
	}
	return filepath.Join(dir, "config", "secret.json")
}

func hashSecret(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// CurrentSecretHash 返回当前生效密钥的哈希
func (ctx *ServiceContext) CurrentSecretHash() string {
	data, err := os.ReadFile(secretFile())
	if err == nil {
		var v struct {
			Hash string `json:"hash"`
		}
		if json.Unmarshal(data, &v) == nil && v.Hash != "" {
			return v.Hash
		}
	}
	return hashSecret(ctx.Config.Auth.AccessSecret)
}

// CheckSecret 校验明文密钥
func (ctx *ServiceContext) CheckSecret(s string) bool {
	return hashSecret(s) == ctx.CurrentSecretHash()
}

// ChangeSecret 校验旧密钥后持久化新密钥
func (ctx *ServiceContext) ChangeSecret(oldKey, newKey string) error {
	if !ctx.CheckSecret(oldKey) {
		return errors.New("旧密码不正确")
	}
	if len(newKey) <= 8 {
		return errors.New("新密码须大于八位")
	}
	digits := true
	for _, c := range newKey {
		if c < '0' || c > '9' {
			digits = false
		}
	}
	if digits {
		return errors.New("新密码不能为纯数字")
	}
	if err := os.MkdirAll(filepath.Dir(secretFile()), 0755); err != nil {
		return err
	}
	data, _ := json.Marshal(map[string]string{"hash": hashSecret(newKey)})
	tmp := secretFile() + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, secretFile())
}

// JwtMiddleware 动态密钥 JWT 校验（替代 rest.WithJwt 的静态密钥）
func (ctx *ServiceContext) JwtMiddleware() rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 只保护 /api（登录接口除外），前端页面放行
			if !strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api/auth" {
				next(w, r)
				return
			}
			auth := r.Header.Get("Authorization")
			tokenStr := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			if tokenStr == "" {
				tokenStr = r.URL.Query().Get("token")
			}
			token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("bad signing method")
				}
				return []byte(ctx.CurrentSecretHash()), nil
			})
			if err != nil || !token.Valid {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"code":401,"msg":"未授权","data":{}}`))
				return
			}
			next(w, r)
		}
	}
}
