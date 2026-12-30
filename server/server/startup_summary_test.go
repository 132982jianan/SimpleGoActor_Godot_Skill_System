package main

import (
	"strings"
	"testing"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
)

/*
功能: TestFormatStartupInfo 验证同构 MMO 节点启动摘要看板输出格式
*/
func TestFormatStartupInfo(t *testing.T) {
	appConfig := config.DefaultConfig()
	appConfig.Node.Kind = string(etcd.NodeKindGame)
	appConfig.Node.ID = 2
	appConfig.Node.ServerMode = "cross"
	appConfig.Node.PortOffset = 10000

	output := formatStartupInfo(StartupSummaryInput{
		AppConfig: appConfig,
		NodeKind:  etcd.NodeKindGame,
		ProcessID: 12345,
		ContainerStats: di.ContainerSummary{
			Beans:         10,
			Services:      3,
			ActorHandlers: 4,
			GRPCServices:  1,
		},
		DiscoveredNodes: map[etcd.NodeKind][]etcd.NodeInfo{},
		StartupCostMs:   42,
	})
	if !strings.Contains(output, "cross2") || !strings.Contains(output, "cluster.game") {
		t.Fatalf("unexpected startup summary output:\n%s", output)
	}
}
