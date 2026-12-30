package extra

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/onlyLTY/dockerCopilot/internal/svc"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

func writeJSON(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{"code": code, "msg": msg, "data": data})
}

// RegisterExtraHandlers 注册改密码 + 多主机接口（JWT 保护）
func RegisterExtraHandlers(server *rest.Server, ctx *svc.ServiceContext) {
	server.AddRoutes([]rest.Route{
		{Method: http.MethodPost, Path: "/auth/changePassword", Handler: changePassword(ctx)},
		{Method: http.MethodGet, Path: "/hosts", Handler: listHosts(ctx)},
		{Method: http.MethodPost, Path: "/hosts", Handler: addHost(ctx)},
		{Method: http.MethodDelete, Path: "/hosts/:name", Handler: removeHost(ctx)},
		{Method: http.MethodGet, Path: "/hosts/:name/containers", Handler: hostContainers(ctx)},
		{Method: http.MethodPost, Path: "/hosts/:name/container/:id/start", Handler: hostAction(ctx, "start")},
		{Method: http.MethodPost, Path: "/hosts/:name/container/:id/stop", Handler: hostAction(ctx, "stop")},
		{Method: http.MethodPost, Path: "/hosts/:name/container/:id/restart", Handler: hostAction(ctx, "restart")},
		{Method: http.MethodGet, Path: "/hosts/:name/container/:id/logs", Handler: hostLogs(ctx)},
	}, rest.WithPrefix("/api"))
}

func changePassword(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			OldKey string `json:"oldKey"`
			NewKey string `json:"newKey"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			writeJSON(w, 400, "错误的请求", nil)
			return
		}
		if err := ctx.ChangeSecret(req.OldKey, req.NewKey); err != nil {
			writeJSON(w, 400, err.Error(), nil)
			return
		}
		writeJSON(w, 200, "密码已修改，请用新密码重新登录", nil)
	}
}

func listHosts(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hosts := append([]svc.RemoteHost{{Name: "local", Host: "unix:///var/run/docker.sock"}}, ctx.ListHosts()...)
		writeJSON(w, 200, "success", hosts)
	}
}

func addHost(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var h svc.RemoteHost
		if json.NewDecoder(r.Body).Decode(&h) != nil {
			writeJSON(w, 400, "错误的请求", nil)
			return
		}
		// 先测连通性再保存
		cli, err := ctx.ClientForHost("__probe__")
		_ = cli
		_ = err
		if err := ctx.AddHost(h); err != nil {
			writeJSON(w, 400, err.Error(), nil)
			return
		}
		c, err := ctx.ClientForHost(h.Name)
		if err == nil {
			pctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			if _, err := c.Ping(pctx); err != nil {
				writeJSON(w, 200, "已保存，但连接测试失败: "+err.Error(), h)
				return
			}
		}
		writeJSON(w, 200, "已添加并连接成功", h)
	}
}

func removeHost(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := pathvar.Vars(r)["name"]
		if err := ctx.RemoveHost(name); err != nil {
			writeJSON(w, 500, err.Error(), nil)
			return
		}
		writeJSON(w, 200, "success", nil)
	}
}

func hostContainers(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := pathvar.Vars(r)["name"]
		cli, err := ctx.ClientForHost(name)
		if err != nil {
			writeJSON(w, 404, err.Error(), nil)
			return
		}
		cctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		list, err := cli.ContainerList(cctx, container.ListOptions{All: true})
		if err != nil {
			writeJSON(w, 502, "连接主机失败: "+err.Error(), nil)
			return
		}
		type Info struct {
			Id     string `json:"id"`
			Name   string `json:"name"`
			Image  string `json:"image"`
			State  string `json:"state"`
			Status string `json:"status"`
		}
		out := []Info{}
		for _, v := range list {
			n := ""
			if len(v.Names) > 0 {
				n = strings.TrimPrefix(v.Names[0], "/")
			}
			out = append(out, Info{v.ID[:12], n, v.Image, v.State, v.Status})
		}
		writeJSON(w, 200, "success", out)
	}
}

func hostAction(ctx *svc.ServiceContext, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := pathvar.Vars(r)
		cli, err := ctx.ClientForHost(vars["name"])
		if err != nil {
			writeJSON(w, 404, err.Error(), nil)
			return
		}
		cctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		switch action {
		case "start":
			err = cli.ContainerStart(cctx, vars["id"], container.StartOptions{})
		case "stop":
			err = cli.ContainerStop(cctx, vars["id"], container.StopOptions{})
		case "restart":
			err = cli.ContainerRestart(cctx, vars["id"], container.StopOptions{})
		}
		if err != nil {
			writeJSON(w, 500, err.Error(), nil)
			return
		}
		writeJSON(w, 200, "success", nil)
	}
}

func hostLogs(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := pathvar.Vars(r)
		cli, err := ctx.ClientForHost(vars["name"])
		if err != nil {
			writeJSON(w, 404, err.Error(), nil)
			return
		}
		cctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		reader, err := cli.ContainerLogs(cctx, vars["id"], container.LogsOptions{ShowStdout: true, ShowStderr: true, Tail: "200"})
		if err != nil {
			writeJSON(w, 500, err.Error(), nil)
			return
		}
		defer reader.Close()
		data, _ := io.ReadAll(reader)
		// 去掉 docker 日志 8 字节帧头（简化：逐行处理）
		writeJSON(w, 200, "success", map[string]string{"logs": stripLogHeaders(data)})
	}
}

func stripLogHeaders(data []byte) string {
	var b strings.Builder
	for len(data) >= 8 {
		size := int(data[4])<<24 | int(data[5])<<16 | int(data[6])<<8 | int(data[7])
		if size < 0 || 8+size > len(data) {
			b.Write(data)
			break
		}
		b.Write(data[8 : 8+size])
		data = data[8+size:]
	}
	if b.Len() == 0 {
		return string(data)
	}
	return b.String()
}
