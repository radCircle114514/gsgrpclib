package wecom

import (
	"context"
	"strconv"

	"github.com/iznilul/gsgrpclib/client"
	wecom_rpc "github.com/iznilul/gsgrpclib/proto/wecom"
	"github.com/iznilul/gsgrpclib/utils"
)

// 客户范围解析的命中来源，与 gs-wecom-service
// pkg/service/customer/worktool_scope.go 的常量保持一致。
const (
	ResolvedViaGroupMember = "group_member"
	ResolvedViaRobotFollow = "robot_follow"
)

// WorktoolScope 是一次会话解析出的客户数据范围。
//
// 放在 invoke 层而不是让每个调用方自己 map[string]any 取值：这条范围三元组要
// 同时喂给 business 侧的 9 个 worktool 查询，字段名写错会静默退化成「查不到数据」，
// 编译不过才有机会被发现。
type WorktoolScope struct {
	Bound        bool   `json:"bound"`
	Reason       string `json:"reason"`
	Mode         int    `json:"mode"`
	ChatID       string `json:"chatID"`
	CustomerID   string `json:"customerID"`
	GroupName    string `json:"groupName"`
	CustomerName string `json:"customerName"`
	ResolvedVia  string `json:"resolvedVia"`
}

// InvokeRpcResolveWorktoolCustomerScope 按 (robotKey, groupName, receivedName,
// isGroup) 解析客户范围。
func InvokeRpcResolveWorktoolCustomerScope(robotKey, groupName, receivedName string, isGroup bool, ctx context.Context) (*WorktoolScope, error) {
	anyMap, err := utils.ParseMapToAny(map[string]interface{}{
		"robotKey":     robotKey,
		"groupName":    groupName,
		"receivedName": receivedName,
		"isGroup":      isGroup,
	})
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeWecomRPCMethod(ctx, "ResolveWorktoolCustomerScope", &wecom_rpc.RequestAO{Map: anyMap})
	if err != nil {
		return nil, err
	}
	return parseWorktoolScope(utils.ParseAnyToMap(vo.Map)), nil
}

// parseWorktoolScope 从下游 map 取值。
//
// 数值字段要同时兼容 float64 和 string：ResponseVO.Map 走的是 JSON 往返，
// int32 落到 map 里是 float64，但历史数据/其它入口可能给出字符串。只断言其中
// 一种，另一种就会静默变成 0，而 mode=0 既不是群聊也不是私聊，下游会查空。
func parseWorktoolScope(m map[string]interface{}) *WorktoolScope {
	if m == nil {
		return &WorktoolScope{}
	}
	scope := &WorktoolScope{
		Bound:        toBool(m["bound"]),
		Reason:       toStr(m["reason"]),
		Mode:         toInt(m["mode"]),
		ChatID:       toStr(m["chatID"]),
		CustomerID:   toStr(m["customerID"]),
		GroupName:    toStr(m["groupName"]),
		CustomerName: toStr(m["customerName"]),
		ResolvedVia:  toStr(m["resolvedVia"]),
	}
	return scope
}

func toStr(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func toBool(v interface{}) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int32:
		return int(n)
	case int64:
		return int(n)
	case string:
		id, _ := strconv.Atoi(n)
		return id
	default:
		return 0
	}
}
