package track

import (
	"context"

	"github.com/iznilul/gsgrpclib/client"
	track_rpc "github.com/iznilul/gsgrpclib/proto/track"
	"github.com/iznilul/gsgrpclib/utils"
)

// ManualGeoAO is one user-entered geo point (人工定位上报). Coordinates use the
// Google tile datum (WGS84) as picked on the map, unlike Tujun's BD09 points.
type ManualGeoAO struct {
	SerialNumber string  `json:"serialNumber"`
	TaskID       int     `json:"taskId,omitempty"`
	Address      string  `json:"address"`
	Lat          float64 `json:"lat"`
	Lng          float64 `json:"lng"`
	UserID       string  `json:"userId,omitempty"`
	// ContentNo is the per-point internal correlation token used by the
	// screenshot pipeline (carried as stateSignature, never as the screenshot
	// contentNo); when empty the tracking service generates one.
	ContentNo string `json:"contentNo,omitempty"`
}

// InvokeRpcTrackSaveManualGeoLocation persists one manual geo point for a
// business order. The payload travels in RequestAO.Map as raw JSON.
func InvokeRpcTrackSaveManualGeoLocation(ao ManualGeoAO, ctx context.Context) (map[string]interface{}, error) {
	payload := map[string]interface{}{
		"serialNumber": ao.SerialNumber,
		"address":      ao.Address,
		"lat":          ao.Lat,
		"lng":          ao.Lng,
	}
	if ao.TaskID > 0 {
		payload["taskId"] = ao.TaskID
	}
	if ao.UserID != "" {
		payload["userId"] = ao.UserID
	}
	if ao.ContentNo != "" {
		payload["contentNo"] = ao.ContentNo
	}
	toAny, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeTrackRPCMethod(ctx, "SaveManualGeoLocation", &track_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMap(vo.Map), nil
}

// InvokeRpcTrackFindManualGeoLocationListBySerialNumber returns the manual
// points stored under one business order serial number, newest first.
func InvokeRpcTrackFindManualGeoLocationListBySerialNumber(serialNumber string, ctx context.Context) ([]map[string]interface{}, error) {
	toAny, err := utils.ParseMapToAny(map[string]interface{}{"serialNumber": serialNumber})
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeTrackRPCMethod(ctx, "FindManualGeoLocationListBySerialNumber",
		&track_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMapList(vo.MapList), nil
}

// InvokeRpcTrackFindManualGeoLocationByContentNo returns one manual point by
// its screenshot correlation token (contentNo).
func InvokeRpcTrackFindManualGeoLocationByContentNo(contentNo string, ctx context.Context) (map[string]interface{}, error) {
	toAny, err := utils.ParseMapToAny(map[string]interface{}{"contentNo": contentNo})
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeTrackRPCMethod(ctx, "FindManualGeoLocationByContentNo",
		&track_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	return utils.ParseAnyToMap(vo.Map), nil
}
