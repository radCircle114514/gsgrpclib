package business

import (
	"context"
	"strconv"

	"github.com/iznilul/gsgrpclib/client"
	business_rpc "github.com/iznilul/gsgrpclib/proto/business"
	"github.com/iznilul/gsgrpclib/utils"
)

func invokeWorktoolMapList(method string, payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	anyMap, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeBusinessRPCMethod(ctx, method, &business_rpc.RequestAO{Map: anyMap})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

func InvokeRpcFindWorktoolOngoingInsts(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeWorktoolMapList("FindWorktoolOngoingInsts", payload, ctx)
}

func InvokeRpcFindWorktoolHistoryInsts(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeWorktoolMapList("FindWorktoolHistoryInsts", payload, ctx)
}

func InvokeRpcFindWorktoolIdentityLinks(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeWorktoolMapList("FindWorktoolIdentityLinksByProcInstID", payload, ctx)
}

func InvokeRpcFindWorktoolBoxInfos(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeWorktoolMapList("FindWorktoolBoxInfos", payload, ctx)
}

func InvokeRpcFindWorktoolTraceInfos(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeWorktoolMapList("FindWorktoolTraceInfos", payload, ctx)
}

func InvokeRpcFindWorktoolInspectionInfos(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeWorktoolMapList("FindWorktoolInspectionInfos", payload, ctx)
}

func InvokeRpcFindWorktoolFormItems(ctx context.Context) ([]map[string]interface{}, error) {
	vo, err := client.InvokeBusinessRPCMethod(ctx, "FindWorktoolFormItems", &business_rpc.RequestAO{})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

// invokeWorktoolData is the single-value counterpart of invokeWorktoolMapList
// for worktool methods that answer via ResponseVO.Data rather than MapList.
func invokeWorktoolData(method string, payload map[string]interface{}, ctx context.Context) (interface{}, error) {
	anyMap, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeBusinessRPCMethod(ctx, method, &business_rpc.RequestAO{Map: anyMap})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToData(vo.Data), nil
}

// invokeWorktoolMap is the single-map counterpart of invokeWorktoolMapList for
// worktool methods that answer via ResponseVO.Map.
func invokeWorktoolMap(method string, payload map[string]interface{}, ctx context.Context) (map[string]interface{}, error) {
	anyMap, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeBusinessRPCMethod(ctx, method, &business_rpc.RequestAO{Map: anyMap})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMap(vo.Map), nil
}

// InvokeRpcFindWorktoolProcInstIDBySerialNumber resolves a process instance ID
// from its business serial number. middleValue selects the ongoing ("inst")
// or history table, mirroring the legacy WorkTool state-machine step-2 lookup.
func InvokeRpcFindWorktoolProcInstIDBySerialNumber(payload map[string]interface{}, ctx context.Context) (int, error) {
	data, err := invokeWorktoolData("FindWorktoolProcInstIDBySerialNumber", payload, ctx)
	if err != nil {
		return 0, err
	}
	switch number := data.(type) {
	case int:
		return number, nil
	case int64:
		return int(number), nil
	case float64:
		return int(number), nil
	case string:
		id, _ := strconv.Atoi(number)
		return id, nil
	default:
		return 0, nil
	}
}

// InvokeRpcFindWorktoolIdentityLinkByID returns a single approval node
// (identity link) by its ID, including the rendered form comment used by the
// legacy WorkTool state-machine step-3 node-detail view.
func InvokeRpcFindWorktoolIdentityLinkByID(payload map[string]interface{}, ctx context.Context) (map[string]interface{}, error) {
	return invokeWorktoolMap("FindWorktoolIdentityLinkByID", payload, ctx)
}
