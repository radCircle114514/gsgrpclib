package track

import (
	"context"

	"github.com/iznilul/gsgrpclib/client"
	track_rpc "github.com/iznilul/gsgrpclib/proto/track"
	"github.com/iznilul/gsgrpclib/utils"
)

// InvokeRpcTrackPauseSubscribe 暂停某个业务流水号下的全部实时物畅网(WCW)与途骏(Tujun)
// 订阅（is_active -> 0）。业务服务在任务回退或整单退回时调用，使退回的单子停止运踪/定位
// 同步与推送。返回本次被暂停的记录总数（WCW + Tujun 合计），重复调用幂等。
func InvokeRpcTrackPauseSubscribe(serialNumber string, ctx context.Context) (int64, error) {
	map1 := map[string]interface{}{
		"serialNumber": serialNumber,
	}
	toAny, err := utils.ParseMapToAny(map1)
	if err != nil {
		return 0, err
	}
	ao := &track_rpc.RequestAO{
		Map: toAny,
	}
	vo, err := client.InvokeTrackRPCMethod(ctx, "PauseSubscribe", ao)
	if err != nil {
		return 0, err
	}
	count, _ := utils.ParseAnyToData(vo.Data).(float64)
	return int64(count), nil
}
