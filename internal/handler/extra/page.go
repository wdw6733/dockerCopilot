package extra

import (
	_ "embed"
	"net/http"

	"github.com/zeromicro/go-zero/rest"
)

//go:embed extra.html
var extraPage []byte

// RegisterPage 注册独立设置页 /extra（改密码 + 多主机），前端源码不在本仓库时的补充入口
func RegisterPage(server *rest.Server) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/extra", Handler: func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(extraPage)
		}},
	})
}
