package config

import (
	"github.com/boeing-ai-gateway/boeingbot/pkg/mcp"
	"github.com/boeing-ai-gateway/boeingbot/pkg/types"
)

var UI = types.Config{
	Agents: map[string]types.Agent{
		"boeingbot.summary": {
			HookAgent: types.HookAgent{
				Name:  "boeingbot.summary",
				Model: "mini",
				Chat:  new(bool),
				Instructions: types.DynamicInstructions{
					Instructions: `- you will generate a short title based on the first message a user begins a conversation with
- ensure it is not more than 80 characters long
- the title should be a summary of the user's message
- do not use quotes or colons
- DO NOT MAKE ANY TOOL CALLS, this is purely for generating a title`,
				},
				Permissions: types.DenyAllPermissions(),
			},
		},
	},
	Publish: types.Publish{
		MCPServers: []string{"boeingbot.meta", "boeingbot.workflows", "boeingbot.tasks"},
		Tools: []string{
			"boeingbot.workflow-tools/deleteWorkflow",
			"boeingbot.skills/installSkill",
			"boeingbot.skills/deleteSkill",
			"boeingbot.system/uploadFile",
			"boeingbot.system/deleteFile",
			"boeingbot.artifacts/publishArtifact",
			"boeingbot.artifacts/installArtifact",
		},
		Resources: []string{"boeingbot.system"},
	},
	MCPServers: map[string]mcp.Server{
		"boeingbot.meta":           {},
		"boeingbot.workflows":      {},
		"boeingbot.workflow-tools": {},
		"boeingbot.tasks":          {},
		"boeingbot.system":         {},
		"boeingbot.artifacts":      {},
		"boeingbot.skills":         {},
	},
}
