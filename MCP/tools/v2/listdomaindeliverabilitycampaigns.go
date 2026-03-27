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

func ListdomaindeliverabilitycampaignsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		SubscribedDomainVal, ok := args["SubscribedDomain"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: SubscribedDomain"), nil
		}
		SubscribedDomain, ok := SubscribedDomainVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: SubscribedDomain"), nil
		}
		queryParams := make([]string, 0)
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
		url := fmt.Sprintf("%s/v2/email/deliverability-dashboard/domains/%s/campaigns#StartDate&EndDate%s", cfg.BaseURL, SubscribedDomain, queryString)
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
		var result models.ListDomainDeliverabilityCampaignsResponse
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

func CreateListdomaindeliverabilitycampaignsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v2_email_deliverability-dashboard_domains_SubscribedDomain_campaigns#StartDate&EndDate",
		mcp.WithDescription("Retrieve deliverability data for all the campaigns that used a specific domain to send email during a specified time range. This data is available for a domain only if you enabled the Deliverability dashboard for the domain."),
		mcp.WithString("StartDate", mcp.Required(), mcp.Description("The first day that you want to obtain deliverability data for.")),
		mcp.WithString("EndDate", mcp.Required(), mcp.Description("The last day that you want to obtain deliverability data for. This value has to be less than or equal to 30 days after the value of the <code>StartDate</code> parameter.")),
		mcp.WithString("SubscribedDomain", mcp.Required(), mcp.Description("The domain to obtain deliverability data for.")),
		mcp.WithString("NextToken", mcp.Description("A token that’s returned from a previous call to the <code>ListDomainDeliverabilityCampaigns</code> operation. This token indicates the position of a campaign in the list of campaigns.")),
		mcp.WithNumber("PageSize", mcp.Description("The maximum number of results to include in response to a single call to the <code>ListDomainDeliverabilityCampaigns</code> operation. If the number of results is larger than the number that you specify in this parameter, the response includes a <code>NextToken</code> element, which you can use to obtain additional results.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    ListdomaindeliverabilitycampaignsHandler(cfg),
	}
}
