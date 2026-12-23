// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package console_v1

import (
	"net/http"

	"go.gearno.de/kit/log"
	"go.probo.inc/probo/pkg/accessreview"
	"go.probo.inc/probo/pkg/agentexecution"
	"go.probo.inc/probo/pkg/baseurl"
	"go.probo.inc/probo/pkg/certmanager"
	cloudaws "go.probo.inc/probo/pkg/cloud/aws"
	cloudazure "go.probo.inc/probo/pkg/cloud/azure"
	cloudgcp "go.probo.inc/probo/pkg/cloud/gcp"
	"go.probo.inc/probo/pkg/complianceportal/management"
	"go.probo.inc/probo/pkg/connectorprotocol"
	"go.probo.inc/probo/pkg/connectorprotocol/provider"
	"go.probo.inc/probo/pkg/cookiebanner"
	"go.probo.inc/probo/pkg/document"
	employeeportalmgmt "go.probo.inc/probo/pkg/employeeportal/management"
	"go.probo.inc/probo/pkg/esign"
	"go.probo.inc/probo/pkg/filemanager"
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/identityfederation"
	"go.probo.inc/probo/pkg/itam"
	"go.probo.inc/probo/pkg/mailman"
	"go.probo.inc/probo/pkg/notification"
	"go.probo.inc/probo/pkg/probo"
	slackchannel "go.probo.inc/probo/pkg/probot/channel/slack"
	"go.probo.inc/probo/pkg/probot/identitybinding"
	"go.probo.inc/probo/pkg/resourcealias"
	"go.probo.inc/probo/pkg/riskmanagement"
	"go.probo.inc/probo/pkg/server/api/authz"
	"go.probo.inc/probo/pkg/server/api/console/v1/dataloader"
	"go.probo.inc/probo/pkg/server/api/console/v1/schema"
	"go.probo.inc/probo/pkg/server/gqlx"
	"go.probo.inc/probo/pkg/sign"
	"go.probo.inc/probo/pkg/tag"
	"go.probo.inc/probo/pkg/task"
	"go.probo.inc/probo/pkg/thirdparty"
)

func NewGraphQLHandler(
	iamSvc *iam.Service,
	proboSvc *probo.Service,
	resourceAliasSvc *resourcealias.Service,
	tagSvc *tag.Service,
	esignSvc *esign.Service,
	signSvc *sign.Service,
	managementSvc *management.Service,
	certManagerSvc *certmanager.Service,
	accessReviewSvc *accessreview.Service,
	agentExecutionSvc *agentexecution.Service,
	mailmanSvc *mailman.Service,
	cookieBannerSvc *cookiebanner.Service,
	employeePortalSvc *employeeportalmgmt.Service,
	connectorRegistry *connectorprotocol.Registry,
	providerRegistry *provider.Registry,
	customDomainCname string,
	logger *log.Logger,
	thirdPartySvc *thirdparty.Service,
	riskManagementSvc *riskmanagement.Service,
	fileManagerSvc *filemanager.Service,
	baseURL *baseurl.BaseURL,
	limits gqlx.Limits,
	itamSvc *itam.Service,
	taskSvc *task.Service,
	documentSvc *document.Service,
	notificationSvc *notification.Service,
	probotIdentityBindings *identitybinding.Service,
	slackbotInstallations *slackchannel.InstallationService,
	botDeliveryDestinations BotDeliveryDestinations,
	complianceMessages ComplianceMessages,
	identityFederation *identityfederation.Issuer,
	awsConnectorInstall cloudaws.ConnectorInstallConfig,
	gcpConnectorInstall cloudgcp.ConnectorInstallConfig,
	azureConnectorInstall cloudazure.ConnectorInstallConfig,
) http.Handler {
	config := schema.Config{
		Resolvers: &Resolver{
			authorize:               dataloader.NewAuthorizeFunc(logger),
			batchAuthorize:          authz.NewBatchAuthorizeFunc(iamSvc, logger),
			probo:                   proboSvc,
			resourceAlias:           resourceAliasSvc,
			tag:                     tagSvc,
			iam:                     iamSvc,
			esign:                   esignSvc,
			sign:                    signSvc,
			management:              managementSvc,
			certManager:             certManagerSvc,
			accessReview:            accessReviewSvc,
			agentExecution:          agentExecutionSvc,
			mailman:                 mailmanSvc,
			cookieBanner:            cookieBannerSvc,
			employeePortal:          employeePortalSvc,
			connectorRegistry:       connectorRegistry,
			providerRegistry:        providerRegistry,
			riskManagement:          riskManagementSvc,
			thirdParty:              thirdPartySvc,
			customDomainCname:       customDomainCname,
			fileManager:             fileManagerSvc,
			baseURL:                 baseURL,
			itam:                    itamSvc,
			task:                    taskSvc,
			document:                documentSvc,
			notification:            notificationSvc,
			logger:                  logger,
			identityFederation:      identityFederation,
			awsConnectorInstall:     awsConnectorInstall,
			gcpConnectorInstall:     gcpConnectorInstall,
			azureConnectorInstall:   azureConnectorInstall,
			probotIdentityBindings:  probotIdentityBindings,
			slackbotInstallations:   slackbotInstallations,
			botDeliveryDestinations: botDeliveryDestinations,
			complianceMessages:      complianceMessages,
		},
	}

	es := schema.NewExecutableSchema(config)
	gqlh := gqlx.NewHandler(es, logger, limits)

	return gqlh
}
