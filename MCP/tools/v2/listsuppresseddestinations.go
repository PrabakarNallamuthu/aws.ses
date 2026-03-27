package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/amazon-simple-email-service/mcp-server/config"
	"github.com/amazon-simple-email-service/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func ListsuppresseddestinationsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["Reason"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("Reason=%v", val))
		}
		if val, ok := args["StartDate"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("StartDate=%v", val))
		}
		if val, ok := args["EndDate"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("EndDate=%v", val))
		}
		if val, ok := args["NextToken"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("NextToken=%v", val))
		}
		if val, ok := args["PageSize"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("PageSize=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v2/email/suppression/addresses%s", cfg.BaseURL, queryString)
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
		var result models.ListSuppressedDestinationsResponse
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

func CreateListsuppresseddestinationsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v2_email_suppression_addresses",
		mcp.WithDescription("Retrieves a list of email addresses that are on the suppression list for your account."),
		mcp.WithArray("Reason", mcp.Description("The factors that caused the email address to be added to .")),
		mcp.WithString("StartDate", mcp.Description("Used to filter the list of suppressed email destinations so that it only includes addresses that were added to the list after a specific date.")),
		mcp.WithString("EndDate", mcp.Description("Used to filter the list of suppressed email destinations so that it only includes addresses that were added to the list before a specific date.")),
		mcp.WithString("NextToken", mcp.Description("A token returned from a previous call to <code>ListSuppressedDestinations</code> to indicate the position in the list of suppressed email addresses.")),
		mcp.WithNumber("PageSize", mcp.Description("The number of results to show in a single call to <code>ListSuppressedDestinations</code>. If the number of results is larger than the number you specified in this parameter, then the response includes a <code>NextToken</code> element, which you can use to obtain additional results.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    ListsuppresseddestinationsHandler(cfg),
	}
}
