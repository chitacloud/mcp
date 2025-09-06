package mcpservertypes

// MCPRegistry interface defines the contract for MCP tool registrationuld implement
type MCPRegistry interface {
	// GetTools returns a list of registered tools
	GetTools() []MCPToolDefinition[any, any]
	// GetServerName returns the name of the MCP server
	GetServerName() string
	// GetServerDescription returns the description of the MCP server
	GetServerDescription() string
	// GetServerVersion returns the version of the MCP server
	GetServerVersion() string
}

// MCPToolDefinition represents a tool definition
type MCPToolDefinition[T, R any] struct {
	Name        string
	Description string
	// Handler is the actual function with any signature
	Handler func(T) (R, error)
}
