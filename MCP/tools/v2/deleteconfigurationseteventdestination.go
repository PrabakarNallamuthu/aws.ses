package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/amazon-simple-email-service/mcp-server/config"
	"github.com/amazon-simple-email-service/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func DeleteconfigurationseteventdestinationHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		ConfigurationSetNameVal, ok := args["ConfigurationSetName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: ConfigurationSetName"), nil
		}
		ConfigurationSetName, ok := ConfigurationSetNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: ConfigurationSetName"), nil
		}
		EventDestinationNameVal, ok := args["EventDestinationName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: EventDestinationName"), nil
		}
		EventDestinationName, ok := EventDestinationNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: EventDestinationName"), nil
		}
		url := fmt.Sprintf("%s/v2/email/configuration-sets/%s/event-destinations/%s", cfg.BaseURL, ConfigurationSetName, EventDestinationName)
		req, err := http.NewRequest("DELETE", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Handle multiple authentication parameters
		if cfg.BearerToken != "" {
			req.Header.Set("X-Amz-Security-Token", cfg.BearerToken)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result models.DeleteConfigurationSetEventDestinationResponse
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateDeleteconfigurationseteventdestinationTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("delete_v2_email_configuration-sets_ConfigurationSetName_event-destinations_EventDestinationName",
		mcp.WithDescription("<p>Delete an event destination.</p> <p> <i>Events</i> include message sends, deliveries, opens, clicks, bounces, and complaints. <i>Event destinations</i> are places that you can send information about these events to. For example, you can send event data to Amazon SNS to receive notifications when you receive bounces or complaints, or you can use Amazon Kinesis Data Firehose to stream data to Amazon S3 for long-term storage.</p>"),
		mcp.WithString("ConfigurationSetName", mcp.Required(), mcp.Description("The name of the configuration set that contains the event destination to delete.")),
		mcp.WithString("EventDestinationName", mcp.Required(), mcp.Description("The name of the event destination to delete.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    DeleteconfigurationseteventdestinationHandler(cfg),
	}
}
