package aliyun

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc/metadata"

	"github.com/iznilul/gsgrpclib/client"
	aliyun_rpc "github.com/iznilul/gsgrpclib/proto/aliyun"
	"github.com/iznilul/gsgrpclib/utils"
)

// ChatRequest is one turn of a server-managed Bailian conversation.
//
// UserID is the field that makes it a conversation: gs-aliyun-service derives its
// thread key from it (together with From) and resolves that key to a thread id in
// Redis, so the caller never stores or echoes a thread id. Leave it empty and the
// server has nothing to key on — every turn becomes a fresh conversation.
type ChatRequest struct {
	// UserID is who is talking, in the calling service's own terms (a WeCom
	// userid, a member id). Sent as the "userid" metadata.
	UserID string
	// From names the calling service ("wecom", "booking"). Sent as the "from"
	// metadata and kept out of the thread key only when empty.
	From string
	// RequestID correlates this call with the server's log. Optional: the server
	// generates one when absent. Sent as "x-request-id".
	RequestID string

	// Prompt is this turn's user message. Required.
	Prompt string
	// AppID names a published application; empty uses [flowagent].appid.
	AppID string
	// ThreadID overrides the metadata-derived conversation: pass it when the
	// caller keeps its own thread ids, or when the conversation belongs to
	// something that is not a user (a group chat, a ticket).
	ThreadID string
	// Reset drops the stored conversation before this turn and starts a new one
	// under the same key.
	Reset bool
	// TimeoutSec bounds the blocking turn server-side; the server caps it by its
	// own budget. Zero leaves it unset.
	TimeoutSec int
	// BizParams passes the application's custom variables as flat biz_params keys.
	BizParams map[string]interface{}
}

// ChatReply is the answer to one turn.
type ChatReply struct {
	// Text is the assembled answer.
	Text string
	// ThreadID is the conversation this turn ran on. Store it to address that
	// conversation directly next time; it is not required to continue it.
	ThreadID string
	// Resumed reports a conversation that already held an exchange, i.e. the
	// server really did find the previous turns. False on a first turn, and
	// false when the server could not resolve a stored thread — which is how a
	// caller notices its key changed underneath it (a different From, say).
	Resumed bool
	// Turns is how many turns the conversation holds, this one included.
	Turns int

	ResponseID string
	RequestID  string
	SessionID  string
	Status     string
	Mode       string
	Complete   bool

	InputTokens  int
	OutputTokens int
	TotalTokens  int
	ElapsedMS    int64
}

// InvokeRpcChatBailian asks one turn and waits for the answer.
//
// The whole call blocks while the application generates, which for a 工作流应用 can be
// minutes. ctx MUST carry a deadline long enough for that: client.SetTimeout leaves an
// existing deadline untouched but clamps a deadline-free context to 10s outside dev, so
// a caller that forgets one loses the turn before Bailian finishes.
func InvokeRpcChatBailian(ctx context.Context, req ChatRequest) (*ChatReply, error) {
	if strings.TrimSpace(req.Prompt) == "" {
		return nil, fmt.Errorf("ChatBailian: prompt is required")
	}
	payload := map[string]interface{}{"prompt": req.Prompt}
	if appID := strings.TrimSpace(req.AppID); appID != "" {
		payload["appID"] = appID
	}
	if threadID := strings.TrimSpace(req.ThreadID); threadID != "" {
		payload["threadID"] = threadID
	}
	if req.Reset {
		payload["reset"] = true
	}
	if req.TimeoutSec > 0 {
		payload["timeoutSec"] = float64(req.TimeoutSec)
	}
	if len(req.BizParams) > 0 {
		payload["bizParams"] = req.BizParams
	}

	toAny, err := utils.ParseMapToAny(payload)
	if err != nil {
		return nil, err
	}
	vo, err := client.InvokeAliyunRPCMethod(chatContext(ctx, req), "ChatBailian", &aliyun_rpc.RequestAO{Map: toAny})
	if err != nil {
		return nil, err
	}
	if vo == nil {
		return nil, fmt.Errorf("ChatBailian: 服务端无响应")
	}
	// The service reports success with gserrorlib.SUCCESS (0), not HTTP 200.
	if vo.Code != 0 {
		return nil, fmt.Errorf("ChatBailian failed: code=%d msg=%s", vo.Code, vo.Msg)
	}
	return parseChatReply(utils.ParseAnyToMap(vo.Map)), nil
}

// chatContext attaches the identity metadata the server's thread interceptor reads.
// Without it the server has no key to resolve, and each turn is its own conversation.
func chatContext(ctx context.Context, req ChatRequest) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	var pairs []string
	if from := strings.TrimSpace(req.From); from != "" {
		pairs = append(pairs, "from", from)
	}
	if userID := strings.TrimSpace(req.UserID); userID != "" {
		pairs = append(pairs, "userid", userID)
	}
	if id := strings.TrimSpace(req.RequestID); id != "" {
		pairs = append(pairs, "x-request-id", id)
	}
	if len(pairs) == 0 {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, pairs...)
}

func parseChatReply(m map[string]interface{}) *ChatReply {
	reply := &ChatReply{}
	if m == nil {
		return reply
	}
	reply.Text, _ = m["text"].(string)
	reply.ThreadID, _ = m["threadID"].(string)
	reply.Resumed, _ = m["resumed"].(bool)
	reply.Turns = chatInt(m["turns"])
	reply.ResponseID, _ = m["responseID"].(string)
	reply.RequestID, _ = m["requestID"].(string)
	reply.SessionID, _ = m["sessionID"].(string)
	reply.Status, _ = m["status"].(string)
	reply.Mode, _ = m["mode"].(string)
	reply.Complete, _ = m["complete"].(bool)
	reply.InputTokens = chatInt(m["inputTokens"])
	reply.OutputTokens = chatInt(m["outputTokens"])
	reply.TotalTokens = chatInt(m["totalTokens"])
	reply.ElapsedMS = int64(chatInt(m["elapsedMs"]))
	return reply
}

// chatInt reads a number that arrived through JSON, where every numeric is a float64,
// and tolerates the int64 a caller may set directly.
func chatInt(v interface{}) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case string:
		i, _ := strconv.Atoi(n)
		return i
	}
	return 0
}

// ChatDeadline is the context a caller should hand InvokeRpcChatBailian when it has no
// better idea: generous enough for a slow application, short enough to not hang forever.
func ChatDeadline() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 4*time.Minute)
}
