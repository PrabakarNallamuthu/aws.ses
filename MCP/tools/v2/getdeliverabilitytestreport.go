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

func GetdeliverabilitytestreportHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		ReportIdVal, ok := args["ReportId"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: ReportId"), nil
		}
		ReportId, ok := ReportIdVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: ReportId"), nil
		}
		url := fmt.Sprintf("%s/v2/email/deliverability-dashboard/test-reports/%s", cfg.BaseURL, ReportId)
		req, err := http.NewRequest("GET", url, nil)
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
		var result models.GetDeliverabilityTestReportResponse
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

func CreateGetdeliverabilitytestreportTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v2_email_deliverability-dashboard_test-reports_ReportId",
		mcp.WithDescription("Retrieve the results of a predictive inbox placement test."),
		mcp.WithString("ReportId", mcp.Required(), mcp.Description("A unique string that identifies the predictive inbox placement test.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetdeliverabilitytestreportHandler(cfg),
	}
}
