package wecom

import (
	"context"

	"github.com/iznilul/gsgrpclib/client"
	wecom_rpc "github.com/iznilul/gsgrpclib/proto/wecom"
	"github.com/iznilul/gsgrpclib/utils"
)

func InvokeRpcGetApprovalDetail(spNo string, ctx context.Context) (map[string]interface{}, error) {
	data, err := utils.ParseDataToAny(spNo)
	if err != nil {
		return nil, err
	}
	ao := &wecom_rpc.RequestAO{Data: data}
	vo, err := client.InvokeWecomRPCMethod(ctx, "GetApprovalDetail", ao)
	if err != nil {
		return nil, err
	}
	map1 := utils.ParseAnyToMap(vo.Map)
	return map1, nil
}

// InvokeRpcGetApprovalList fetches approval numbers in [startTime, endTime].
// startTime/endTime are unix timestamps (seconds). filters narrows the result;
// pass nil to fetch everything. Each map entry maps to one item in the WeCom
// "filters" array, e.g. {"key":"template_id","value":"..."} or
// {"key":"sp_no","obj_value":{"new_id":"..."}}.
func InvokeRpcGetApprovalList(startTime, endTime int64, filters []map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
	map1 := map[string]interface{}{
		"startTime": startTime,
		"endTime":   endTime,
		"filters":   filters,
	}
	toAny, err := utils.ParseMapToAny(map1)
	if err != nil {
		return nil, err
	}
	ao := &wecom_rpc.RequestAO{Map: toAny}
	vo, err := client.InvokeWecomRPCMethod(ctx, "GetApprovalList", ao)
	if err != nil {
		return nil, err
	}
	mapList := utils.ParseAnyToMapList(vo.MapList)
	return mapList, nil
}

// InvokeRpcGetApprovalTemplate fetches an approval template (审批模板详情): its control
// ids, control types and required flags. Use it before submitting a form so the
// apply_data contents match the template currently configured in the WeCom admin.
func InvokeRpcGetApprovalTemplate(templateID string, ctx context.Context) (map[string]interface{}, error) {
	data, err := utils.ParseDataToAny(templateID)
	if err != nil {
		return nil, err
	}
	ao := &wecom_rpc.RequestAO{Data: data}
	vo, err := client.InvokeWecomRPCMethod(ctx, "GetApprovalTemplate", ao)
	if err != nil {
		return nil, err
	}
	map1 := utils.ParseAnyToMap(vo.Map)
	return map1, nil
}

// InvokeRpcCreateApproval submits an approval application (提交审批申请) and returns
// {"spNo": "...", "templateId": "..."} plus the fields the downstream service echoes back.
//
// params mirrors the WeCom oa/applyevent body in camelCase:
//
//	templateId      审批模板 id，留空表示「业务辅助审批」
//	creatorUserid   提单人 userid，留空取 form.applicant
//	departmentId    提单部门 id，留空由企业微信取主部门
//	approvers       审批人 userid 列表（单节点或签）
//	nodes           完整审批流程 [{type, approveRel, userids[], sources[], optional}]，与 approvers 二选一
//	               approverSources / node.sources 取 "applicant_leader" | "helper_leader" | "tag:<标签ID或名称>"，
//	               由下游按 user 表 leader_id（通讯录 direct_leader）与 tag/user_tag 表动态解析成审批人；
//	               optional=true 的节点解析不到成员时整节跳过（流程随之变短）
//	useTemplateFlow true 则改用模板后台配置的审批流（业务辅助审批当前会被企业微信拒绝）
//	form            模板表单，业务辅助审批为
//	                {applicant, helpers[], businessNumber, customerName, workContent}
//
// approvers 与 nodes 都不给时按提单人自审提交，只通知提单人。
func InvokeRpcCreateApproval(params map[string]interface{}, ctx context.Context) (map[string]interface{}, error) {
	map1, err := utils.ParseMapToAny(params)
	if err != nil {
		return nil, err
	}
	ao := &wecom_rpc.RequestAO{Map: map1}
	vo, err := client.InvokeWecomRPCMethod(ctx, "CreateApproval", ao)
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMap(vo.Map), nil
}
