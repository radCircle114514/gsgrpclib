package aliyun

import (
	"context"
	"fmt"

	"github.com/iznilul/gsgrpclib/client"
	aliyun_rpc "github.com/iznilul/gsgrpclib/proto/aliyun"
	"github.com/iznilul/gsgrpclib/utils"
)

// InvokeRpcCompleteBailianApp invokes a published Bailian application (Flow
// Agent bucket, 应用调用) with one prompt and returns the response map
// (text / sessionID / requestID).
//
// appID and sessionID may be empty: the server falls back to its configured
// default application and starts a fresh server-side conversation. Pass the
// returned sessionID back on the next call to continue the same thread.
//
// Bailian answers can take minutes; callers should pass a context with a
// deadline generous enough for the application (client.SetTimeout keeps an
// existing deadline untouched).
func InvokeRpcCompleteBailianApp(ctx context.Context, appID, prompt, sessionID string) (map[string]interface{}, error) {
	req := map[string]interface{}{
		"appID":     appID,
		"prompt":    prompt,
		"sessionID": sessionID,
	}
	toAny, err := utils.ParseMapToAny(req)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeAliyunRPCMethod(ctx, "CompleteBailianApp", &aliyun_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if vo == nil {
		return nil, fmt.Errorf("CompleteBailianApp: 服务端无响应")
	}
	// The service reports success with gserrorlib.SUCCESS (0), not HTTP 200.
	if vo.Code != 0 {
		return nil, fmt.Errorf("CompleteBailianApp failed: code=%d msg=%s", vo.Code, vo.Msg)
	}
	return utils.ParseAnyToMap(vo.Map), nil
}
