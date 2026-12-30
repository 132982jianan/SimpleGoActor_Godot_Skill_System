package main

import (
	"testing"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/etcd"
)

/*
功能: TestAllNodeKindsDIWiring 强制验收全部 4 类同构 MMO 节点（portal/game-normal/game-cross/center/insight）的 DI 装配与全量奇数 MsgId 绑定
*/
func TestAllNodeKindsDIWiring(t *testing.T) {
	cases := []struct {
		name   string
		kind   etcd.NodeKind
		nodeID int32
		mode   string
	}{
		{name: "portal", kind: etcd.NodeKindPortal, nodeID: 1, mode: "normal"},
		{name: "game1-normal", kind: etcd.NodeKindGame, nodeID: 1, mode: "normal"},
		{name: "game2-cross", kind: etcd.NodeKindGame, nodeID: 2, mode: "cross"},
		{name: "center", kind: etcd.NodeKindCenter, nodeID: 1, mode: "normal"},
		{name: "insight", kind: etcd.NodeKindInsight, nodeID: 1, mode: "normal"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			appConfig := config.DefaultConfig()
			appConfig.Node.Kind = string(tc.kind)
			appConfig.Node.ID = tc.nodeID
			appConfig.Node.ServerMode = tc.mode

			container, resolvedKind, err := buildNodeContainer(appConfig)
			if err != nil {
				t.Fatalf("buildNodeContainer(%s) failed: %v", tc.name, err)
			}
			if resolvedKind != tc.kind {
				t.Fatalf("unexpected node kind: want %s, got %s", tc.kind, resolvedKind)
			}
			if err := container.ValidateWiring(); err != nil {
				t.Fatalf("DI wiring validation failed for %s: %v", tc.name, err)
			}
		})
	}
}
