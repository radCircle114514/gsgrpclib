package track

import (
	"context"

	"github.com/iznilul/gsgrpclib/client"
	track_rpc "github.com/iznilul/gsgrpclib/proto/track"
	"github.com/iznilul/gsgrpclib/utils"
)

// InvokeRpcTrackSubscribeTujun subscribes one or more Tujun (途君 GPS) devices
// via the tracking service over gRPC. plateList pairs positionally with snList
// (one GPS device per truck) and may be nil for backward compatibility.
// enableScreenshot=true makes the tracking service request a map screenshot
// from gs-screenshot-service on every location update of these devices.
func InvokeRpcTrackSubscribeTujun(snList, plateList []string, serialNumber, userID string, enableScreenshot bool, ctx context.Context) error {
	map1 := map[string]interface{}{
		"snList":           snList,
		"plateList":        plateList,
		"serialNumber":     serialNumber,
		"userID":           userID,
		"enableScreenshot": enableScreenshot,
	}
	toAny, err := utils.ParseMapToAny(map1)
	if err != nil {
		return err
	}
	ao := &track_rpc.RequestAO{
		Map: toAny,
	}
	if _, err := client.InvokeTrackRPCMethod(ctx, "SubscribeTujun", ao); err != nil {
		return err
	}
	return nil
}
