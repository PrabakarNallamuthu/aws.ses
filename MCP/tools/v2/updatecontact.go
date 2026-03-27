package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"bytes"

	"github.com/amazon-simple-email-service/mcp-server/config"
	"github.com/amazon-simple-email-service/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func UpdatecontactHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		// Create properly typed request body using the generated schema
		var requestBody map[string]interface{}
		
		// Optimized: Single marshal/unmarshal with JSON tags handling field mapping
		if argsJSON, err := json.Marshal(args); err == nil {
			if err := json.Unmarshal(argsJSON, &requestBody); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to convert arguments to request type: %v", err)), nil
			}
		} else {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
		}
		
		bodyBytes, err := json.Marshal(requestBody)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to encode request body", err), nil
		}
		url := fmt.Sprintf("%s/v2/email/contact-lists/%s/contacts/%s", cfg.BaseURL, ContactListName, EmailAddress)
		req, err := http.NewRequest("PUT", url, bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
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
		var result models.UpdateContactResponse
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

func CreateUpdatecontactTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v2_email_contact-lists_ContactListName_contacts_EmailAddress",
		mcp.WithDescription("Updates a contact's preferences for a list. It is not necessary to specify all existing topic preferences in the TopicPreferences object, just the ones that need updating."),
		mcp.WithString("ContactListName", mcp.Required(), mcp.Description("The name of the contact list.")),
		mcp.WithString("EmailAddress", mcp.Required(), mcp.Description("The contact's email address.")),
		mcp.WithString("AttributesData", mcp.Description("Input parameter: The attribute data attached to a contact.")),
		mcp.WithArray("TopicPreferences", mcp.Description("Input parameter: The contact's preference for being opted-in to or opted-out of a topic.")),
		mcp.WithBoolean("UnsubscribeAll", mcp.Description("Input parameter: A boolean value status noting if the contact is unsubscribed from all contact list topics.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    UpdatecontactHandler(cfg),
	}
}
