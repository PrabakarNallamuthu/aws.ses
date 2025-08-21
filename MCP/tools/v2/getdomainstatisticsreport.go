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

func GetdomainstatisticsreportHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		DomainVal, ok := args["Domain"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: Domain"), nil
		}
		Domain, ok := DomainVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: Domain"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["StartDate"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("StartDate=%v", val))
		}
		if val, ok := args["EndDate"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("EndDate=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v2/email/deliverability-dashboard/statistics-report/%s#StartDate&EndDate%s", cfg.BaseURL, Domain, queryString)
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
		var result models.GetDomainStatisticsReportResponse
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

func CreateGetdomainstatisticsreportTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v2_email_deliverability-dashboard_statistics-report_Domain#StartDate&EndDate",
		mcp.WithDescription("Retrieve inbox placement and engagement rates for the domains that you use to send email."),
		mcp.WithString("Domain", mcp.Required(), mcp.Description("The domain that you want to obtain deliverability metrics for.")),
		mcp.WithString("StartDate", mcp.Required(), mcp.Description("The first day (in Unix time) that you want to obtain domain deliverability metrics for.")),
		mcp.WithString("EndDate", mcp.Required(), mcp.Description("The last day (in Unix time) that you want to obtain domain deliverability metrics for. The <code>EndDate</code> that you specify has to be less than or equal to 30 days after the <code>StartDate</code>.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    GetdomainstatisticsreportHandler(cfg),
	}
}
