package svc

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/docker/docker/client"
)

// 多主机：远程主机通过 Docker API 连接（tcp://IP:2375，建议只绑私网如 NetBird，
// 或 tcp+TLS 2376）。主机列表持久化 /data/config/hosts.json。
type RemoteHost struct {
	Name string `json:"name"`
	Host string `json:"host"` // tcp://10.99.29.134:2375
}

func hostsFile() string {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "/data"
	}
	return filepath.Join(dir, "config", "hosts.json")
}

func (ctx *ServiceContext) ListHosts() []RemoteHost {
	data, err := os.ReadFile(hostsFile())
	if err != nil {
		return []RemoteHost{}
	}
	var hosts []RemoteHost
	if json.Unmarshal(data, &hosts) != nil {
		return []RemoteHost{}
	}
	return hosts
}

func (ctx *ServiceContext) saveHosts(hosts []RemoteHost) error {
	if err := os.MkdirAll(filepath.Dir(hostsFile()), 0755); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(hosts, "", "  ")
	tmp := hostsFile() + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, hostsFile())
}

func (ctx *ServiceContext) AddHost(h RemoteHost) error {
	if h.Name == "" || h.Host == "" || h.Name == "local" {
		return errors.New("name/host 不能为空，name 不能为 local")
	}
	hosts := ctx.ListHosts()
	for i, v := range hosts {
		if v.Name == h.Name {
			hosts[i] = h
			return ctx.saveHosts(hosts)
		}
	}
	return ctx.saveHosts(append(hosts, h))
}

func (ctx *ServiceContext) RemoveHost(name string) error {
	hosts := ctx.ListHosts()
	out := hosts[:0]
	for _, v := range hosts {
		if v.Name != name {
			out = append(out, v)
		}
	}
	return ctx.saveHosts(out)
}

// ClientForHost 返回指定主机的 docker client；local 为本机
func (ctx *ServiceContext) ClientForHost(name string) (*client.Client, error) {
	if name == "" || name == "local" {
		return ctx.DockerClient, nil
	}
	for _, h := range ctx.ListHosts() {
		if h.Name == name {
			return client.NewClientWithOpts(client.WithHost(h.Host), client.WithAPIVersionNegotiation())
		}
	}
	return nil, errors.New("主机不存在: " + name)
}
