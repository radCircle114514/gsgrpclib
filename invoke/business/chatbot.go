package business

import (
	"context"
	"strconv"

	"github.com/iznilul/gsgrpclib/client"
	business_rpc "github.com/iznilul/gsgrpclib/proto/business"
	"github.com/iznilul/gsgrpclib/utils"
)

func invokeChatbotMapList(method string, payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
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

func InvokeRpcFindChatbotOngoingInsts(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeChatbotMapList("FindChatbotOngoingInsts", payload, ctx)
}

func InvokeRpcFindChatbotHistoryInsts(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeChatbotMapList("FindChatbotHistoryInsts", payload, ctx)
}

func InvokeRpcFindChatbotIdentityLinks(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeChatbotMapList("FindChatbotIdentityLinksByProcInstID", payload, ctx)
}

func InvokeRpcFindChatbotBoxInfos(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeChatbotMapList("FindChatbotBoxInfos", payload, ctx)
}

func InvokeRpcFindChatbotTraceInfos(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeChatbotMapList("FindChatbotTraceInfos", payload, ctx)
}

func InvokeRpcFindChatbotInspectionInfos(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	return invokeChatbotMapList("FindChatbotInspectionInfos", payload, ctx)
}

func InvokeRpcFindChatbotFormItems(ctx context.Context) ([]map[string]interface{}, error) {
	vo, err := client.InvokeBusinessRPCMethod(ctx, "FindChatbotFormItems", &business_rpc.RequestAO{})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

// invokeChatbotData is the single-value counterpart of invokeChatbotMapList
// for chatbot methods that answer via ResponseVO.Data rather than MapList.
func invokeChatbotData(method string, payload map[string]interface{}, ctx context.Context) (interface{}, error) {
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

// invokeChatbotMap is the single-map counterpart of invokeChatbotMapList for
// chatbot methods that answer via ResponseVO.Map.
func invokeChatbotMap(method string, payload map[string]interface{}, ctx context.Context) (map[string]interface{}, error) {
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

// InvokeRpcFindChatbotProcInstIDBySerialNumber resolves a process instance ID
// from its business serial number. middleValue selects the ongoing ("inst")
// or history table, mirroring the worktool chatbot's step-2 lookup.
func InvokeRpcFindChatbotProcInstIDBySerialNumber(payload map[string]interface{}, ctx context.Context) (int, error) {
	data, err := invokeChatbotData("FindChatbotProcInstIDBySerialNumber", payload, ctx)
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

// InvokeRpcFindChatbotIdentityLinkByID returns a single approval node
// (identity link) by its ID, including the rendered form comment used by the
// worktool chatbot's step-3 node-detail view.
func InvokeRpcFindChatbotIdentityLinkByID(payload map[string]interface{}, ctx context.Context) (map[string]interface{}, error) {
	return invokeChatbotMap("FindChatbotIdentityLinkByID", payload, ctx)
}
