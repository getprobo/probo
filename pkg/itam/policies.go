// Copyright (c) 2025-2026 Probo Inc <hello@probo.com>.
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

package itam

import (
	"go.probo.inc/probo/pkg/iam"
	"go.probo.inc/probo/pkg/iam/policy"
)

var (
	organizationCondition = policy.Equals("principal.organization_id", "resource.organization_id")
	ownerCondition        = policy.Equals("principal.id", "resource.owner_id")
)

// FullAccessPolicy grants complete ITAM access to organization owners and
// admins.
var FullAccessPolicy = policy.NewPolicy(
	"itam:full-access",
	"ITAM Full Access",
	policy.Allow(
		ActionDeviceList, ActionEmployeeDeviceList, ActionDeviceGet, ActionDeviceCreate,
		ActionDeviceEnroll, ActionDeviceRevoke, ActionDeviceDelete, ActionDeviceAssignOwner,
		ActionDeviceDownload, ActionDevicePostureList,
	).WithSID("itam-full-access").When(organizationCondition),
	policy.Allow(ActionEmployeeDeviceGet).
		WithSID("itam-full-access-get-own-device").
		When(organizationCondition, ownerCondition),
).WithDescription("Full ITAM access for organization owners and admins")

// ViewerPolicy grants read-only access to ITAM entities for organization
// viewers.
var ViewerPolicy = policy.NewPolicy(
	"itam:viewer",
	"ITAM Viewer",
	policy.Allow(
		ActionDeviceGet, ActionDeviceList, ActionEmployeeDeviceList,
		ActionDeviceDownload, ActionDevicePostureList,
	).WithSID("itam-read-access").When(organizationCondition),
).WithDescription("Read-only ITAM access for organization viewers")

// EmployeePolicy grants self-enrollment access to organization employees.
// Employee-device list/get mirror core:employee-document:*: a dedicated
// surface so employees can read their own devices without itam:device:list.
var EmployeePolicy = policy.NewPolicy(
	"itam:employee",
	"ITAM Employee",
	policy.Allow(ActionDeviceEnroll).
		WithSID("itam-employee-enroll-device").
		When(organizationCondition),
	policy.Allow(ActionDeviceGet, ActionEmployeeDeviceGet).
		WithSID("itam-employee-get-own-device").
		When(organizationCondition, ownerCondition),
	policy.Allow(ActionEmployeeDeviceList).
		WithSID("itam-employee-device-list").
		When(organizationCondition),
	policy.Allow(ActionDevicePostureList).
		WithSID("itam-employee-list-own-device-postures").
		When(organizationCondition, ownerCondition),
).WithDescription("Self-enrollment: enroll own device, read own enrolled devices, and read own posture checks")

// PortalDeviceListPolicy lets employee-portal roles load the home-page device
// list. The resolver returns only devices owned by the caller. Posture reads
// stay on those devices, so the portal can explain a failing check without
// opening the organization inventory.
var PortalDeviceListPolicy = policy.NewPolicy(
	"itam:employee-portal-device-list",
	"Employee Portal Device List",
	policy.Allow(ActionEmployeeDeviceList).
		WithSID("employee-portal-device-list").
		When(organizationCondition),
	policy.Allow(ActionDevicePostureList).
		WithSID("employee-portal-own-device-postures").
		When(organizationCondition, ownerCondition),
).WithDescription("List own devices from the employee portal and read their posture checks")

// OwnerCommandPolicy lets an organization owner configure Apple MDM and
// order a lock or erase. Administrators keep inventory access and do not
// receive these actions. A second person does not have to approve.
var OwnerCommandPolicy = policy.NewPolicy(
	"itam:mdm-owner",
	"ITAM MDM Owner",
	policy.Allow(
		ActionMDMConfigure,
		ActionMDMSync,
		ActionMDMCommandGet,
		ActionDeviceLock,
		ActionDeviceErase,
	).WithSID("itam-mdm-owner").When(organizationCondition),
).WithDescription("Organization owner configures MDM and orders Mac lock or erase")

// ITAMPolicySet returns the PolicySet for the ITAM service.
func ITAMPolicySet() *iam.PolicySet {
	return iam.NewPolicySet().
		AddRolePolicy("OWNER", FullAccessPolicy, OwnerCommandPolicy).
		AddRolePolicy("ADMIN", FullAccessPolicy).
		AddRolePolicy("VIEWER", ViewerPolicy).
		AddRolePolicy("EMPLOYEE", EmployeePolicy).
		AddRolePolicy("COMPLIANCE_PORTAL_MANAGER", PortalDeviceListPolicy).
		AddRolePolicy("COMPLIANCE_PORTAL_ACCESS_MANAGER", PortalDeviceListPolicy)
}
