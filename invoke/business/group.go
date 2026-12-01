package business

import (
	"context"

	"github.com/iznilul/gsgrpclib/client"
	business_rpc "github.com/iznilul/gsgrpclib/proto/business"
	"github.com/iznilul/gsgrpclib/utils"
)

// InvokeRpcBusinessUpdateGroupChatName 把企业微信客户群的新群名同步到业务服务，
// 业务侧在一个事务内更新该 chatID 关联的订单 / 流程实例 / 截图通知记录。
func InvokeRpcBusinessUpdateGroupChatName(chatID, chatGroupName string, ctx context.Context) error {
	map1 := map[string]interface{}{
		"chatID":        chatID,
		"chatGroupName": chatGroupName,
	}
	toAny, err := utils.ParseMapToAny(map1)
	if err != nil {
		return err
	}
	ao := &business_rpc.RequestAO{
		Map: toAny,
	}
	_, err = client.InvokeBusinessRPCMethod(ctx, "UpdateGroupChatName", ao)
	if err != nil {
		return err
	}
	return nil
}
