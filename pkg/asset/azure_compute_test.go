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

package asset

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armcompute/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

func TestMapAzureVirtualMachine_UsesVMFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/virtualMachines/web"
	nic := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkInterfaces/web"
	size := armcompute.VirtualMachineSizeTypes("Standard_B1s")
	state := "Succeeded"
	osType := armcompute.OperatingSystemTypesLinux
	environment := "prod"
	observed, err := mapVirtualMachine(&armcompute.VirtualMachine{
		ID:       &id,
		Name:     new("web"),
		Location: new("westeurope"),
		Tags:     map[string]*string{"Environment": &environment},
		Properties: &armcompute.VirtualMachineProperties{
			HardwareProfile: &armcompute.HardwareProfile{VMSize: &size},
			StorageProfile: &armcompute.StorageProfile{
				OSDisk: &armcompute.OSDisk{OSType: &osType},
			},
			ProvisioningState: &state,
			NetworkProfile: &armcompute.NetworkProfile{
				NetworkInterfaces: []*armcompute.NetworkInterfaceReference{
					nil,
					{ID: nil},
					{ID: new("")},
					{ID: &nic},
				},
			},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "web", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)
	assert.Equal(t, VirtualMachineSchemaVersion, observed.SchemaVersion)
	assert.Equal(t, []AssetTag{{Key: "Environment", Value: "prod"}}, observed.Tags)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"vm_size": "Standard_B1s",
		"provisioning_state": "Succeeded",
		"os_type": "Linux",
		"resource_group": "app",
		"network_interface_ids": ["/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Network/networkInterfaces/web"]
	}`, string(raw))
}

func TestMapAzureVirtualMachine_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/virtualMachines/web"
	observed, err := mapVirtualMachine(&armcompute.VirtualMachine{
		ID:       &id,
		Name:     new("web"),
		Location: new("westeurope"),
	})
	require.NoError(t, err)
	assert.Equal(t, "web", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"vm_size": "",
		"provisioning_state": "",
		"os_type": "",
		"resource_group": "app",
		"network_interface_ids": []
	}`, string(raw))
}

func TestMapAzureVirtualMachine_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapVirtualMachine(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapVirtualMachine(&armcompute.VirtualMachine{})
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapVirtualMachine(&armcompute.VirtualMachine{ID: new("")})
	require.ErrorContains(t, err, "missing resource id")
}

func TestMapAzureVirtualMachine_OmitsEmptyLocation(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/virtualMachines/web"
	observed, err := mapVirtualMachine(&armcompute.VirtualMachine{
		ID:       &id,
		Name:     new("web"),
		Location: new(""),
	})
	require.NoError(t, err)
	assert.Nil(t, observed.Region)
}

func TestListVirtualMachines_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListVirtualMachines(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list virtual machines: missing subscription")

	_, err = ListVirtualMachines(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list virtual machines: missing subscription")
}

func TestMapAzureManagedDisk_UsesDiskFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/disks/os"
	sku := armcompute.DiskStorageAccountTypesPremiumLRS
	state := armcompute.DiskStateAttached
	osType := armcompute.OperatingSystemTypesLinux
	size := int32(64)
	observed, err := mapManagedDisk(&armcompute.Disk{
		ID:       &id,
		Name:     new("os"),
		Location: new("westeurope"),
		SKU:      &armcompute.DiskSKU{Name: &sku},
		Properties: &armcompute.DiskProperties{
			DiskSizeGB: &size,
			DiskState:  &state,
			OSType:     &osType,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, id, observed.ExternalID)
	assert.Equal(t, "os", observed.Name)
	require.NotNil(t, observed.Region)
	assert.Equal(t, "westeurope", *observed.Region)
	assert.Equal(t, ManagedDiskSchemaVersion, observed.SchemaVersion)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"sku": "Premium_LRS",
		"size_gb": 64,
		"disk_state": "Attached",
		"os_type": "Linux",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureManagedDisk_FillsAbsentFields(t *testing.T) {
	t.Parallel()

	id := "/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/app/providers/Microsoft.Compute/disks/os"
	observed, err := mapManagedDisk(&armcompute.Disk{ID: &id, Name: new("os")})
	require.NoError(t, err)
	assert.Nil(t, observed.Region)

	raw, err := json.Marshal(observed.Configuration)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"sku": "",
		"size_gb": 0,
		"disk_state": "",
		"os_type": "",
		"resource_group": "app"
	}`, string(raw))
}

func TestMapAzureManagedDisk_RejectsMissingID(t *testing.T) {
	t.Parallel()

	_, err := mapManagedDisk(nil)
	require.ErrorContains(t, err, "missing resource id")

	_, err = mapManagedDisk(&armcompute.Disk{})
	require.ErrorContains(t, err, "missing resource id")
}

func TestListManagedDisks_RejectsMissingSubscription(t *testing.T) {
	t.Parallel()

	_, err := ListManagedDisks(t.Context(), nil)
	require.ErrorContains(t, err, "cannot list managed disks: missing subscription")

	_, err = ListManagedDisks(t.Context(), azure.NewSessionFromToken("", "token"))
	require.ErrorContains(t, err, "cannot list managed disks: missing subscription")
}

func TestListAzurePages_StopsAtPageLimit(t *testing.T) {
	t.Parallel()

	calls := 0
	items, err := listAzurePages(
		t.Context(),
		"virtual machines",
		func() bool { return true },
		func(context.Context) ([]string, error) {
			calls++

			return []string{"web"}, nil
		},
	)
	require.ErrorIs(t, err, errAssetPageLimit)
	assert.Nil(t, items)
	assert.Equal(t, maxAssetListPages, calls)
}

func TestAzureListError_DropsResponseBody(t *testing.T) {
	t.Parallel()

	body := `{"error":{"code":"AuthorizationFailed","message":"subscription 11111111-1111-1111-1111-111111111111"}}`
	err := azureListError("virtual machines", &azcore.ResponseError{
		StatusCode: http.StatusForbidden,
		ErrorCode:  "AuthorizationFailed",
		RawResponse: &http.Response{
			StatusCode: http.StatusForbidden,
			Status:     "403 Forbidden",
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    &http.Request{},
		},
	})
	require.Error(t, err)
	assert.EqualError(t, err, "cannot list virtual machines: status 403 AuthorizationFailed")
	assert.NotContains(t, err.Error(), "11111111-1111-1111-1111-111111111111")
	assert.False(t, errors.As(err, new(*azcore.ResponseError)))
}

func TestAzureListError_WrapsOtherErrors(t *testing.T) {
	t.Parallel()

	err := azureListError("virtual machines", errAssetPageLimit)
	require.ErrorIs(t, err, errAssetPageLimit)
}
