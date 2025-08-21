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

func DeletecontactHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		ContactListNameVal, ok := args["ContactListName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: ContactListName"), nil
		}
		ContactListName, ok := ContactListNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: ContactListName"), nil
		}
		EmailAddressVal, ok := args["EmailAddress"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: EmailAddress"), nil
		}
		EmailAddress, ok := EmailAddressVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: EmailAddress"), nil
		}
		url := fmt.Sprintf("%s/v2/email/contact-lists/%s/contacts/%s", cfg.BaseURL, ContactListName, EmailAddress)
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
		var result models.DeleteContactResponse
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

func CreateDeletecontactTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("delete_v2_email_contact-lists_ContactListName_contacts_EmailAddress",
		mcp.WithDescription("Removes a contact from a contact list."),
		mcp.WithString("ContactListName", mcp.Required(), mcp.Description("The name of the contact list from which the contact should be removed.")),
		mcp.WithString("EmailAddress", mcp.Required(), mcp.Description("The contact's email address.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    DeletecontactHandler(cfg),
	}
}
