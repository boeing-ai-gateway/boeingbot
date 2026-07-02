package artifacts

import (
	"context"
	"fmt"

	"github.com/boeing-ai-gateway/boeingbot/pkg/mcp"
	boeingconfig "github.com/boeing-ai-gateway/boeingbot/pkg/servers/boeing"
	"github.com/boeing-ai-gateway/boeingbot/pkg/version"
)

type Server struct {
	tools mcp.ServerTools
}

func NewServer() *Server {
	s := &Server{}

	s.tools = mcp.NewServerTools(
		mcp.NewServerTool("publishArtifact",
			"Publish a local workflow as a shareable artifact to the Boeing registry. "+
				"Reads the workflow directory, validates the SKILL.md, creates a ZIP, and uploads it.",
			s.publishArtifact),
		mcp.NewServerTool("listSubjects",
			"List Boeing users or groups that can be used as workflow-sharing subjects. "+
				"Set `type` to 'user' or 'group'. "+
				"Use the optional `query` to filter results by ID or name-like fields; leave it blank to list everything.",
			s.listSubjects),
		mcp.NewServerTool("setArtifactSubjects",
			"Replace the sharing subjects for a published workflow version in the Boeing registry. "+
				"If version is omitted, the latest version is updated. "+
				"Use an empty subject list to make it owner-only again. "+
				"Supported subject types are 'user', 'group', and 'selector' with id '*'. "+
				"Use the artifact ID returned by publishArtifact or searchArtifacts.",
			s.setArtifactSubjects),
		mcp.NewServerTool("searchArtifacts",
			"Search the Boeing registry for published artifacts (workflows) by keyword query. "+
				"This searches the REMOTE registry only — it does NOT find locally installed workflows. "+
				"To find installed workflows, read the local `workflows/` directory instead.",
			s.searchArtifacts),
		mcp.NewServerTool("installArtifact",
			"Download and install a published artifact from the Boeing registry into the local workspace.",
			s.installArtifact),
	)

	return s
}

func (s *Server) OnMessage(ctx context.Context, msg mcp.Message) {
	switch msg.Method {
	case "initialize":
		mcp.Invoke(ctx, msg, s.initialize)
	case "notifications/initialized":
		// nothing to do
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

type boeingConfig struct {
	baseURL    string
	authHeader string
}

func getBoeingConfig(ctx context.Context) (boeingConfig, error) {
	cfg, err := boeingconfig.GetConfig(ctx)
	if err != nil {
		return boeingConfig{}, fmt.Errorf("%w — artifact tools require a Boeing platform connection", err)
	}
	return boeingConfig{baseURL: cfg.BaseURL, authHeader: cfg.AuthHeader}, nil
}
