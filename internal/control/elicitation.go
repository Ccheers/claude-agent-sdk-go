// Package control MCP elicitation handling.
// This file answers elicitation requests, which the CLI sends when an MCP
// server asks the user for input.
package control

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/severity1/claude-agent-sdk-go/internal/shared"
)

// SubtypeElicitation is the incoming control request for an MCP elicitation.
const SubtypeElicitation = "elicitation"

// Type aliases for the elicitation types from the shared package.
type (
	// ElicitationRequest is an MCP server's request for user input.
	ElicitationRequest = shared.ElicitationRequest
	// ElicitationResult is the answer to an ElicitationRequest.
	ElicitationResult = shared.ElicitationResult
	// ElicitationCallback answers an MCP elicitation.
	ElicitationCallback = shared.ElicitationCallback
)

// WithElicitationCallback sets the callback that answers elicitation requests.
func WithElicitationCallback(callback ElicitationCallback) ProtocolOption {
	return func(p *Protocol) {
		p.elicitationCallback = callback
	}
}

// handleElicitationRequest answers an elicitation request. Without a callback
// it declines, as the TypeScript SDK does, instead of sending an error.
func (p *Protocol) handleElicitationRequest(ctx context.Context, requestID string, request map[string]any) error {
	p.mu.Lock()
	callback := p.elicitationCallback
	p.mu.Unlock()

	if callback == nil {
		return p.sendElicitationResponse(ctx, requestID, ElicitationResult{Action: shared.ElicitationActionDecline})
	}

	result, err := callback(ctx, parseElicitationRequest(requestID, request))
	if err != nil {
		return fmt.Errorf("elicitation callback error: %w", err)
	}
	if result.Action == "" {
		return fmt.Errorf("elicitation callback returned no action")
	}
	return p.sendElicitationResponse(ctx, requestID, result)
}

func parseElicitationRequest(requestID string, request map[string]any) ElicitationRequest {
	req := ElicitationRequest{
		RequestID:     requestID,
		URL:           getStringPtr(request, "url"),
		ElicitationID: getStringPtr(request, "elicitation_id"),
		Title:         getStringPtr(request, "title"),
		DisplayName:   getStringPtr(request, "display_name"),
		Description:   getStringPtr(request, "description"),
	}
	req.ServerName, _ = request["mcp_server_name"].(string)
	req.Message, _ = request["message"].(string)
	if mode, ok := request["mode"].(string); ok {
		req.Mode = shared.ElicitationMode(mode)
	}
	if schema, ok := request["requested_schema"].(map[string]any); ok {
		req.RequestedSchema = schema
	}
	if order, ok := request["property_order"].([]any); ok {
		for _, name := range order {
			if s, ok := name.(string); ok {
				req.PropertyOrder = append(req.PropertyOrder, s)
			}
		}
	}
	return req
}

func (p *Protocol) sendElicitationResponse(ctx context.Context, requestID string, result ElicitationResult) error {
	data, err := json.Marshal(SDKControlResponse{
		Type: MessageTypeControlResponse,
		Response: Response{
			Subtype:   ResponseSubtypeSuccess,
			RequestID: requestID,
			Response:  result,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to marshal elicitation response: %w", err)
	}
	return p.writeControlResponse(ctx, data)
}
