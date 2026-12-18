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
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armcompute/v7"
	azure "go.probo.inc/probo/pkg/cloud/azure"
)

// ListVirtualMachines lists Microsoft.Compute/virtualMachines in the
// session's subscription. Deallocated VMs stay in the list. Scale-set
// instances are a different ARM type and are not returned here.
func ListVirtualMachines(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "virtual machines"); err != nil {
		return nil, err
	}

	client, err := armcompute.NewVirtualMachinesClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list virtual machines: %w", err)
	}

	pager := client.NewListAllPager(nil)

	listed, err := listAzurePages(
		ctx,
		"virtual machines",
		pager.More,
		func(ctx context.Context) ([]*armcompute.VirtualMachine, error) {
			page, err := pager.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			return page.Value, nil
		},
	)
	if err != nil {
		return nil, err
	}

	return mapAzureList(listed, mapVirtualMachine)
}

func mapVirtualMachine(vm *armcompute.VirtualMachine) (AssetObservation, error) {
	if vm == nil {
		return AssetObservation{}, fmt.Errorf("cannot map virtual machine: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(vm.ID),
		vm.Name,
		vm.Location,
		vm.Tags,
		"virtual machine",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: virtualMachineConfiguration(vm, identity.group),
		SchemaVersion: VirtualMachineSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func virtualMachineConfiguration(vm *armcompute.VirtualMachine, group string) VirtualMachineConfiguration {
	return VirtualMachineConfiguration{
		VMSize:              virtualMachineSize(vm),
		ProvisioningState:   virtualMachineState(vm),
		OSType:              virtualMachineOS(vm),
		ResourceGroup:       group,
		NetworkInterfaceIDs: virtualMachineNICs(vm),
	}
}

func virtualMachineSize(vm *armcompute.VirtualMachine) string {
	if vm.Properties == nil || vm.Properties.HardwareProfile == nil {
		return ""
	}

	return azureEnum(vm.Properties.HardwareProfile.VMSize)
}

func virtualMachineState(vm *armcompute.VirtualMachine) string {
	if vm.Properties == nil {
		return ""
	}

	return azureString(vm.Properties.ProvisioningState)
}

func virtualMachineOS(vm *armcompute.VirtualMachine) string {
	if vm.Properties == nil || vm.Properties.StorageProfile == nil || vm.Properties.StorageProfile.OSDisk == nil {
		return ""
	}

	return azureEnum(vm.Properties.StorageProfile.OSDisk.OSType)
}

func virtualMachineNICs(vm *armcompute.VirtualMachine) []string {
	ids := make([]string, 0)
	if vm.Properties == nil || vm.Properties.NetworkProfile == nil {
		return ids
	}

	for _, nic := range vm.Properties.NetworkProfile.NetworkInterfaces {
		if nic == nil || nic.ID == nil || *nic.ID == "" {
			continue
		}

		ids = append(ids, *nic.ID)
	}

	return ids
}

// ListManagedDisks lists Microsoft.Compute/disks in the session's
// subscription. Snapshots are a different ARM type and are not returned.
func ListManagedDisks(ctx context.Context, session *azure.Session) ([]AssetObservation, error) {
	if err := requireAzureSubscription(session, "managed disks"); err != nil {
		return nil, err
	}

	client, err := armcompute.NewDisksClient(
		session.AccountID(),
		session.TokenCredential(),
		session.ARMClientOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot list managed disks: %w", err)
	}

	pager := client.NewListPager(nil)

	listed, err := listAzurePages(
		ctx,
		"managed disks",
		pager.More,
		func(ctx context.Context) ([]*armcompute.Disk, error) {
			page, err := pager.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			return page.Value, nil
		},
	)
	if err != nil {
		return nil, err
	}

	return mapAzureList(listed, mapManagedDisk)
}

func mapManagedDisk(disk *armcompute.Disk) (AssetObservation, error) {
	if disk == nil {
		return AssetObservation{}, fmt.Errorf("cannot map managed disk: missing resource id")
	}

	identity, err := azureIdentityFrom(
		azureString(disk.ID),
		disk.Name,
		disk.Location,
		disk.Tags,
		"managed disk",
	)
	if err != nil {
		return AssetObservation{}, err
	}

	return AssetObservation{
		ExternalID:    identity.id,
		Name:          identity.name,
		Region:        identity.region,
		Configuration: managedDiskConfiguration(disk, identity.group),
		SchemaVersion: ManagedDiskSchemaVersion,
		Tags:          identity.tags,
	}, nil
}

func managedDiskConfiguration(disk *armcompute.Disk, group string) ManagedDiskConfiguration {
	return ManagedDiskConfiguration{
		SKU:           managedDiskSKU(disk),
		SizeGB:        managedDiskSize(disk),
		DiskState:     managedDiskState(disk),
		OSType:        managedDiskOS(disk),
		ResourceGroup: group,
	}
}

func managedDiskSKU(disk *armcompute.Disk) string {
	if disk.SKU == nil {
		return ""
	}

	return azureEnum(disk.SKU.Name)
}

func managedDiskSize(disk *armcompute.Disk) int64 {
	if disk.Properties == nil {
		return 0
	}

	return azureInt32(disk.Properties.DiskSizeGB)
}

func managedDiskState(disk *armcompute.Disk) string {
	if disk.Properties == nil {
		return ""
	}

	return azureEnum(disk.Properties.DiskState)
}

func managedDiskOS(disk *armcompute.Disk) string {
	if disk.Properties == nil {
		return ""
	}

	return azureEnum(disk.Properties.OSType)
}
