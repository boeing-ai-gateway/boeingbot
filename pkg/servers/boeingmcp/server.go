package boeingmcp

import (
	"context"

	"github.com/boeing-ai-gateway/boeingbot/pkg/mcp"
	"github.com/boeing-ai-gateway/boeingbot/pkg/version"
)

type Server struct {
	configDir string
	tools     mcp.ServerTools
}

func NewServer(configDir string) *Server {
	s := &Server{
		configDir: configDir,
	}

	s.tools = mcp.NewServerTools(
		mcp.NewServerTool("refreshMCPServerConfig", `Refreshes the mcp-cli configuration derived from the user's currently connected Boeing MCP servers.

Use this after connecting a new MCP server in Boeing when you need it to appear immediately in mcp-cli instead of waiting for the local cache to expire.

The refresh affects future mcp-cli commands that use this configuration.`, s.refreshMCPServerConfig),
	)

	return s
}

func (s *Server) OnMessage(ctx context.Context, msg mcp.Message) {
	switch msg.Method {
	case "initialize":
		mcp.Invoke(ctx, msg, s.initialize)
	case "notifications/initialized":
	case "notifications/cancelled":
		mcp.HandleCancelled(ctx, msg)
	case "tools/list":
		mcp.Invoke(ctx, msg, s.tools.List)
	case "tools/call":
		mcp.Invoke(ctx, msg, s.tools.Call)
	default:
		msg.SendError(ctx, mcp.ErrRPCMethodNotFound.WithMessage("%v", msg.Method))
	}
}

func (s *Server) initialize(ctx context.Context, _ mcp.Message, params mcp.InitializeRequest) (*mcp.InitializeResult, error) {
	return &mcp.InitializeResult{
		ProtocolVersion: params.ProtocolVersion,
		Capabilities: mcp.ServerCapabilities{
			Tools: &mcp.ToolsServerCapability{},
		},
		ServerInfo: mcp.ServerInfo{
			Name:    version.Name,
			Version: version.Get().String(),
		},
	}, nil
}

func (s *Server) refreshMCPServerConfig(ctx context.Context, _ struct{}) (map[string]any, error) {
	if _, err := PrepareMCPCLIConfig(ctx, s.configDir, true); err != nil {
		return nil, err
	}

	return map[string]any{
		"success": true,
		"message": "Refreshed mcp-cli config.",
	}, nil
}
