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

func DeleteemailidentitypolicyHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		EmailIdentityVal, ok := args["EmailIdentity"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: EmailIdentity"), nil
		}
		EmailIdentity, ok := EmailIdentityVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: EmailIdentity"), nil
		}
		PolicyNameVal, ok := args["PolicyName"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: PolicyName"), nil
		}
		PolicyName, ok := PolicyNameVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: PolicyName"), nil
		}
		url := fmt.Sprintf("%s/v2/email/identities/%s/policies/%s", cfg.BaseURL, EmailIdentity, PolicyName)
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
		var result models.DeleteEmailIdentityPolicyResponse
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

func CreateDeleteemailidentitypolicyTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("delete_v2_email_identities_EmailIdentity_policies_PolicyName",
		mcp.WithDescription("<p>Deletes the specified sending authorization policy for the given identity (an email address or a domain). This API returns successfully even if a policy with the specified name does not exist.</p> <note> <p>This API is for the identity owner only. If you have not verified the identity, this API will return an error.</p> </note> <p>Sending authorization is a feature that enables an identity owner to authorize other senders to use its identities. For information about using sending authorization, see the <a href="https://docs.aws.amazon.com/ses/latest/DeveloperGuide/sending-authorization.html">Amazon SES Developer Guide</a>.</p> <p>You can execute this operation no more than once per second.</p>"),
		mcp.WithString("EmailIdentity", mcp.Required(), mcp.Description("The email identity.")),
		mcp.WithString("PolicyName", mcp.Required(), mcp.Description("<p>The name of the policy.</p> <p>The policy name cannot exceed 64 characters and can only include alphanumeric characters, dashes, and underscores.</p>")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    DeleteemailidentitypolicyHandler(cfg),
	}
}
