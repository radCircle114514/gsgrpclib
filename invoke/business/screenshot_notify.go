package business

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/iznilul/gsgrpclib/client"
	business_rpc "github.com/iznilul/gsgrpclib/proto/business"
	"github.com/iznilul/gsgrpclib/utils"
)

// ScreenshotNotifyItem identifies one shipment member whose map screenshot is
// owed to the order's customer group. ContentNo is a WCW content number or a
// Tujun device SN; StateSignature fingerprints the track state to render, so a
// repeated registration of the same state is idempotent while a moved train
// creates a new row.
type ScreenshotNotifyItem struct {
	ContentNo      string `json:"contentNo"`
	Source         string `json:"source,omitempty"` // wcw (default) | tujun
	StateSignature string `json:"stateSignature,omitempty"`
}

// ScreenshotNotifyAO 是 RegisterScreenshotNotify 的请求载荷。
//
// Assignee 是发起本次运踪变更的业务用户 id：worktool 的指令记录以它做归属，投递时也用同一
// 个 id 记账，所以运踪服务必须传下来，不能由 business 猜。
type ScreenshotNotifyAO struct {
	SerialNumber string                 `json:"serialNumber"`
	TaskID       int                    `json:"taskID,omitempty"`
	Assignee     string                 `json:"assignee,omitempty"`
	ContentList  []ScreenshotNotifyItem `json:"contentList"`
}

// InvokeRpcBusinessRegisterScreenshotNotify records the screenshot delivery debt
// for an order and returns the persisted rows. Callers MUST register before
// submitting the render to gs-screenshot-service: the notify row is what makes a
// lost or timed-out render repairable instead of silently undelivered.
func InvokeRpcBusinessRegisterScreenshotNotify(ao ScreenshotNotifyAO, ctx context.Context) ([]map[string]interface{}, error) {
	if ao.SerialNumber == "" {
		return nil, errors.New("screenshot notify requires serialNumber")
	}
	if len(ao.ContentList) == 0 {
		return nil, errors.New("screenshot notify requires contentList")
	}
	map1 := map[string]interface{}{
		"serialNumber": ao.SerialNumber,
		"taskID":       ao.TaskID,
		"assignee":     ao.Assignee,
		"contentList":  ao.ContentList,
	}
	toAny, err := utils.ParseMapToAny(map1)
	if err != nil {
		return nil, err
	}
	request := &business_rpc.RequestAO{Map: toAny}
	vo, err := client.InvokeBusinessRPCMethod(ctx, "RegisterScreenshotNotify", request)
	if err != nil {
		return nil, err
	}
	if vo == nil || vo.Data == nil || len(vo.Data.Value) == 0 {
		return nil, nil
	}
	var rows []map[string]interface{}
	if err := json.Unmarshal(vo.Data.Value, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}
