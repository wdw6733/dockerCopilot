package svc

import (
	"os"
	"testing"

	"github.com/onlyLTY/dockerCopilot/internal/config"
)

func TestChangeSecretAndHosts(t *testing.T) {
	dir := t.TempDir()
	os.Setenv("DATA_DIR", dir)
	defer os.Unsetenv("DATA_DIR")
	var c config.Config
	c.Auth.AccessSecret = "initial-key-1"
	ctx := &ServiceContext{Config: c}
	if !ctx.CheckSecret("initial-key-1") {
		t.Fatal("env secret should work before change")
	}
	if err := ctx.ChangeSecret("wrong", "new-key-123"); err == nil {
		t.Fatal("wrong old key must fail")
	}
	if err := ctx.ChangeSecret("initial-key-1", "123456789"); err == nil {
		t.Fatal("pure digits must fail")
	}
	if err := ctx.ChangeSecret("initial-key-1", "new-key-123"); err != nil {
		t.Fatal(err)
	}
	// 模拟重启：新 context，env 仍是旧值，持久化优先
	ctx2 := &ServiceContext{Config: c}
	if ctx2.CheckSecret("initial-key-1") || !ctx2.CheckSecret("new-key-123") {
		t.Fatal("persisted secret must win over env after restart")
	}
	if err := ctx.AddHost(RemoteHost{Name: "oracle", Host: "tcp://10.99.29.134:2375"}); err != nil {
		t.Fatal(err)
	}
	if len(ctx.ListHosts()) != 1 {
		t.Fatal("host not persisted")
	}
	if err := ctx.RemoveHost("oracle"); err != nil || len(ctx.ListHosts()) != 0 {
		t.Fatal("host remove failed")
	}
}
