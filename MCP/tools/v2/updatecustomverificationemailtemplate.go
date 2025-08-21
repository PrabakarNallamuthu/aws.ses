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

func UpdatecustomverificationemailtemplateHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		TemplateNameVal, ok := args["TemplateName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: TemplateName"), nil
		}
		TemplateName, ok := TemplateNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: TemplateName"), nil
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
		url := fmt.Sprintf("%s/v2/email/custom-verification-email-templates/%s", cfg.BaseURL, TemplateName)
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
		var result models.UpdateCustomVerificationEmailTemplateResponse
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

func CreateUpdatecustomverificationemailtemplateTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v2_email_custom-verification-email-templates_TemplateName",
		mcp.WithDescription("<p>Updates an existing custom verification email template.</p> <p>For more information about custom verification email templates, see <a href="https://docs.aws.amazon.com/ses/latest/dg/creating-identities.html#send-email-verify-address-custom">Using custom verification email templates</a> in the <i>Amazon SES Developer Guide</i>.</p> <p>You can execute this operation no more than once per second.</p>"),
		mcp.WithString("TemplateName", mcp.Required(), mcp.Description("The name of the custom verification email template that you want to update.")),
		mcp.WithString("SuccessRedirectionURL", mcp.Required(), mcp.Description("Input parameter: The URL that the recipient of the verification email is sent to if his or her address is successfully verified.")),
		mcp.WithString("TemplateContent", mcp.Required(), mcp.Description("Input parameter: The content of the custom verification email template.")),
		mcp.WithString("TemplateSubject", mcp.Required(), mcp.Description("Input parameter: The subject line of the email.")),
		mcp.WithString("FailureRedirectionURL", mcp.Required(), mcp.Description("Input parameter: The URL that the recipient of the verification email is sent to if his or her address is not successfully verified.")),
		mcp.WithString("FromEmailAddress", mcp.Required(), mcp.Description("Input parameter: The email address that the custom verification email is sent from.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    UpdatecustomverificationemailtemplateHandler(cfg),
	}
}
