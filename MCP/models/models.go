package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// DeleteCustomVerificationEmailTemplateResponse represents the DeleteCustomVerificationEmailTemplateResponse schema from the OpenAPI specification
type DeleteCustomVerificationEmailTemplateResponse struct {
}

// PutEmailIdentityDkimSigningAttributesResponse represents the PutEmailIdentityDkimSigningAttributesResponse schema from the OpenAPI specification
type PutEmailIdentityDkimSigningAttributesResponse struct {
	Dkimstatus interface{} `json:"DkimStatus,omitempty"`
	Dkimtokens interface{} `json:"DkimTokens,omitempty"`
}

// UpdateContactResponse represents the UpdateContactResponse schema from the OpenAPI specification
type UpdateContactResponse struct {
}

// DeleteEmailIdentityPolicyRequest represents the DeleteEmailIdentityPolicyRequest schema from the OpenAPI specification
type DeleteEmailIdentityPolicyRequest struct {
}

// CreateDedicatedIpPoolResponse represents the CreateDedicatedIpPoolResponse schema from the OpenAPI specification
type CreateDedicatedIpPoolResponse struct {
}

// ListImportJobsResponse represents the ListImportJobsResponse schema from the OpenAPI specification
type ListImportJobsResponse struct {
	Importjobs interface{} `json:"ImportJobs,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// GetDeliverabilityTestReportResponse represents the GetDeliverabilityTestReportResponse schema from the OpenAPI specification
type GetDeliverabilityTestReportResponse struct {
	Ispplacements interface{} `json:"IspPlacements"`
	Message interface{} `json:"Message,omitempty"`
	Overallplacement interface{} `json:"OverallPlacement"`
	Tags interface{} `json:"Tags,omitempty"`
	Deliverabilitytestreport interface{} `json:"DeliverabilityTestReport"`
}

// VolumeStatistics represents the VolumeStatistics schema from the OpenAPI specification
type VolumeStatistics struct {
	Inboxrawcount interface{} `json:"InboxRawCount,omitempty"`
	Projectedinbox interface{} `json:"ProjectedInbox,omitempty"`
	Projectedspam interface{} `json:"ProjectedSpam,omitempty"`
	Spamrawcount interface{} `json:"SpamRawCount,omitempty"`
}

// DeleteDedicatedIpPoolResponse represents the DeleteDedicatedIpPoolResponse schema from the OpenAPI specification
type DeleteDedicatedIpPoolResponse struct {
}

// CreateConfigurationSetEventDestinationResponse represents the CreateConfigurationSetEventDestinationResponse schema from the OpenAPI specification
type CreateConfigurationSetEventDestinationResponse struct {
}

// DkimSigningAttributes represents the DkimSigningAttributes schema from the OpenAPI specification
type DkimSigningAttributes struct {
	Domainsigningselector interface{} `json:"DomainSigningSelector,omitempty"`
	Nextsigningkeylength interface{} `json:"NextSigningKeyLength,omitempty"`
	Domainsigningprivatekey interface{} `json:"DomainSigningPrivateKey,omitempty"`
}

// PutConfigurationSetSuppressionOptionsRequest represents the PutConfigurationSetSuppressionOptionsRequest schema from the OpenAPI specification
type PutConfigurationSetSuppressionOptionsRequest struct {
	Suppressedreasons interface{} `json:"SuppressedReasons,omitempty"`
}

// ListContactListsResponse represents the ListContactListsResponse schema from the OpenAPI specification
type ListContactListsResponse struct {
	Contactlists interface{} `json:"ContactLists,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// DeleteContactRequest represents the DeleteContactRequest schema from the OpenAPI specification
type DeleteContactRequest struct {
}

// Tag represents the Tag schema from the OpenAPI specification
type Tag struct {
	Value interface{} `json:"Value"`
	Key interface{} `json:"Key"`
}

// EmailTemplateContent represents the EmailTemplateContent schema from the OpenAPI specification
type EmailTemplateContent struct {
	Html interface{} `json:"Html,omitempty"`
	Subject interface{} `json:"Subject,omitempty"`
	Text interface{} `json:"Text,omitempty"`
}

// UpdateEmailIdentityPolicyResponse represents the UpdateEmailIdentityPolicyResponse schema from the OpenAPI specification
type UpdateEmailIdentityPolicyResponse struct {
}

// GetDedicatedIpPoolResponse represents the GetDedicatedIpPoolResponse schema from the OpenAPI specification
type GetDedicatedIpPoolResponse struct {
	Dedicatedippool interface{} `json:"DedicatedIpPool,omitempty"`
}

// PutAccountSendingAttributesResponse represents the PutAccountSendingAttributesResponse schema from the OpenAPI specification
type PutAccountSendingAttributesResponse struct {
}

// DeleteConfigurationSetRequest represents the DeleteConfigurationSetRequest schema from the OpenAPI specification
type DeleteConfigurationSetRequest struct {
}

// VdmOptions represents the VdmOptions schema from the OpenAPI specification
type VdmOptions struct {
	Guardianoptions interface{} `json:"GuardianOptions,omitempty"`
	Dashboardoptions interface{} `json:"DashboardOptions,omitempty"`
}

// ReputationOptions represents the ReputationOptions schema from the OpenAPI specification
type ReputationOptions struct {
	Lastfreshstart interface{} `json:"LastFreshStart,omitempty"`
	Reputationmetricsenabled interface{} `json:"ReputationMetricsEnabled,omitempty"`
}

// SendBulkEmailResponse represents the SendBulkEmailResponse schema from the OpenAPI specification
type SendBulkEmailResponse struct {
	Bulkemailentryresults interface{} `json:"BulkEmailEntryResults"`
}

// DeleteEmailTemplateRequest represents the DeleteEmailTemplateRequest schema from the OpenAPI specification
type DeleteEmailTemplateRequest struct {
}

// ListImportJobsRequest represents the ListImportJobsRequest schema from the OpenAPI specification
type ListImportJobsRequest struct {
	Importdestinationtype interface{} `json:"ImportDestinationType,omitempty"`
}

// DkimAttributes represents the DkimAttributes schema from the OpenAPI specification
type DkimAttributes struct {
	Signingenabled interface{} `json:"SigningEnabled,omitempty"`
	Status interface{} `json:"Status,omitempty"`
	Tokens interface{} `json:"Tokens,omitempty"`
	Currentsigningkeylength interface{} `json:"CurrentSigningKeyLength,omitempty"`
	Lastkeygenerationtimestamp interface{} `json:"LastKeyGenerationTimestamp,omitempty"`
	Nextsigningkeylength interface{} `json:"NextSigningKeyLength,omitempty"`
	Signingattributesorigin interface{} `json:"SigningAttributesOrigin,omitempty"`
}

// PutEmailIdentityDkimAttributesResponse represents the PutEmailIdentityDkimAttributesResponse schema from the OpenAPI specification
type PutEmailIdentityDkimAttributesResponse struct {
}

// PutConfigurationSetDeliveryOptionsResponse represents the PutConfigurationSetDeliveryOptionsResponse schema from the OpenAPI specification
type PutConfigurationSetDeliveryOptionsResponse struct {
}

// KinesisFirehoseDestination represents the KinesisFirehoseDestination schema from the OpenAPI specification
type KinesisFirehoseDestination struct {
	Deliverystreamarn interface{} `json:"DeliveryStreamArn"`
	Iamrolearn interface{} `json:"IamRoleArn"`
}

// GetDedicatedIpPoolRequest represents the GetDedicatedIpPoolRequest schema from the OpenAPI specification
type GetDedicatedIpPoolRequest struct {
}

// ContactList represents the ContactList schema from the OpenAPI specification
type ContactList struct {
	Contactlistname interface{} `json:"ContactListName,omitempty"`
	Lastupdatedtimestamp interface{} `json:"LastUpdatedTimestamp,omitempty"`
}

// MessageTag represents the MessageTag schema from the OpenAPI specification
type MessageTag struct {
	Value interface{} `json:"Value"`
	Name interface{} `json:"Name"`
}

// BulkEmailEntry represents the BulkEmailEntry schema from the OpenAPI specification
type BulkEmailEntry struct {
	Destination interface{} `json:"Destination"`
	Replacementemailcontent interface{} `json:"ReplacementEmailContent,omitempty"`
	Replacementtags interface{} `json:"ReplacementTags,omitempty"`
}

// PutSuppressedDestinationResponse represents the PutSuppressedDestinationResponse schema from the OpenAPI specification
type PutSuppressedDestinationResponse struct {
}

// SendQuota represents the SendQuota schema from the OpenAPI specification
type SendQuota struct {
	Max24hoursend interface{} `json:"Max24HourSend,omitempty"`
	Maxsendrate interface{} `json:"MaxSendRate,omitempty"`
	Sentlast24hours interface{} `json:"SentLast24Hours,omitempty"`
}

// DeleteSuppressedDestinationResponse represents the DeleteSuppressedDestinationResponse schema from the OpenAPI specification
type DeleteSuppressedDestinationResponse struct {
}

// DomainDeliverabilityTrackingOption represents the DomainDeliverabilityTrackingOption schema from the OpenAPI specification
type DomainDeliverabilityTrackingOption struct {
	Inboxplacementtrackingoption interface{} `json:"InboxPlacementTrackingOption,omitempty"`
	Subscriptionstartdate interface{} `json:"SubscriptionStartDate,omitempty"`
	Domain interface{} `json:"Domain,omitempty"`
}

// PutAccountDedicatedIpWarmupAttributesResponse represents the PutAccountDedicatedIpWarmupAttributesResponse schema from the OpenAPI specification
type PutAccountDedicatedIpWarmupAttributesResponse struct {
}

// RawMessage represents the RawMessage schema from the OpenAPI specification
type RawMessage struct {
	Data interface{} `json:"Data"`
}

// CreateConfigurationSetRequest represents the CreateConfigurationSetRequest schema from the OpenAPI specification
type CreateConfigurationSetRequest struct {
	Reputationoptions interface{} `json:"ReputationOptions,omitempty"`
	Sendingoptions interface{} `json:"SendingOptions,omitempty"`
	Suppressionoptions SuppressionOptions `json:"SuppressionOptions,omitempty"` // An object that contains information about the suppression list preferences for your account.
	Tags interface{} `json:"Tags,omitempty"`
	Trackingoptions interface{} `json:"TrackingOptions,omitempty"`
	Vdmoptions interface{} `json:"VdmOptions,omitempty"`
	Configurationsetname interface{} `json:"ConfigurationSetName"`
	Deliveryoptions interface{} `json:"DeliveryOptions,omitempty"`
}

// DashboardAttributes represents the DashboardAttributes schema from the OpenAPI specification
type DashboardAttributes struct {
	Engagementmetrics interface{} `json:"EngagementMetrics,omitempty"`
}

// CreateConfigurationSetResponse represents the CreateConfigurationSetResponse schema from the OpenAPI specification
type CreateConfigurationSetResponse struct {
}

// PutAccountSuppressionAttributesRequest represents the PutAccountSuppressionAttributesRequest schema from the OpenAPI specification
type PutAccountSuppressionAttributesRequest struct {
	Suppressedreasons interface{} `json:"SuppressedReasons,omitempty"`
}

// ListRecommendationsRequest represents the ListRecommendationsRequest schema from the OpenAPI specification
type ListRecommendationsRequest struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Pagesize interface{} `json:"PageSize,omitempty"`
	Filter interface{} `json:"Filter,omitempty"`
}

