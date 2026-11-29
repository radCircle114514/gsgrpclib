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
	"errors"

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

// SubmitCaptureAO is the SubmitCapture request payload (carried in RequestAO.Map).
// Submitting only enqueues a render job: the daemon answers in milliseconds and a
// capture worker renders it later, so the caller never blocks on the browser.
type SubmitCaptureAO struct {
	SerialNumber   string // origin order; stored for correlation, never resolved here
	ContentNo      string // WCW content number, Tujun device SN, or manual report's real box/plate selection (semicolon-joined)
	Source         string // wcw (default) | tujun | manual
	StateSignature string // fingerprint of the track state (part of the dedup key); manual carries the internal MG correlation token
	Format         string // jpeg | png
	Quality        int
	Scale          int
	Limit          int // tujun point cap
	Extra          map[string]interface{}
}

func toSubmitMap(ao SubmitCaptureAO) map[string]interface{} {
	payload := map[string]interface{}{}
	if ao.SerialNumber != "" {
		payload["serialNumber"] = ao.SerialNumber
	}
	if ao.ContentNo != "" {
		payload["contentNo"] = ao.ContentNo
	}
	if ao.Source != "" {
		payload["source"] = ao.Source
	}
	if ao.StateSignature != "" {
		payload["stateSignature"] = ao.StateSignature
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

// InvokeRpcSubmitCapture enqueues one render job and returns immediately.
// The response carries recordId, status and superseded (the job ids that this
// submission cancelled because the track state moved on).
func InvokeRpcSubmitCapture(ao SubmitCaptureAO, ctx context.Context) (map[string]interface{}, error) {
	if ao.ContentNo == "" {
		return nil, errors.New("screenshot submit capture requires contentNo")
	}
	toAny, err := utils.ParseMapToAny(toSubmitMap(ao))
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeScreenshotRPCMethod(ctx, "SubmitCapture", &screenshot_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if err := checkCode(vo); err != nil {
		return nil, err
	}
	return parseMap(vo)
}

// ManualPointAO is the explicit single point rendered for a source="manual"
// capture. The daemon renders this point directly instead of pulling a
// multi-point trail from the tracking service.
type ManualPointAO struct {
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
	Address string  `json:"address,omitempty"`
	Text    string  `json:"text,omitempty"`
}

// InvokeRpcSubmitManualCapture enqueues a single-marker render for a
// user-entered point. contentNo is the report's real box/plate selection (a
// semicolon-joined list when several) and stateSignature is the internal MG
// correlation token used for dedup and tracking-service point lookup; the token
// is never passed as contentNo. manualPoint is carried inline so the daemon
// never needs to discover it. Like InvokeRpcSubmitCapture this only enqueues
// and returns in milliseconds.
func InvokeRpcSubmitManualCapture(serialNumber, contentNo, stateSignature string, manualPoint ManualPointAO, ctx context.Context) (map[string]interface{}, error) {
	if contentNo == "" {
		return nil, errors.New("manual capture requires contentNo")
	}
	ao := SubmitCaptureAO{
		SerialNumber:   serialNumber,
		ContentNo:      contentNo,
		Source:         "manual",
		StateSignature: stateSignature,
		Extra: map[string]interface{}{
			"manualPoint": manualPoint,
		},
	}
	return InvokeRpcSubmitCapture(ao, ctx)
}

// InvokeRpcQueryScreenshotRecords reads screenshot_record rows with the raw
// filter map, so callers can select by id list / status / serial number without
// a new wire method per filter combination.
func InvokeRpcQueryScreenshotRecords(payload map[string]interface{}, ctx context.Context) ([]map[string]interface{}, error) {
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

// InvokeRpcMarkScreenshotSent attaches one WorkTool messageID to a batch of
// screenshot_record ids and moves them to sent. A whole shipment can be pushed
// as a single image command, so one messageID legitimately covers many records.
func InvokeRpcMarkScreenshotSent(recordIDs []int, messageID string, ctx context.Context) (map[string]interface{}, error) {
	if messageID == "" {
		return nil, errors.New("mark screenshot sent requires messageID")
	}
	if len(recordIDs) == 0 {
		return nil, errors.New("mark screenshot sent requires recordIDs")
	}
	ids := make([]interface{}, 0, len(recordIDs))
	for _, id := range recordIDs {
		ids = append(ids, id)
	}
	payload := map[string]interface{}{"messageId": messageID, "recordIds": ids}
	toAny, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeScreenshotRPCMethod(ctx, "MarkScreenshotSent", &screenshot_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if err := checkCode(vo); err != nil {
		return nil, err
	}
	return parseMap(vo)
}
