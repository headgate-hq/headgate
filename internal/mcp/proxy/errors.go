// SPDX-License-Identifier: Apache-2.0

package proxy

import (
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Normalized codes from section 5 of the specification.
const (
	codeDenied            = "DENIED"
	codeMethodNotMediated = "METHOD_NOT_MEDIATED"
)

const (
	unclassifiedPolicyID = "unclassified-tool"
	unclassifiedReason   = "The tool is not classified, so Headgate blocked the call."
)

// denial is the structured content of a blocked call.
type denial struct {
	Code     string `json:"code"`
	PolicyID string `json:"policy_id"`
	Reason   string `json:"reason"`
}

// deniedUnclassified is a tool result rather than a protocol error, so that
// the model sees why the call did not run.
func deniedUnclassified() *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: codeDenied + ": " + unclassifiedReason}},
		StructuredContent: denial{
			Code:     codeDenied,
			PolicyID: unclassifiedPolicyID,
			Reason:   unclassifiedReason,
		},
	}
}

func methodNotMediated(method string) error {
	return &jsonrpc.Error{
		Code:    jsonrpc.CodeMethodNotFound,
		Message: fmt.Sprintf("method %q is not mediated by Headgate", method),
		Data:    json.RawMessage(`{"code":"` + codeMethodNotMediated + `"}`),
	}
}