// PutDedicatedIpInPoolRequest represents the PutDedicatedIpInPoolRequest schema from the OpenAPI specification
type PutDedicatedIpInPoolRequest struct {
	Destinationpoolname interface{} `json:"DestinationPoolName"`
}

// Template represents the Template schema from the OpenAPI specification
type Template struct {
	Templatearn interface{} `json:"TemplateArn,omitempty"`
	Templatedata interface{} `json:"TemplateData,omitempty"`
	Templatename interface{} `json:"TemplateName,omitempty"`
}

// SuppressedDestination represents the SuppressedDestination schema from the OpenAPI specification
type SuppressedDestination struct {
	Reason interface{} `json:"Reason"`
	Attributes interface{} `json:"Attributes,omitempty"`
	Emailaddress interface{} `json:"EmailAddress"`
	Lastupdatetime interface{} `json:"LastUpdateTime"`
}

// GetSuppressedDestinationResponse represents the GetSuppressedDestinationResponse schema from the OpenAPI specification
type GetSuppressedDestinationResponse struct {
	Suppresseddestination interface{} `json:"SuppressedDestination"`
}

// PutAccountVdmAttributesRequest represents the PutAccountVdmAttributesRequest schema from the OpenAPI specification
type PutAccountVdmAttributesRequest struct {
	Vdmattributes interface{} `json:"VdmAttributes"`
}

// PutConfigurationSetSuppressionOptionsResponse represents the PutConfigurationSetSuppressionOptionsResponse schema from the OpenAPI specification
type PutConfigurationSetSuppressionOptionsResponse struct {
}

// PutConfigurationSetSendingOptionsRequest represents the PutConfigurationSetSendingOptionsRequest schema from the OpenAPI specification
type PutConfigurationSetSendingOptionsRequest struct {
	Sendingenabled interface{} `json:"SendingEnabled,omitempty"`
}

// PutEmailIdentityDkimSigningAttributesRequest represents the PutEmailIdentityDkimSigningAttributesRequest schema from the OpenAPI specification
type PutEmailIdentityDkimSigningAttributesRequest struct {
	Signingattributes interface{} `json:"SigningAttributes,omitempty"`
	Signingattributesorigin interface{} `json:"SigningAttributesOrigin"`
}

// ListEmailTemplatesResponse represents the ListEmailTemplatesResponse schema from the OpenAPI specification
type ListEmailTemplatesResponse struct {
	Templatesmetadata interface{} `json:"TemplatesMetadata,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// MailFromAttributes represents the MailFromAttributes schema from the OpenAPI specification
type MailFromAttributes struct {
	Mailfromdomain interface{} `json:"MailFromDomain"`
	Mailfromdomainstatus interface{} `json:"MailFromDomainStatus"`
	Behavioronmxfailure interface{} `json:"BehaviorOnMxFailure"`
}

// DeleteEmailIdentityResponse represents the DeleteEmailIdentityResponse schema from the OpenAPI specification
type DeleteEmailIdentityResponse struct {
}

// DeleteConfigurationSetEventDestinationRequest represents the DeleteConfigurationSetEventDestinationRequest schema from the OpenAPI specification
type DeleteConfigurationSetEventDestinationRequest struct {
}

// ListDeliverabilityTestReportsResponse represents the ListDeliverabilityTestReportsResponse schema from the OpenAPI specification
type ListDeliverabilityTestReportsResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Deliverabilitytestreports interface{} `json:"DeliverabilityTestReports"`
}

// DeleteConfigurationSetResponse represents the DeleteConfigurationSetResponse schema from the OpenAPI specification
type DeleteConfigurationSetResponse struct {
}

// PutAccountDedicatedIpWarmupAttributesRequest represents the PutAccountDedicatedIpWarmupAttributesRequest schema from the OpenAPI specification
type PutAccountDedicatedIpWarmupAttributesRequest struct {
	Autowarmupenabled interface{} `json:"AutoWarmupEnabled,omitempty"`
}

// PutAccountDetailsRequest represents the PutAccountDetailsRequest schema from the OpenAPI specification
type PutAccountDetailsRequest struct {
	Additionalcontactemailaddresses interface{} `json:"AdditionalContactEmailAddresses,omitempty"`
	Contactlanguage interface{} `json:"ContactLanguage,omitempty"`
	Mailtype interface{} `json:"MailType"`
	Productionaccessenabled interface{} `json:"ProductionAccessEnabled,omitempty"`
	Usecasedescription interface{} `json:"UseCaseDescription"`
	Websiteurl interface{} `json:"WebsiteURL"`
}

// Contact represents the Contact schema from the OpenAPI specification
type Contact struct {
	Topicpreferences interface{} `json:"TopicPreferences,omitempty"`
	Unsubscribeall interface{} `json:"UnsubscribeAll,omitempty"`
	Emailaddress interface{} `json:"EmailAddress,omitempty"`
	Lastupdatedtimestamp interface{} `json:"LastUpdatedTimestamp,omitempty"`
	Topicdefaultpreferences interface{} `json:"TopicDefaultPreferences,omitempty"`
}

// SnsDestination represents the SnsDestination schema from the OpenAPI specification
type SnsDestination struct {
	Topicarn interface{} `json:"TopicArn"`
}

// Topic represents the Topic schema from the OpenAPI specification
type Topic struct {
	Defaultsubscriptionstatus interface{} `json:"DefaultSubscriptionStatus"`
	Description interface{} `json:"Description,omitempty"`
	Displayname interface{} `json:"DisplayName"`
	Topicname interface{} `json:"TopicName"`
}

// ListEmailTemplatesRequest represents the ListEmailTemplatesRequest schema from the OpenAPI specification
type ListEmailTemplatesRequest struct {
}

// BulkEmailEntryResult represents the BulkEmailEntryResult schema from the OpenAPI specification
type BulkEmailEntryResult struct {
	ErrorField interface{} `json:"Error,omitempty"`
	Messageid interface{} `json:"MessageId,omitempty"`
	Status interface{} `json:"Status,omitempty"`
}

// GetEmailIdentityPoliciesRequest represents the GetEmailIdentityPoliciesRequest schema from the OpenAPI specification
type GetEmailIdentityPoliciesRequest struct {
}

// ImportJobSummary represents the ImportJobSummary schema from the OpenAPI specification
type ImportJobSummary struct {
	Failedrecordscount interface{} `json:"FailedRecordsCount,omitempty"`
	Importdestination ImportDestination `json:"ImportDestination,omitempty"` // An object that contains details about the resource destination the import job is going to target.
	Jobid string `json:"JobId,omitempty"` // A string that represents the import job ID.
	Jobstatus string `json:"JobStatus,omitempty"` // The status of the import job.
	Processedrecordscount interface{} `json:"ProcessedRecordsCount,omitempty"`
	Createdtimestamp interface{} `json:"CreatedTimestamp,omitempty"`
}

// ReplacementTemplate represents the ReplacementTemplate schema from the OpenAPI specification
type ReplacementTemplate struct {
	Replacementtemplatedata interface{} `json:"ReplacementTemplateData,omitempty"`
}

// GetDomainStatisticsReportRequest represents the GetDomainStatisticsReportRequest schema from the OpenAPI specification
type GetDomainStatisticsReportRequest struct {
}

// CreateDedicatedIpPoolRequest represents the CreateDedicatedIpPoolRequest schema from the OpenAPI specification
type CreateDedicatedIpPoolRequest struct {
	Scalingmode interface{} `json:"ScalingMode,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Poolname interface{} `json:"PoolName"`
}

