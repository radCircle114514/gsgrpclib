package worktool

import (
	"context"
	"errors"

	"github.com/iznilul/gsgrpclib/client"
	worktool_rpc "github.com/iznilul/gsgrpclib/proto/worktool"
	"github.com/iznilul/gsgrpclib/utils"
)

func InvokeRpcListRobots(ctx context.Context) ([]map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "ListRobots", &worktool_rpc.RequestAO{})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

func InvokeRpcGetRobot(robotKey string, ctx context.Context) (map[string]interface{}, error) {
	ao, err := buildMapAO(map[string]interface{}{"robotKey": robotKey})
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "GetRobot", ao)
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMap(vo.Map), nil
}

func InvokeRpcFlushAllRobotCustomers(ctx context.Context) ([]map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "FlushAllRobotCustomers", &worktool_rpc.RequestAO{})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

func InvokeRpcFlushAllRobotGroups(ctx context.Context) ([]map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "FlushAllRobotGroups", &worktool_rpc.RequestAO{})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

// Error 是 worktool RPC 返回的业务失败（ResponseVO.Code != 0）。
//
// 为什么不能靠 Go error 传额度：一元 gRPC 只会把「响应消息」或「status」其中一个交到
// 客户端手上，服务端 handler 一旦返回非空 error，整个 ResponseVO 会被丢弃（实测客户端
// 拿到 code=0 / msg="" / data=nil）。所以服务端把「命中限流 / 夜间禁发」表达成 Code != 0
// 的完整 VO，这里按 Code 还原成 error —— 既保住调用方原有的 if err != nil 分支，
// 又把 Data 一起带回来，额度与重试时间不会丢。
//
// 与 invoke/screenshot 的 checkCode 是同一套约定（SUCCESS == 0）。
type Error struct {
	Code int32
	Msg  string
	// Data 是被拒时服务端仍带回来的载荷（quota / hint）。成功时为 nil，调用方按
	// InvokeRpc* 的返回值取数据即可。
	Data map[string]interface{}
}

func (e *Error) Error() string {
	if e.Msg == "" {
		return "worktool rpc failed"
	}
	return e.Msg
}

// checkCode 把 Code != 0 的响应转成 *Error；Code == 0 返回 nil。
// vo 为 nil 时同样返回 nil，交由传输层错误处理，避免把「没响应」误报成「业务失败」。
func checkCode(vo *worktool_rpc.ResponseVO) *Error {
	if vo == nil || vo.Code == 0 {
		return nil
	}
	var data map[string]interface{}
	if vo.Data != nil {
		data = utils.ParseAnyToMap(vo.Data)
	}
	return &Error{Code: vo.Code, Msg: vo.Msg, Data: data}
}

func InvokeRpcSendTextMessage(ao *worktool_rpc.RequestAO, ctx context.Context) (map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "SendTextMessage", ao)
	if err != nil {
		return nil, err
	}
	// 被拒时把载荷一并返回：调用方需要在 err != nil 的分支里读 quota / hint，
	// 才能告诉用户「剩几条、几点能重试」，而不是只有一句话。
	if rpcErr := checkCode(vo); rpcErr != nil {
		return rpcErr.Data, rpcErr
	}
	return utils.ParseAnyToMap(vo.Data), nil
}

func InvokeRpcAddCustomer(ao *worktool_rpc.RequestAO, ctx context.Context) (map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "AddCustomer", ao)
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMap(vo.Data), nil
}

func InvokeRpcUpdateCustomerRemark(ao *worktool_rpc.RequestAO, ctx context.Context) (map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "UpdateCustomerRemark", ao)
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMap(vo.Data), nil
}

func InvokeRpcQueryCommandResults(ao *worktool_rpc.RequestAO, ctx context.Context) ([]map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "QueryCommandResults", ao)
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

func InvokeRpcQueryCommandResultByMessageID(ao *worktool_rpc.RequestAO, ctx context.Context) ([]map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "QueryCommandResultByMessageID", ao)
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

func InvokeRpcSyncCommandResults(ctx context.Context) (map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "SyncCommandResults", &worktool_rpc.RequestAO{})
	if err != nil {
		return nil, err
	}
	if vo.Data == nil {
		return map[string]interface{}{}, nil
	}
	return utils.ParseAnyToMap(vo.Data), nil
}

func InvokeRpcSaveCommandResults(ao *worktool_rpc.RequestAO, ctx context.Context) error {
	_, err := client.InvokeWorkToolRPCMethod(ctx, "SaveCommandResults", ao)
	return err
}

func InvokeRpcListPendingResults(robotKey string, ctx context.Context) ([]map[string]interface{}, error) {
	ao, err := buildMapAO(map[string]interface{}{"robotKey": robotKey})
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "ListPendingResults", ao)
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

func InvokeRpcClearReplyNumber(ctx context.Context) error {
	_, err := client.InvokeWorkToolRPCMethod(ctx, "ClearReplyNumber", &worktool_rpc.RequestAO{})
	return err
}

func buildMapAO(data map[string]interface{}) (*worktool_rpc.RequestAO, error) {
	anyMap, err := utils.ParseMapToAny(data)
	if err != nil {
		return nil, err
	}
	return &worktool_rpc.RequestAO{Map: anyMap}, nil
}

// SendImageItem is one image inside a WorkTool type=218 command. FileURL must be
// publicly downloadable by the WeChat client, so use the permanent OSS URL rather
// than a short-lived signed one. WebP is not supported by WorkTool.
type SendImageItem struct {
	ObjectName string `json:"objectName,omitempty"`
	FileURL    string `json:"fileUrl"`
	ExtraText  string `json:"extraText,omitempty"`
}

// SendImageMessageAO is the SendImageMessage payload. ImageList is sent as a
// single WorkTool command, so one shipment's several containers reach the group
// as one command (one quota unit) and share one messageID.
type SendImageMessageAO struct {
	RobotKey  string          `json:"robotKey,omitempty"`
	RobotID   string          `json:"robotID,omitempty"`
	UserID    string          `json:"userID,omitempty"`
	TitleList []string        `json:"titleList"`
	ImageList []SendImageItem `json:"imageList"`
}

// InvokeRpcSendImageMessage pushes one or more images to a customer group and
// returns the response payload, whose messageID covers the whole batch.
func InvokeRpcSendImageMessage(ao SendImageMessageAO, ctx context.Context) (map[string]interface{}, error) {
	if len(ao.ImageList) == 0 {
		return nil, errors.New("worktool send image message requires at least one image")
	}
	payload := map[string]interface{}{
		"robotKey":  ao.RobotKey,
		"robotID":   ao.RobotID,
		"userID":    ao.UserID,
		"titleList": ao.TitleList,
		"imageList": ao.ImageList,
	}
	toAny, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "SendImageMessage", &worktool_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if rpcErr := checkCode(vo); rpcErr != nil {
		return rpcErr.Data, rpcErr
	}
	if vo.Data == nil || len(vo.Data.Value) == 0 {
		return map[string]interface{}{}, nil
	}
	return utils.ParseAnyToMap(vo.Data), nil
}
