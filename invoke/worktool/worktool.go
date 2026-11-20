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

func InvokeRpcSendTextMessage(ao *worktool_rpc.RequestAO, ctx context.Context) (map[string]interface{}, error) {
	vo, err := client.InvokeWorkToolRPCMethod(ctx, "SendTextMessage", ao)
	if err != nil {
		return nil, err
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
	if vo.Data == nil || len(vo.Data.Value) == 0 {
		return map[string]interface{}{}, nil
	}
	return utils.ParseAnyToMap(vo.Data), nil
}