// GetImportJobResponse represents the GetImportJobResponse schema from the OpenAPI specification
type GetImportJobResponse struct {
	Jobstatus interface{} `json:"JobStatus,omitempty"`
	Createdtimestamp interface{} `json:"CreatedTimestamp,omitempty"`
	Importdestination interface{} `json:"ImportDestination,omitempty"`
	Failureinfo interface{} `json:"FailureInfo,omitempty"`
	Jobid interface{} `json:"JobId,omitempty"`
	Importdatasource interface{} `json:"ImportDataSource,omitempty"`
	Processedrecordscount interface{} `json:"ProcessedRecordsCount,omitempty"`
	Completedtimestamp interface{} `json:"CompletedTimestamp,omitempty"`
	Failedrecordscount interface{} `json:"FailedRecordsCount,omitempty"`
}

// UpdateCustomVerificationEmailTemplateRequest represents the UpdateCustomVerificationEmailTemplateRequest schema from the OpenAPI specification
type UpdateCustomVerificationEmailTemplateRequest struct {
	Successredirectionurl interface{} `json:"SuccessRedirectionURL"`
	Templatecontent interface{} `json:"TemplateContent"`
	Templatesubject interface{} `json:"TemplateSubject"`
	Failureredirectionurl interface{} `json:"FailureRedirectionURL"`
	Fromemailaddress interface{} `json:"FromEmailAddress"`
}

// SendBulkEmailRequest represents the SendBulkEmailRequest schema from the OpenAPI specification
type SendBulkEmailRequest struct {
	Bulkemailentries interface{} `json:"BulkEmailEntries"`
	Configurationsetname interface{} `json:"ConfigurationSetName,omitempty"`
	Defaultemailtags interface{} `json:"DefaultEmailTags,omitempty"`
	Feedbackforwardingemailaddressidentityarn interface{} `json:"FeedbackForwardingEmailAddressIdentityArn,omitempty"`
	Fromemailaddressidentityarn interface{} `json:"FromEmailAddressIdentityArn,omitempty"`
	Replytoaddresses interface{} `json:"ReplyToAddresses,omitempty"`
	Feedbackforwardingemailaddress interface{} `json:"FeedbackForwardingEmailAddress,omitempty"`
	Fromemailaddress interface{} `json:"FromEmailAddress,omitempty"`
	Defaultcontent interface{} `json:"DefaultContent"`
}

// DashboardOptions represents the DashboardOptions schema from the OpenAPI specification
type DashboardOptions struct {
	Engagementmetrics interface{} `json:"EngagementMetrics,omitempty"`
}

// TrackingOptions represents the TrackingOptions schema from the OpenAPI specification
type TrackingOptions struct {
	Customredirectdomain interface{} `json:"CustomRedirectDomain"`
}

// PlacementStatistics represents the PlacementStatistics schema from the OpenAPI specification
type PlacementStatistics struct {
	Spampercentage interface{} `json:"SpamPercentage,omitempty"`
	Spfpercentage interface{} `json:"SpfPercentage,omitempty"`
	Dkimpercentage interface{} `json:"DkimPercentage,omitempty"`
	Inboxpercentage interface{} `json:"InboxPercentage,omitempty"`
	Missingpercentage interface{} `json:"MissingPercentage,omitempty"`
}

// GetImportJobRequest represents the GetImportJobRequest schema from the OpenAPI specification
type GetImportJobRequest struct {
}

// BatchGetMetricDataResponse represents the BatchGetMetricDataResponse schema from the OpenAPI specification
type BatchGetMetricDataResponse struct {
	Results interface{} `json:"Results,omitempty"`
	Errors interface{} `json:"Errors,omitempty"`
}

// PutConfigurationSetTrackingOptionsRequest represents the PutConfigurationSetTrackingOptionsRequest schema from the OpenAPI specification
type PutConfigurationSetTrackingOptionsRequest struct {
	Customredirectdomain interface{} `json:"CustomRedirectDomain,omitempty"`
}

// TestRenderEmailTemplateRequest represents the TestRenderEmailTemplateRequest schema from the OpenAPI specification
type TestRenderEmailTemplateRequest struct {
	Templatedata interface{} `json:"TemplateData"`
}

// PutEmailIdentityConfigurationSetAttributesResponse represents the PutEmailIdentityConfigurationSetAttributesResponse schema from the OpenAPI specification
type PutEmailIdentityConfigurationSetAttributesResponse struct {
}

// BatchGetMetricDataQuery represents the BatchGetMetricDataQuery schema from the OpenAPI specification
type BatchGetMetricDataQuery struct {
	Enddate interface{} `json:"EndDate"`
	Id interface{} `json:"Id"`
	Metric interface{} `json:"Metric"`
	Namespace interface{} `json:"Namespace"`
	Startdate interface{} `json:"StartDate"`
	Dimensions interface{} `json:"Dimensions,omitempty"`
}

// UntagResourceResponse represents the UntagResourceResponse schema from the OpenAPI specification
type UntagResourceResponse struct {
}

// DeliveryOptions represents the DeliveryOptions schema from the OpenAPI specification
type DeliveryOptions struct {
	Tlspolicy interface{} `json:"TlsPolicy,omitempty"`
	Sendingpoolname interface{} `json:"SendingPoolName,omitempty"`
}

// GetAccountRequest represents the GetAccountRequest schema from the OpenAPI specification
type GetAccountRequest struct {
}

// PutEmailIdentityFeedbackAttributesResponse represents the PutEmailIdentityFeedbackAttributesResponse schema from the OpenAPI specification
type PutEmailIdentityFeedbackAttributesResponse struct {
}

// Dimensions represents the Dimensions schema from the OpenAPI specification
type Dimensions struct {
}

// PutConfigurationSetDeliveryOptionsRequest represents the PutConfigurationSetDeliveryOptionsRequest schema from the OpenAPI specification
type PutConfigurationSetDeliveryOptionsRequest struct {
	Sendingpoolname interface{} `json:"SendingPoolName,omitempty"`
	Tlspolicy interface{} `json:"TlsPolicy,omitempty"`
}

