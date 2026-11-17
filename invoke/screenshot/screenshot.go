// Package screenshot wraps the gs-screenshot-service ScreenshotRPC daemon.
//
// The daemon renders a headless Chromium map screenshot per request (cold
// browser), stores the file in a day folder, optionally uploads it to OSS and
// upserts a screenshot_record row. Like the other services it speaks the
// raw-JSON google.protobuf.Any envelope (empty type_url).
package screenshot

import (
	"context"
	"encoding/json"

	"github.com/iznilul/gsgrpclib/client"
	screenshot_rpc "github.com/iznilul/gsgrpclib/proto/screenshot"
	"github.com/iznilul/gsgrpclib/utils"
)

// CaptureAO is the CaptureScreenshot request payload (carried in RequestAO.Map).
type CaptureAO struct {
	ContentNo string                 `json:"contentNo"`
	Source    string                 `json:"source,omitempty"` // wcw (default) | tujun
	Format    string                 `json:"format,omitempty"` // jpeg | png
	Quality   int                    `json:"quality,omitempty"`
	Scale     int                    `json:"scale,omitempty"`
	Limit     int                    `json:"limit,omitempty"` // tujun point cap
	Extra     map[string]interface{} `json:"-"`
}

// ScreenshotStatusAO is the WorkTool delivery write-back payload.
type ScreenshotStatusAO struct {
	SuccessMessageIDList []string `json:"successMessageIDList"`
	FailMessageIDList    []string `json:"failMessageIDList"`
}

func toMap(ao CaptureAO) map[string]interface{} {
	payload := map[string]interface{}{
		"contentNo": ao.ContentNo,
	}
	if ao.Source != "" {
		payload["source"] = ao.Source
	}
	if ao.Format != "" {
		payload["format"] = ao.Format
	}
	if ao.Quality > 0 {
		payload["quality"] = ao.Quality
	}
	if ao.Scale > 0 {
		payload["scale"] = ao.Scale
	}
	if ao.Limit > 0 {
		payload["limit"] = ao.Limit
	}
	for k, v := range ao.Extra {
		payload[k] = v
	}
	return payload
}

// checkCode mirrors the gserrorlib SUCCESS==0 convention used by the daemon:
// a non-zero ResponseVO.Code is a business failure with the message in Msg.
func checkCode(vo *screenshot_rpc.ResponseVO) error {
	if vo == nil {
		return nil
	}
	if vo.Code != 0 {
		return &captureError{code: vo.Code, msg: vo.Msg}
	}
	return nil
}

type captureError struct {
	code int32
	msg  string
}

func (e *captureError) Error() string {
	if e.msg == "" {
		return "screenshot rpc failed"
	}
	return e.msg
}

// parseMap decodes a non-nil Any JSON object; nil returns nil, nil.
func parseMap(vo *screenshot_rpc.ResponseVO) (map[string]interface{}, error) {
	if vo == nil || vo.Data == nil || len(vo.Data.Value) == 0 {
		return nil, nil
	}
	var result map[string]interface{}
	if err := json.Unmarshal(vo.Data.Value, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// parseMapList decodes a JSON array of objects from ResponseVO.Data.
func parseMapList(vo *screenshot_rpc.ResponseVO) ([]map[string]interface{}, error) {
	if vo == nil || vo.Data == nil || len(vo.Data.Value) == 0 {
		return nil, nil
	}
	var result []map[string]interface{}
	if err := json.Unmarshal(vo.Data.Value, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// InvokeRpcCaptureScreenshot renders one identifier and returns its capture
// payload (file name/path, OSS URL, record id/status). The caller MUST pass a
// context carrying an explicit deadline: a cold-browser capture takes seconds,
// longer than the library's default 10s test/prod timeout.
func InvokeRpcCaptureScreenshot(ao CaptureAO, ctx context.Context) (map[string]interface{}, error) {
	toAny, err := utils.ParseMapToAny(toMap(ao))
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeScreenshotRPCMethod(ctx, "CaptureScreenshot", &screenshot_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if err := checkCode(vo); err != nil {
		return nil, err
	}
	return parseMap(vo)
}

// InvokeRpcBatchCaptureScreenshots renders several identifiers in one
// cold-browser run and returns one capture payload per identifier.
func InvokeRpcBatchCaptureScreenshots(contentNos []string, source string, ctx context.Context) ([]map[string]interface{}, error) {
	payload := map[string]interface{}{"contentNos": contentNos}
	if source != "" {
		payload["source"] = source
	}
	toAny, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeScreenshotRPCMethod(ctx, "BatchCaptureScreenshots", &screenshot_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if err := checkCode(vo); err != nil {
		return nil, err
	}
	return parseMapList(vo)
}

// InvokeRpcRefreshScreenshotStatus applies the WorkTool delivery write-back,
// flipping screenshot_record status by message_id. Idempotent on the server.
func InvokeRpcRefreshScreenshotStatus(ao ScreenshotStatusAO, ctx context.Context) (map[string]interface{}, error) {
	toAny, err := utils.ParseDataToAny(ao)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeScreenshotRPCMethod(ctx, "RefreshScreenshotStatus", &screenshot_rpc.RequestAO{Data: toAny})
	if err != nil {
		return nil, err
	}
	if err := checkCode(vo); err != nil {
		return nil, err
	}
	return parseMap(vo)
}

// InvokeRpcListScreenshotRecords returns recent screenshot_record rows,
// optionally filtered by status and/or content number.
func InvokeRpcListScreenshotRecords(status int, contentNo string, limit int, ctx context.Context) ([]map[string]interface{}, error) {
	payload := map[string]interface{}{}
	if status >= 0 {
		payload["status"] = status
	}
	if contentNo != "" {
		payload["contentNo"] = contentNo
	}
	if limit > 0 {
		payload["limit"] = limit
	}
	toAny, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeScreenshotRPCMethod(ctx, "ListScreenshotRecords", &screenshot_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if err := checkCode(vo); err != nil {
		return nil, err
	}
	return parseMapList(vo)
}