// CreateContactListRequest represents the CreateContactListRequest schema from the OpenAPI specification
type CreateContactListRequest struct {
	Description interface{} `json:"Description,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Topics interface{} `json:"Topics,omitempty"`
	Contactlistname interface{} `json:"ContactListName"`
}

// CustomVerificationEmailTemplateMetadata represents the CustomVerificationEmailTemplateMetadata schema from the OpenAPI specification
type CustomVerificationEmailTemplateMetadata struct {
	Templatename interface{} `json:"TemplateName,omitempty"`
	Templatesubject interface{} `json:"TemplateSubject,omitempty"`
	Failureredirectionurl interface{} `json:"FailureRedirectionURL,omitempty"`
	Fromemailaddress interface{} `json:"FromEmailAddress,omitempty"`
	Successredirectionurl interface{} `json:"SuccessRedirectionURL,omitempty"`
}

// EmailTemplateMetadata represents the EmailTemplateMetadata schema from the OpenAPI specification
type EmailTemplateMetadata struct {
	Createdtimestamp interface{} `json:"CreatedTimestamp,omitempty"`
	Templatename interface{} `json:"TemplateName,omitempty"`
}

// ListCustomVerificationEmailTemplatesResponse represents the ListCustomVerificationEmailTemplatesResponse schema from the OpenAPI specification
type ListCustomVerificationEmailTemplatesResponse struct {
	Customverificationemailtemplates interface{} `json:"CustomVerificationEmailTemplates,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// UpdateConfigurationSetEventDestinationResponse represents the UpdateConfigurationSetEventDestinationResponse schema from the OpenAPI specification
type UpdateConfigurationSetEventDestinationResponse struct {
}

// ImportDestination represents the ImportDestination schema from the OpenAPI specification
type ImportDestination struct {
	Suppressionlistdestination interface{} `json:"SuppressionListDestination,omitempty"`
	Contactlistdestination interface{} `json:"ContactListDestination,omitempty"`
}

// GetEmailIdentityResponse represents the GetEmailIdentityResponse schema from the OpenAPI specification
type GetEmailIdentityResponse struct {
	Identitytype interface{} `json:"IdentityType,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Feedbackforwardingstatus interface{} `json:"FeedbackForwardingStatus,omitempty"`
	Policies interface{} `json:"Policies,omitempty"`
	Dkimattributes interface{} `json:"DkimAttributes,omitempty"`
	Verificationstatus interface{} `json:"VerificationStatus,omitempty"`
	Verifiedforsendingstatus interface{} `json:"VerifiedForSendingStatus,omitempty"`
	Mailfromattributes interface{} `json:"MailFromAttributes,omitempty"`
	Configurationsetname interface{} `json:"ConfigurationSetName,omitempty"`
}

// IspPlacement represents the IspPlacement schema from the OpenAPI specification
type IspPlacement struct {
	Placementstatistics interface{} `json:"PlacementStatistics,omitempty"`
	Ispname interface{} `json:"IspName,omitempty"`
}

// ListTagsForResourceResponse represents the ListTagsForResourceResponse schema from the OpenAPI specification
type ListTagsForResourceResponse struct {
	Tags interface{} `json:"Tags"`
}

// MetricDataError represents the MetricDataError schema from the OpenAPI specification
type MetricDataError struct {
	Message interface{} `json:"Message,omitempty"`
	Code interface{} `json:"Code,omitempty"`
	Id interface{} `json:"Id,omitempty"`
}

// TagResourceResponse represents the TagResourceResponse schema from the OpenAPI specification
type TagResourceResponse struct {
}

// PutDeliverabilityDashboardOptionResponse represents the PutDeliverabilityDashboardOptionResponse schema from the OpenAPI specification
type PutDeliverabilityDashboardOptionResponse struct {
}

// GetDedicatedIpsResponse represents the GetDedicatedIpsResponse schema from the OpenAPI specification
type GetDedicatedIpsResponse struct {
	Dedicatedips interface{} `json:"DedicatedIps,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// GetConfigurationSetRequest represents the GetConfigurationSetRequest schema from the OpenAPI specification
type GetConfigurationSetRequest struct {
}

// GetDedicatedIpResponse represents the GetDedicatedIpResponse schema from the OpenAPI specification
type GetDedicatedIpResponse struct {
	Dedicatedip interface{} `json:"DedicatedIp,omitempty"`
}

// ListRecommendationsFilter represents the ListRecommendationsFilter schema from the OpenAPI specification
type ListRecommendationsFilter struct {
}

// ListContactListsRequest represents the ListContactListsRequest schema from the OpenAPI specification
type ListContactListsRequest struct {
}

// PutAccountDetailsResponse represents the PutAccountDetailsResponse schema from the OpenAPI specification
type PutAccountDetailsResponse struct {
}

// SuppressedDestinationAttributes represents the SuppressedDestinationAttributes schema from the OpenAPI specification
type SuppressedDestinationAttributes struct {
	Feedbackid interface{} `json:"FeedbackId,omitempty"`
	Messageid interface{} `json:"MessageId,omitempty"`
}

// CreateEmailIdentityPolicyRequest represents the CreateEmailIdentityPolicyRequest schema from the OpenAPI specification
type CreateEmailIdentityPolicyRequest struct {
	Policy interface{} `json:"Policy"`
}

// GetContactListRequest represents the GetContactListRequest schema from the OpenAPI specification
type GetContactListRequest struct {
}

// TestRenderEmailTemplateResponse represents the TestRenderEmailTemplateResponse schema from the OpenAPI specification
type TestRenderEmailTemplateResponse struct {
	Renderedtemplate interface{} `json:"RenderedTemplate"`
}

// SendEmailResponse represents the SendEmailResponse schema from the OpenAPI specification
type SendEmailResponse struct {
	Messageid interface{} `json:"MessageId,omitempty"`
}

// UpdateContactListRequest represents the UpdateContactListRequest schema from the OpenAPI specification
type UpdateContactListRequest struct {
	Description interface{} `json:"Description,omitempty"`
	Topics interface{} `json:"Topics,omitempty"`
}

// InboxPlacementTrackingOption represents the InboxPlacementTrackingOption schema from the OpenAPI specification
type InboxPlacementTrackingOption struct {
	Global interface{} `json:"Global,omitempty"`
	Trackedisps interface{} `json:"TrackedIsps,omitempty"`
}

// ContactListDestination represents the ContactListDestination schema from the OpenAPI specification
type ContactListDestination struct {
	Contactlistimportaction interface{} `json:"ContactListImportAction"`
	Contactlistname interface{} `json:"ContactListName"`
}

// CreateImportJobResponse represents the CreateImportJobResponse schema from the OpenAPI specification
type CreateImportJobResponse struct {
	Jobid interface{} `json:"JobId,omitempty"`
}

// PutEmailIdentityFeedbackAttributesRequest represents the PutEmailIdentityFeedbackAttributesRequest schema from the OpenAPI specification
type PutEmailIdentityFeedbackAttributesRequest struct {
	Emailforwardingenabled interface{} `json:"EmailForwardingEnabled,omitempty"`
}

// ListConfigurationSetsRequest represents the ListConfigurationSetsRequest schema from the OpenAPI specification
type ListConfigurationSetsRequest struct {
}

// SuppressedDestinationSummary represents the SuppressedDestinationSummary schema from the OpenAPI specification
type SuppressedDestinationSummary struct {
	Emailaddress interface{} `json:"EmailAddress"`
	Lastupdatetime interface{} `json:"LastUpdateTime"`
	Reason interface{} `json:"Reason"`
}

// BlacklistEntry represents the BlacklistEntry schema from the OpenAPI specification
type BlacklistEntry struct {
	Rblname interface{} `json:"RblName,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Listingtime interface{} `json:"ListingTime,omitempty"`
}

// Recommendation represents the Recommendation schema from the OpenAPI specification
type Recommendation struct {
	Resourcearn interface{} `json:"ResourceArn,omitempty"`
	Status interface{} `json:"Status,omitempty"`
	TypeField interface{} `json:"Type,omitempty"`
	Createdtimestamp interface{} `json:"CreatedTimestamp,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Impact interface{} `json:"Impact,omitempty"`
	Lastupdatedtimestamp interface{} `json:"LastUpdatedTimestamp,omitempty"`
}

// PutDedicatedIpPoolScalingAttributesRequest represents the PutDedicatedIpPoolScalingAttributesRequest schema from the OpenAPI specification
type PutDedicatedIpPoolScalingAttributesRequest struct {
	Scalingmode interface{} `json:"ScalingMode"`
}

// GetCustomVerificationEmailTemplateResponse represents the GetCustomVerificationEmailTemplateResponse schema from the OpenAPI specification
type GetCustomVerificationEmailTemplateResponse struct {
	Successredirectionurl interface{} `json:"SuccessRedirectionURL,omitempty"`
	Templatecontent interface{} `json:"TemplateContent,omitempty"`
	Templatename interface{} `json:"TemplateName,omitempty"`
	Templatesubject interface{} `json:"TemplateSubject,omitempty"`
	Failureredirectionurl interface{} `json:"FailureRedirectionURL,omitempty"`
	Fromemailaddress interface{} `json:"FromEmailAddress,omitempty"`
}

// BatchGetMetricDataRequest represents the BatchGetMetricDataRequest schema from the OpenAPI specification
type BatchGetMetricDataRequest struct {
	Queries interface{} `json:"Queries"`
}

// DeliverabilityTestReport represents the DeliverabilityTestReport schema from the OpenAPI specification
type DeliverabilityTestReport struct {
	Reportid interface{} `json:"ReportId,omitempty"`
	Reportname interface{} `json:"ReportName,omitempty"`
	Subject interface{} `json:"Subject,omitempty"`
	Createdate interface{} `json:"CreateDate,omitempty"`
	Deliverabilityteststatus interface{} `json:"DeliverabilityTestStatus,omitempty"`
	Fromemailaddress interface{} `json:"FromEmailAddress,omitempty"`
}

// ListEmailIdentitiesResponse represents the ListEmailIdentitiesResponse schema from the OpenAPI specification
type ListEmailIdentitiesResponse struct {
	Emailidentities interface{} `json:"EmailIdentities,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// UpdateEmailTemplateResponse represents the UpdateEmailTemplateResponse schema from the OpenAPI specification
type UpdateEmailTemplateResponse struct {
}

// BlacklistReport represents the BlacklistReport schema from the OpenAPI specification
type BlacklistReport struct {
}

// UpdateCustomVerificationEmailTemplateResponse represents the UpdateCustomVerificationEmailTemplateResponse schema from the OpenAPI specification
type UpdateCustomVerificationEmailTemplateResponse struct {
}

// PutDedicatedIpInPoolResponse represents the PutDedicatedIpInPoolResponse schema from the OpenAPI specification
type PutDedicatedIpInPoolResponse struct {
}

// DeleteEmailIdentityPolicyResponse represents the DeleteEmailIdentityPolicyResponse schema from the OpenAPI specification
type DeleteEmailIdentityPolicyResponse struct {
}

// CreateImportJobRequest represents the CreateImportJobRequest schema from the OpenAPI specification
type CreateImportJobRequest struct {
	Importdatasource interface{} `json:"ImportDataSource"`
	Importdestination interface{} `json:"ImportDestination"`
}

// GetEmailIdentityPoliciesResponse represents the GetEmailIdentityPoliciesResponse schema from the OpenAPI specification
type GetEmailIdentityPoliciesResponse struct {
	Policies interface{} `json:"Policies,omitempty"`
}

// DeleteContactListResponse represents the DeleteContactListResponse schema from the OpenAPI specification
type DeleteContactListResponse struct {
}

// DedicatedIp represents the DedicatedIp schema from the OpenAPI specification
type DedicatedIp struct {
	Warmuppercentage interface{} `json:"WarmupPercentage"`
	Warmupstatus interface{} `json:"WarmupStatus"`
	Ip interface{} `json:"Ip"`
	Poolname interface{} `json:"PoolName,omitempty"`
}

// PutEmailIdentityMailFromAttributesResponse represents the PutEmailIdentityMailFromAttributesResponse schema from the OpenAPI specification
type PutEmailIdentityMailFromAttributesResponse struct {
}

// PutConfigurationSetVdmOptionsRequest represents the PutConfigurationSetVdmOptionsRequest schema from the OpenAPI specification
type PutConfigurationSetVdmOptionsRequest struct {
	Vdmoptions interface{} `json:"VdmOptions,omitempty"`
}

// PutConfigurationSetTrackingOptionsResponse represents the PutConfigurationSetTrackingOptionsResponse schema from the OpenAPI specification
type PutConfigurationSetTrackingOptionsResponse struct {
}

// ImportDataSource represents the ImportDataSource schema from the OpenAPI specification
type ImportDataSource struct {
	Dataformat interface{} `json:"DataFormat"`
	S3url interface{} `json:"S3Url"`
}

// ListSuppressedDestinationsRequest represents the ListSuppressedDestinationsRequest schema from the OpenAPI specification
type ListSuppressedDestinationsRequest struct {
}

// SuppressionOptions represents the SuppressionOptions schema from the OpenAPI specification
type SuppressionOptions struct {
	Suppressedreasons interface{} `json:"SuppressedReasons,omitempty"`
}

// PutSuppressedDestinationRequest represents the PutSuppressedDestinationRequest schema from the OpenAPI specification
type PutSuppressedDestinationRequest struct {
	Reason interface{} `json:"Reason"`
	Emailaddress interface{} `json:"EmailAddress"`
}

// ListDedicatedIpPoolsRequest represents the ListDedicatedIpPoolsRequest schema from the OpenAPI specification
type ListDedicatedIpPoolsRequest struct {
}

// GetEmailIdentityRequest represents the GetEmailIdentityRequest schema from the OpenAPI specification
type GetEmailIdentityRequest struct {
}

// GetDeliverabilityDashboardOptionsRequest represents the GetDeliverabilityDashboardOptionsRequest schema from the OpenAPI specification
type GetDeliverabilityDashboardOptionsRequest struct {
}

// GetBlacklistReportsRequest represents the GetBlacklistReportsRequest schema from the OpenAPI specification
type GetBlacklistReportsRequest struct {
}

// CreateEmailIdentityResponse represents the CreateEmailIdentityResponse schema from the OpenAPI specification
type CreateEmailIdentityResponse struct {
	Dkimattributes interface{} `json:"DkimAttributes,omitempty"`
	Identitytype interface{} `json:"IdentityType,omitempty"`
	Verifiedforsendingstatus interface{} `json:"VerifiedForSendingStatus,omitempty"`
}

// CreateDeliverabilityTestReportResponse represents the CreateDeliverabilityTestReportResponse schema from the OpenAPI specification
type CreateDeliverabilityTestReportResponse struct {
	Deliverabilityteststatus interface{} `json:"DeliverabilityTestStatus"`
	Reportid interface{} `json:"ReportId"`
}

// FailureInfo represents the FailureInfo schema from the OpenAPI specification
type FailureInfo struct {
	Errormessage interface{} `json:"ErrorMessage,omitempty"`
	Failedrecordss3url interface{} `json:"FailedRecordsS3Url,omitempty"`
}

// ListEmailIdentitiesRequest represents the ListEmailIdentitiesRequest schema from the OpenAPI specification
type ListEmailIdentitiesRequest struct {
}

// GetDedicatedIpRequest represents the GetDedicatedIpRequest schema from the OpenAPI specification
type GetDedicatedIpRequest struct {
}

// PutDedicatedIpWarmupAttributesRequest represents the PutDedicatedIpWarmupAttributesRequest schema from the OpenAPI specification
type PutDedicatedIpWarmupAttributesRequest struct {
	Warmuppercentage interface{} `json:"WarmupPercentage"`
}

// SendCustomVerificationEmailResponse represents the SendCustomVerificationEmailResponse schema from the OpenAPI specification
type SendCustomVerificationEmailResponse struct {
	Messageid interface{} `json:"MessageId,omitempty"`
}

// DomainIspPlacement represents the DomainIspPlacement schema from the OpenAPI specification
type DomainIspPlacement struct {
	Spamrawcount interface{} `json:"SpamRawCount,omitempty"`
	Inboxpercentage interface{} `json:"InboxPercentage,omitempty"`
	Inboxrawcount interface{} `json:"InboxRawCount,omitempty"`
	Ispname interface{} `json:"IspName,omitempty"`
	Spampercentage interface{} `json:"SpamPercentage,omitempty"`
}

// ListContactsFilter represents the ListContactsFilter schema from the OpenAPI specification
type ListContactsFilter struct {
	Topicfilter interface{} `json:"TopicFilter,omitempty"`
	Filteredstatus interface{} `json:"FilteredStatus,omitempty"`
}

// GetDomainStatisticsReportResponse represents the GetDomainStatisticsReportResponse schema from the OpenAPI specification
type GetDomainStatisticsReportResponse struct {
	Dailyvolumes interface{} `json:"DailyVolumes"`
	Overallvolume interface{} `json:"OverallVolume"`
}

// UpdateEmailTemplateRequest represents the UpdateEmailTemplateRequest schema from the OpenAPI specification
type UpdateEmailTemplateRequest struct {
	Templatecontent interface{} `json:"TemplateContent"`
}

// BulkEmailContent represents the BulkEmailContent schema from the OpenAPI specification
type BulkEmailContent struct {
	Template interface{} `json:"Template,omitempty"`
}

// GetEmailTemplateResponse represents the GetEmailTemplateResponse schema from the OpenAPI specification
type GetEmailTemplateResponse struct {
	Templatecontent interface{} `json:"TemplateContent"`
	Templatename interface{} `json:"TemplateName"`
}

// PutConfigurationSetSendingOptionsResponse represents the PutConfigurationSetSendingOptionsResponse schema from the OpenAPI specification
type PutConfigurationSetSendingOptionsResponse struct {
}

// CreateContactResponse represents the CreateContactResponse schema from the OpenAPI specification
type CreateContactResponse struct {
}

// GetConfigurationSetEventDestinationsResponse represents the GetConfigurationSetEventDestinationsResponse schema from the OpenAPI specification
type GetConfigurationSetEventDestinationsResponse struct {
	Eventdestinations interface{} `json:"EventDestinations,omitempty"`
}

// TagResourceRequest represents the TagResourceRequest schema from the OpenAPI specification
type TagResourceRequest struct {
	Resourcearn interface{} `json:"ResourceArn"`
	Tags interface{} `json:"Tags"`
}

// ListConfigurationSetsResponse represents the ListConfigurationSetsResponse schema from the OpenAPI specification
type ListConfigurationSetsResponse struct {
	Configurationsets interface{} `json:"ConfigurationSets,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// CreateEmailTemplateResponse represents the CreateEmailTemplateResponse schema from the OpenAPI specification
type CreateEmailTemplateResponse struct {
}

// PutAccountSuppressionAttributesResponse represents the PutAccountSuppressionAttributesResponse schema from the OpenAPI specification
type PutAccountSuppressionAttributesResponse struct {
}

// PutConfigurationSetReputationOptionsResponse represents the PutConfigurationSetReputationOptionsResponse schema from the OpenAPI specification
type PutConfigurationSetReputationOptionsResponse struct {
}

// DedicatedIpPool represents the DedicatedIpPool schema from the OpenAPI specification
type DedicatedIpPool struct {
	Scalingmode interface{} `json:"ScalingMode"`
	Poolname interface{} `json:"PoolName"`
}

// DeleteContactListRequest represents the DeleteContactListRequest schema from the OpenAPI specification
type DeleteContactListRequest struct {
}

// GetConfigurationSetResponse represents the GetConfigurationSetResponse schema from the OpenAPI specification
type GetConfigurationSetResponse struct {
	Tags interface{} `json:"Tags,omitempty"`
	Trackingoptions interface{} `json:"TrackingOptions,omitempty"`
	Vdmoptions interface{} `json:"VdmOptions,omitempty"`
	Configurationsetname interface{} `json:"ConfigurationSetName,omitempty"`
	Deliveryoptions interface{} `json:"DeliveryOptions,omitempty"`
	Reputationoptions interface{} `json:"ReputationOptions,omitempty"`
	Sendingoptions interface{} `json:"SendingOptions,omitempty"`
	Suppressionoptions interface{} `json:"SuppressionOptions,omitempty"`
}

// PutAccountVdmAttributesResponse represents the PutAccountVdmAttributesResponse schema from the OpenAPI specification
type PutAccountVdmAttributesResponse struct {
}

// Body represents the Body schema from the OpenAPI specification
type Body struct {
	Html interface{} `json:"Html,omitempty"`
	Text interface{} `json:"Text,omitempty"`
}

// SuppressionListDestination represents the SuppressionListDestination schema from the OpenAPI specification
type SuppressionListDestination struct {
	Suppressionlistimportaction interface{} `json:"SuppressionListImportAction"`
}

// ReviewDetails represents the ReviewDetails schema from the OpenAPI specification
type ReviewDetails struct {
	Caseid interface{} `json:"CaseId,omitempty"`
	Status interface{} `json:"Status,omitempty"`
}

// TopicFilter represents the TopicFilter schema from the OpenAPI specification
type TopicFilter struct {
	Topicname interface{} `json:"TopicName,omitempty"`
	Usedefaultifpreferenceunavailable interface{} `json:"UseDefaultIfPreferenceUnavailable,omitempty"`
}

// UpdateContactListResponse represents the UpdateContactListResponse schema from the OpenAPI specification
type UpdateContactListResponse struct {
}

// EventDestinationDefinition represents the EventDestinationDefinition schema from the OpenAPI specification
type EventDestinationDefinition struct {
	Cloudwatchdestination interface{} `json:"CloudWatchDestination,omitempty"`
	Enabled interface{} `json:"Enabled,omitempty"`
	Kinesisfirehosedestination interface{} `json:"KinesisFirehoseDestination,omitempty"`
	Matchingeventtypes interface{} `json:"MatchingEventTypes,omitempty"`
	Pinpointdestination interface{} `json:"PinpointDestination,omitempty"`
	Snsdestination interface{} `json:"SnsDestination,omitempty"`
}

// PutDeliverabilityDashboardOptionRequest represents the PutDeliverabilityDashboardOptionRequest schema from the OpenAPI specification
type PutDeliverabilityDashboardOptionRequest struct {
	Dashboardenabled interface{} `json:"DashboardEnabled"`
	Subscribeddomains interface{} `json:"SubscribedDomains,omitempty"`
}

// GetCustomVerificationEmailTemplateRequest represents the GetCustomVerificationEmailTemplateRequest schema from the OpenAPI specification
type GetCustomVerificationEmailTemplateRequest struct {
}

// GetContactResponse represents the GetContactResponse schema from the OpenAPI specification
type GetContactResponse struct {
	Attributesdata interface{} `json:"AttributesData,omitempty"`
	Contactlistname interface{} `json:"ContactListName,omitempty"`
	Createdtimestamp interface{} `json:"CreatedTimestamp,omitempty"`
	Emailaddress interface{} `json:"EmailAddress,omitempty"`
	Lastupdatedtimestamp interface{} `json:"LastUpdatedTimestamp,omitempty"`
	Topicdefaultpreferences interface{} `json:"TopicDefaultPreferences,omitempty"`
	Topicpreferences interface{} `json:"TopicPreferences,omitempty"`
	Unsubscribeall interface{} `json:"UnsubscribeAll,omitempty"`
}

// ReplacementEmailContent represents the ReplacementEmailContent schema from the OpenAPI specification
type ReplacementEmailContent struct {
	Replacementtemplate interface{} `json:"ReplacementTemplate,omitempty"`
}

// PinpointDestination represents the PinpointDestination schema from the OpenAPI specification
type PinpointDestination struct {
	Applicationarn interface{} `json:"ApplicationArn,omitempty"`
}

// UntagResourceRequest represents the UntagResourceRequest schema from the OpenAPI specification
type UntagResourceRequest struct {
}

// ListDedicatedIpPoolsResponse represents the ListDedicatedIpPoolsResponse schema from the OpenAPI specification
type ListDedicatedIpPoolsResponse struct {
	Dedicatedippools interface{} `json:"DedicatedIpPools,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// ListTagsForResourceRequest represents the ListTagsForResourceRequest schema from the OpenAPI specification
type ListTagsForResourceRequest struct {
}

// CreateDeliverabilityTestReportRequest represents the CreateDeliverabilityTestReportRequest schema from the OpenAPI specification
type CreateDeliverabilityTestReportRequest struct {
	Tags interface{} `json:"Tags,omitempty"`
	Content interface{} `json:"Content"`
	Fromemailaddress interface{} `json:"FromEmailAddress"`
	Reportname interface{} `json:"ReportName,omitempty"`
}

// PolicyMap represents the PolicyMap schema from the OpenAPI specification
type PolicyMap struct {
}

// CreateEmailIdentityPolicyResponse represents the CreateEmailIdentityPolicyResponse schema from the OpenAPI specification
type CreateEmailIdentityPolicyResponse struct {
}

// CloudWatchDestination represents the CloudWatchDestination schema from the OpenAPI specification
type CloudWatchDestination struct {
	Dimensionconfigurations interface{} `json:"DimensionConfigurations"`
}

// ListCustomVerificationEmailTemplatesRequest represents the ListCustomVerificationEmailTemplatesRequest schema from the OpenAPI specification
type ListCustomVerificationEmailTemplatesRequest struct {
}

// UpdateContactRequest represents the UpdateContactRequest schema from the OpenAPI specification
type UpdateContactRequest struct {
	Unsubscribeall interface{} `json:"UnsubscribeAll,omitempty"`
	Attributesdata interface{} `json:"AttributesData,omitempty"`
	Topicpreferences interface{} `json:"TopicPreferences,omitempty"`
}

// PutDedicatedIpPoolScalingAttributesResponse represents the PutDedicatedIpPoolScalingAttributesResponse schema from the OpenAPI specification
type PutDedicatedIpPoolScalingAttributesResponse struct {
}

// ListDeliverabilityTestReportsRequest represents the ListDeliverabilityTestReportsRequest schema from the OpenAPI specification
type ListDeliverabilityTestReportsRequest struct {
}

// CreateConfigurationSetEventDestinationRequest represents the CreateConfigurationSetEventDestinationRequest schema from the OpenAPI specification
type CreateConfigurationSetEventDestinationRequest struct {
	Eventdestination interface{} `json:"EventDestination"`
	Eventdestinationname interface{} `json:"EventDestinationName"`
}

// ListDomainDeliverabilityCampaignsResponse represents the ListDomainDeliverabilityCampaignsResponse schema from the OpenAPI specification
type ListDomainDeliverabilityCampaignsResponse struct {
	Domaindeliverabilitycampaigns interface{} `json:"DomainDeliverabilityCampaigns"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// DeleteEmailIdentityRequest represents the DeleteEmailIdentityRequest schema from the OpenAPI specification
type DeleteEmailIdentityRequest struct {
}

// PutAccountSendingAttributesRequest represents the PutAccountSendingAttributesRequest schema from the OpenAPI specification
type PutAccountSendingAttributesRequest struct {
	Sendingenabled interface{} `json:"SendingEnabled,omitempty"`
}

// AccountDetails represents the AccountDetails schema from the OpenAPI specification
type AccountDetails struct {
	Additionalcontactemailaddresses interface{} `json:"AdditionalContactEmailAddresses,omitempty"`
	Contactlanguage interface{} `json:"ContactLanguage,omitempty"`
	Mailtype interface{} `json:"MailType,omitempty"`
	Reviewdetails interface{} `json:"ReviewDetails,omitempty"`
	Usecasedescription interface{} `json:"UseCaseDescription,omitempty"`
	Websiteurl interface{} `json:"WebsiteURL,omitempty"`
}

// GuardianOptions represents the GuardianOptions schema from the OpenAPI specification
type GuardianOptions struct {
	Optimizedshareddelivery interface{} `json:"OptimizedSharedDelivery,omitempty"`
}

// GetSuppressedDestinationRequest represents the GetSuppressedDestinationRequest schema from the OpenAPI specification
type GetSuppressedDestinationRequest struct {
}

// CreateContactListResponse represents the CreateContactListResponse schema from the OpenAPI specification
type CreateContactListResponse struct {
}

// CreateContactRequest represents the CreateContactRequest schema from the OpenAPI specification
type CreateContactRequest struct {
	Emailaddress interface{} `json:"EmailAddress"`
	Topicpreferences interface{} `json:"TopicPreferences,omitempty"`
	Unsubscribeall interface{} `json:"UnsubscribeAll,omitempty"`
	Attributesdata interface{} `json:"AttributesData,omitempty"`
}

// ListRecommendationsResponse represents the ListRecommendationsResponse schema from the OpenAPI specification
type ListRecommendationsResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Recommendations interface{} `json:"Recommendations,omitempty"`
}

// DomainDeliverabilityCampaign represents the DomainDeliverabilityCampaign schema from the OpenAPI specification
type DomainDeliverabilityCampaign struct {
	Imageurl interface{} `json:"ImageUrl,omitempty"`
	Spamcount interface{} `json:"SpamCount,omitempty"`
	Campaignid interface{} `json:"CampaignId,omitempty"`
	Fromaddress interface{} `json:"FromAddress,omitempty"`
	Projectedvolume interface{} `json:"ProjectedVolume,omitempty"`
	Sendingips interface{} `json:"SendingIps,omitempty"`
	Deleterate interface{} `json:"DeleteRate,omitempty"`
	Esps interface{} `json:"Esps,omitempty"`
	Inboxcount interface{} `json:"InboxCount,omitempty"`
	Lastseendatetime interface{} `json:"LastSeenDateTime,omitempty"`
	Readrate interface{} `json:"ReadRate,omitempty"`
	Firstseendatetime interface{} `json:"FirstSeenDateTime,omitempty"`
	Readdeleterate interface{} `json:"ReadDeleteRate,omitempty"`
	Subject interface{} `json:"Subject,omitempty"`
}

// GetDomainDeliverabilityCampaignResponse represents the GetDomainDeliverabilityCampaignResponse schema from the OpenAPI specification
type GetDomainDeliverabilityCampaignResponse struct {
	Domaindeliverabilitycampaign interface{} `json:"DomainDeliverabilityCampaign"`
}

// SendingOptions represents the SendingOptions schema from the OpenAPI specification
type SendingOptions struct {
	Sendingenabled interface{} `json:"SendingEnabled,omitempty"`
}

// EmailContent represents the EmailContent schema from the OpenAPI specification
type EmailContent struct {
	Raw interface{} `json:"Raw,omitempty"`
	Simple interface{} `json:"Simple,omitempty"`
	Template interface{} `json:"Template,omitempty"`
}

// CloudWatchDimensionConfiguration represents the CloudWatchDimensionConfiguration schema from the OpenAPI specification
type CloudWatchDimensionConfiguration struct {
	Defaultdimensionvalue interface{} `json:"DefaultDimensionValue"`
	Dimensionname interface{} `json:"DimensionName"`
	Dimensionvaluesource interface{} `json:"DimensionValueSource"`
}

// IdentityInfo represents the IdentityInfo schema from the OpenAPI specification
type IdentityInfo struct {
	Identityname interface{} `json:"IdentityName,omitempty"`
	Identitytype interface{} `json:"IdentityType,omitempty"`
	Sendingenabled interface{} `json:"SendingEnabled,omitempty"`
	Verificationstatus interface{} `json:"VerificationStatus,omitempty"`
}

// DeleteCustomVerificationEmailTemplateRequest represents the DeleteCustomVerificationEmailTemplateRequest schema from the OpenAPI specification
type DeleteCustomVerificationEmailTemplateRequest struct {
}

// EventDestination represents the EventDestination schema from the OpenAPI specification
type EventDestination struct {
	Matchingeventtypes interface{} `json:"MatchingEventTypes"`
	Name interface{} `json:"Name"`
	Pinpointdestination interface{} `json:"PinpointDestination,omitempty"`
	Snsdestination interface{} `json:"SnsDestination,omitempty"`
	Cloudwatchdestination interface{} `json:"CloudWatchDestination,omitempty"`
	Enabled interface{} `json:"Enabled,omitempty"`
	Kinesisfirehosedestination interface{} `json:"KinesisFirehoseDestination,omitempty"`
}

// ListContactsRequest represents the ListContactsRequest schema from the OpenAPI specification
type ListContactsRequest struct {
	Filter interface{} `json:"Filter,omitempty"`
}

// GetAccountResponse represents the GetAccountResponse schema from the OpenAPI specification
type GetAccountResponse struct {
	Sendquota interface{} `json:"SendQuota,omitempty"`
	Sendingenabled interface{} `json:"SendingEnabled,omitempty"`
	Suppressionattributes interface{} `json:"SuppressionAttributes,omitempty"`
	Vdmattributes interface{} `json:"VdmAttributes,omitempty"`
	Dedicatedipautowarmupenabled interface{} `json:"DedicatedIpAutoWarmupEnabled,omitempty"`
	Details interface{} `json:"Details,omitempty"`
	Enforcementstatus interface{} `json:"EnforcementStatus,omitempty"`
	Productionaccessenabled interface{} `json:"ProductionAccessEnabled,omitempty"`
}

// Content represents the Content schema from the OpenAPI specification
type Content struct {
	Charset interface{} `json:"Charset,omitempty"`
	Data interface{} `json:"Data"`
}

// GetDeliverabilityTestReportRequest represents the GetDeliverabilityTestReportRequest schema from the OpenAPI specification
type GetDeliverabilityTestReportRequest struct {
}

// GetConfigurationSetEventDestinationsRequest represents the GetConfigurationSetEventDestinationsRequest schema from the OpenAPI specification
type GetConfigurationSetEventDestinationsRequest struct {
}

// CreateCustomVerificationEmailTemplateRequest represents the CreateCustomVerificationEmailTemplateRequest schema from the OpenAPI specification
type CreateCustomVerificationEmailTemplateRequest struct {
	Templatename interface{} `json:"TemplateName"`
	Templatesubject interface{} `json:"TemplateSubject"`
	Failureredirectionurl interface{} `json:"FailureRedirectionURL"`
	Fromemailaddress interface{} `json:"FromEmailAddress"`
	Successredirectionurl interface{} `json:"SuccessRedirectionURL"`
	Templatecontent interface{} `json:"TemplateContent"`
}

// UpdateEmailIdentityPolicyRequest represents the UpdateEmailIdentityPolicyRequest schema from the OpenAPI specification
type UpdateEmailIdentityPolicyRequest struct {
	Policy interface{} `json:"Policy"`
}

// DeleteEmailTemplateResponse represents the DeleteEmailTemplateResponse schema from the OpenAPI specification
type DeleteEmailTemplateResponse struct {
}

// DeleteSuppressedDestinationRequest represents the DeleteSuppressedDestinationRequest schema from the OpenAPI specification
type DeleteSuppressedDestinationRequest struct {
}

// Message represents the Message schema from the OpenAPI specification
type Message struct {
	Subject interface{} `json:"Subject"`
	Body interface{} `json:"Body"`
}

// TopicPreference represents the TopicPreference schema from the OpenAPI specification
type TopicPreference struct {
	Subscriptionstatus interface{} `json:"SubscriptionStatus"`
	Topicname interface{} `json:"TopicName"`
}

// SendCustomVerificationEmailRequest represents the SendCustomVerificationEmailRequest schema from the OpenAPI specification
type SendCustomVerificationEmailRequest struct {
	Configurationsetname interface{} `json:"ConfigurationSetName,omitempty"`
	Emailaddress interface{} `json:"EmailAddress"`
	Templatename interface{} `json:"TemplateName"`
}

// CreateEmailIdentityRequest represents the CreateEmailIdentityRequest schema from the OpenAPI specification
type CreateEmailIdentityRequest struct {
	Tags interface{} `json:"Tags,omitempty"`
	Configurationsetname interface{} `json:"ConfigurationSetName,omitempty"`
	Dkimsigningattributes interface{} `json:"DkimSigningAttributes,omitempty"`
	Emailidentity interface{} `json:"EmailIdentity"`
}

// Destination represents the Destination schema from the OpenAPI specification
type Destination struct {
	Bccaddresses interface{} `json:"BccAddresses,omitempty"`
	Ccaddresses interface{} `json:"CcAddresses,omitempty"`
	Toaddresses interface{} `json:"ToAddresses,omitempty"`
}

// GetDeliverabilityDashboardOptionsResponse represents the GetDeliverabilityDashboardOptionsResponse schema from the OpenAPI specification
type GetDeliverabilityDashboardOptionsResponse struct {
	Pendingexpirationsubscribeddomains interface{} `json:"PendingExpirationSubscribedDomains,omitempty"`
	Subscriptionexpirydate interface{} `json:"SubscriptionExpiryDate,omitempty"`
	Accountstatus interface{} `json:"AccountStatus,omitempty"`
	Activesubscribeddomains interface{} `json:"ActiveSubscribedDomains,omitempty"`
	Dashboardenabled interface{} `json:"DashboardEnabled"`
}

// DeleteConfigurationSetEventDestinationResponse represents the DeleteConfigurationSetEventDestinationResponse schema from the OpenAPI specification
type DeleteConfigurationSetEventDestinationResponse struct {
}

// OverallVolume represents the OverallVolume schema from the OpenAPI specification
type OverallVolume struct {
	Domainispplacements interface{} `json:"DomainIspPlacements,omitempty"`
	Readratepercent interface{} `json:"ReadRatePercent,omitempty"`
	Volumestatistics interface{} `json:"VolumeStatistics,omitempty"`
}

// GetDedicatedIpsRequest represents the GetDedicatedIpsRequest schema from the OpenAPI specification
type GetDedicatedIpsRequest struct {
}

// ListSuppressedDestinationsResponse represents the ListSuppressedDestinationsResponse schema from the OpenAPI specification
type ListSuppressedDestinationsResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Suppresseddestinationsummaries interface{} `json:"SuppressedDestinationSummaries,omitempty"`
}

// PutEmailIdentityMailFromAttributesRequest represents the PutEmailIdentityMailFromAttributesRequest schema from the OpenAPI specification
type PutEmailIdentityMailFromAttributesRequest struct {
	Behavioronmxfailure interface{} `json:"BehaviorOnMxFailure,omitempty"`
	Mailfromdomain interface{} `json:"MailFromDomain,omitempty"`
}

// PutDedicatedIpWarmupAttributesResponse represents the PutDedicatedIpWarmupAttributesResponse schema from the OpenAPI specification
type PutDedicatedIpWarmupAttributesResponse struct {
}

// DeleteContactResponse represents the DeleteContactResponse schema from the OpenAPI specification
type DeleteContactResponse struct {
}

// PutConfigurationSetReputationOptionsRequest represents the PutConfigurationSetReputationOptionsRequest schema from the OpenAPI specification
type PutConfigurationSetReputationOptionsRequest struct {
	Reputationmetricsenabled interface{} `json:"ReputationMetricsEnabled,omitempty"`
}

// GetContactListResponse represents the GetContactListResponse schema from the OpenAPI specification
type GetContactListResponse struct {
	Contactlistname interface{} `json:"ContactListName,omitempty"`
	Createdtimestamp interface{} `json:"CreatedTimestamp,omitempty"`
	Description interface{} `json:"Description,omitempty"`
	Lastupdatedtimestamp interface{} `json:"LastUpdatedTimestamp,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
	Topics interface{} `json:"Topics,omitempty"`
}

// DeleteDedicatedIpPoolRequest represents the DeleteDedicatedIpPoolRequest schema from the OpenAPI specification
type DeleteDedicatedIpPoolRequest struct {
}

// PutEmailIdentityConfigurationSetAttributesRequest represents the PutEmailIdentityConfigurationSetAttributesRequest schema from the OpenAPI specification
type PutEmailIdentityConfigurationSetAttributesRequest struct {
	Configurationsetname interface{} `json:"ConfigurationSetName,omitempty"`
}

// SendEmailRequest represents the SendEmailRequest schema from the OpenAPI specification
type SendEmailRequest struct {
	Destination interface{} `json:"Destination,omitempty"`
	Fromemailaddressidentityarn interface{} `json:"FromEmailAddressIdentityArn,omitempty"`
	Replytoaddresses interface{} `json:"ReplyToAddresses,omitempty"`
	Emailtags interface{} `json:"EmailTags,omitempty"`
	Listmanagementoptions interface{} `json:"ListManagementOptions,omitempty"`
	Content interface{} `json:"Content"`
	Fromemailaddress interface{} `json:"FromEmailAddress,omitempty"`
	Feedbackforwardingemailaddress interface{} `json:"FeedbackForwardingEmailAddress,omitempty"`
	Feedbackforwardingemailaddressidentityarn interface{} `json:"FeedbackForwardingEmailAddressIdentityArn,omitempty"`
	Configurationsetname interface{} `json:"ConfigurationSetName,omitempty"`
}

// GetBlacklistReportsResponse represents the GetBlacklistReportsResponse schema from the OpenAPI specification
type GetBlacklistReportsResponse struct {
	Blacklistreport interface{} `json:"BlacklistReport"`
}

// ListDomainDeliverabilityCampaignsRequest represents the ListDomainDeliverabilityCampaignsRequest schema from the OpenAPI specification
type ListDomainDeliverabilityCampaignsRequest struct {
}

// GetContactRequest represents the GetContactRequest schema from the OpenAPI specification
type GetContactRequest struct {
}

// MetricDataResult represents the MetricDataResult schema from the OpenAPI specification
type MetricDataResult struct {
	Timestamps interface{} `json:"Timestamps,omitempty"`
	Values interface{} `json:"Values,omitempty"`
	Id interface{} `json:"Id,omitempty"`
}

// VdmAttributes represents the VdmAttributes schema from the OpenAPI specification
type VdmAttributes struct {
	Dashboardattributes interface{} `json:"DashboardAttributes,omitempty"`
	Guardianattributes interface{} `json:"GuardianAttributes,omitempty"`
	Vdmenabled interface{} `json:"VdmEnabled"`
}

// PutEmailIdentityDkimAttributesRequest represents the PutEmailIdentityDkimAttributesRequest schema from the OpenAPI specification
type PutEmailIdentityDkimAttributesRequest struct {
	Signingenabled interface{} `json:"SigningEnabled,omitempty"`
}

// GuardianAttributes represents the GuardianAttributes schema from the OpenAPI specification
type GuardianAttributes struct {
	Optimizedshareddelivery interface{} `json:"OptimizedSharedDelivery,omitempty"`
}

// ListManagementOptions represents the ListManagementOptions schema from the OpenAPI specification
type ListManagementOptions struct {
	Topicname interface{} `json:"TopicName,omitempty"`
	Contactlistname interface{} `json:"ContactListName"`
}

// GetDomainDeliverabilityCampaignRequest represents the GetDomainDeliverabilityCampaignRequest schema from the OpenAPI specification
type GetDomainDeliverabilityCampaignRequest struct {
}

// UpdateConfigurationSetEventDestinationRequest represents the UpdateConfigurationSetEventDestinationRequest schema from the OpenAPI specification
type UpdateConfigurationSetEventDestinationRequest struct {
	Eventdestination interface{} `json:"EventDestination"`
}

// GetEmailTemplateRequest represents the GetEmailTemplateRequest schema from the OpenAPI specification
type GetEmailTemplateRequest struct {
}

// PutConfigurationSetVdmOptionsResponse represents the PutConfigurationSetVdmOptionsResponse schema from the OpenAPI specification
type PutConfigurationSetVdmOptionsResponse struct {
}

// SuppressionAttributes represents the SuppressionAttributes schema from the OpenAPI specification
type SuppressionAttributes struct {
	Suppressedreasons interface{} `json:"SuppressedReasons,omitempty"`
}

// DailyVolume represents the DailyVolume schema from the OpenAPI specification
type DailyVolume struct {
	Domainispplacements interface{} `json:"DomainIspPlacements,omitempty"`
	Startdate interface{} `json:"StartDate,omitempty"`
	Volumestatistics interface{} `json:"VolumeStatistics,omitempty"`
}

// CreateCustomVerificationEmailTemplateResponse represents the CreateCustomVerificationEmailTemplateResponse schema from the OpenAPI specification
type CreateCustomVerificationEmailTemplateResponse struct {
}

// CreateEmailTemplateRequest represents the CreateEmailTemplateRequest schema from the OpenAPI specification
type CreateEmailTemplateRequest struct {
	Templatecontent interface{} `json:"TemplateContent"`
	Templatename interface{} `json:"TemplateName"`
}

// ListContactsResponse represents the ListContactsResponse schema from the OpenAPI specification
type ListContactsResponse struct {
	Contacts interface{} `json:"Contacts,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}
