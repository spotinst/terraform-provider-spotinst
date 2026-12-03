---
layout: "spotinst"
page_title: "Spotinst: ocean_aks_np_virtual_node_group"
subcategory: "Ocean"
description: |-
  Provides a Spotinst Ocean Virtual Node Group resource using AKS.
---

# spotinst\_ocean\_aks\_np\_virtual_node_group

Manages a Spotinst Ocean AKS Virtual Node Groups resource.

## Example Usage

```hcl
resource "spotinst_ocean_aks_np_virtual_node_group" "example" {
  
  name  = "testVng"

  ocean_id = "o-134abcd"

  // --- autoscale ----------------------------------------------------------------
  auto_headroom_percentage = 5
  headrooms {
    cpu_per_unit    = 1024
    memory_per_unit = 512
    gpu_per_unit    = 0
    num_of_units    = 2
  }
  // ----------------------------------------------------------------------------
  
  availability_zones = [
    "1",
    "2",
    "3"
  ]
  
  labels ={
    key   = "env"
    value = "test"
  }
  
  // --- nodeCountLimits ----------------------------------------------------
  
  min_count = 1
  max_count = 100
  
  // -------------------------------------------------------------------------

  // --- nodePoolProperties --------------------------------------------------
  
  max_pods_per_node     = 30
  enable_node_public_ip = true
  encryption_at_host    = true
  os_disk_size_gb       = 30
  os_disk_type          = "Managed"

  dynamic_volume_size {
    base_size              = 50
    resource               = "CPU"
    size_per_resource_unit = 20
  }
  
  os_type               = "Linux"
  os_sku                = "Ubuntu"
  kubernetes_version    = "1.26"
  pod_subnet_ids       = ["/subscriptions/123456-1234-1234-1234-123456789/resourceGroups/ExampleResourceGroup/providers/Microsoft.Network/virtualNetworks/ExampleVirtualNetwork/subnets/default"]
  vnet_subnet_ids       = ["/subscriptions/123456-1234-1234-1234-123456789/resourceGroups/ExampleResourceGroup/providers/Microsoft.Network/virtualNetworks/ExampleVirtualNetwork/subnets/default"]
  linux_os_config {
    sysctls {
      vm_max_map_count = 79550
    }
  }

  // --------------------------------------------------------------------------
  
  // --- LocalDnsProfile --------------------------------------------------

  local_dns_profile {
    mode = "Required"
    vnet_dns_overrides {
      zone                            = "."
      query_logging                   = "Error"
      protocol                        = "PreferUDP"
      forward_destination             = "VnetDNS"
      forward_policy                  = "Sequential"
      max_concurrent                  = 1000
      cache_duration_in_seconds       = 3600
      serve_stale_duration_in_seconds = 3600
      serve_stale                     = "Immediate"
    }
    vnet_dns_overrides {
      zone                            = "cluster.local"
      query_logging                   = "Error"
      protocol                        = "ForceTCP"
      forward_destination             = "ClusterCoreDNS"
      forward_policy                  = "Sequential"
      max_concurrent                  = 1000
      cache_duration_in_seconds       = 3600
      serve_stale_duration_in_seconds = 3600
      serve_stale                     = "Immediate"
    }
    kube_dns_overrides {
      zone                            = "."
      query_logging                   = "Error"
      protocol                        = "PreferUDP"
      forward_destination             = "ClusterCoreDNS"
      forward_policy                  = "Sequential"
      max_concurrent                  = 1000
      cache_duration_in_seconds       = 3600
      serve_stale_duration_in_seconds = 3600
      serve_stale                     = "Immediate"
    }
    kube_dns_overrides {
      zone                            = "cluster.local"
      query_logging                   = "Error"
      protocol                        = "ForceTCP"
      forward_destination             = "ClusterCoreDNS"
      forward_policy                  = "Sequential"
      max_concurrent                  = 1000
      cache_duration_in_seconds       = 3600
      serve_stale_duration_in_seconds = 3600
      serve_stale                     = "Immediate"
    }
  }
  // ----------------------------------------------------------------------

  // --- strategy -------------------------------------------------------------
  
  spot_percentage             = 50
  fallback_to_ondemand        = true
  draining_timeout            = 600
  should_utilize_commitments  = true
  restrict_scale_down         = true
  orientation                 = "cost"

  // ---------------------------------------------------------------------------

  taints {
    key    = "taintKey"
    value  = "taintValue"
    effect = "NoSchedule"
  }

  tags ={
    tagKey   = "env"
    tagValue   = "staging"
  }
  // --- vmSizes ---------------------------------------------------------------
  
  filters {
    min_vcpu               = 2
    max_vcpu               = 16
    min_memory_gib         = 8
    max_memory_gib         = 128
    architectures          = ["x86_64", "arm64"]
    series                 = ["D v3", "Dds_v4", "Dsv2"]
    exclude_series         = ["Av2", "A", "Bs", "D", "E"]
    accelerated_networking = "Enabled"
    disk_performance       = "Premium"
    min_gpu                = 1
    max_gpu                = 2
    min_nics               = 1
    vm_types               = ["generalPurpose", "GPU"]
    min_disk               = 1
    gpu_types              = ["nvidia-tesla-t4"]
  }

  preferred_vm_sizes = ["Standard_D4s_v3", "Standard_D8s_v3"]
  
  // ----------------------------------------------------------------------------
  
  // --- scheduling -------------------------------------------------------------
  
  scheduling {
    shutdown_hours {
      is_enabled   = true
      time_windows = [
        "Fri:15:30-Sat:20:30", 
        "Sun:08:30-Mon:08:30",
      ]
    }
  }
  
  // ----------------------------------------------------------------------------
}
```

```
output "vng_id" {
  value = spotinst_ocean_aks_np_virtual_node_group.example.id
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required) Enter a name for the virtual node group.
* `ocean_id` - (Required) The Ocean cluster identifier. Required for Launch Spec creation.
* `headrooms` - (Optional) Specify the custom headroom per VNG. Provide a list of headroom objects.
  * `cpu_per_unit` - (Optional) Configure the number of CPUs to allocate the headroom. CPUs are denoted in millicores, where 1000 millicores = 1 vCPU.
  * `memory_per_unit` - (Optional) Configure the amount of memory (MiB) to allocate the headroom.
  * `gpu_per_unit` - (Optional) Amount of GPU to allocate for headroom unit.
  * `num_of_units` - (Optional) The number of units to retain as headroom, where each unit has the defined headroom CPU and memory.
* `auto_headroom_percentage` - (Optional) Optionally set a number between `[0 .. 200]` to control the percentage of VNG resources dedicated to automatic headroom.
* `availability_zones` - (Optional) An Array holding Availability Zones, this configures the availability zones the Ocean may launch instances in per VNG.
* `labels` - (Optional) An array of labels to add to the virtual node group.Only custom user labels are allowed, and not Kubernetes built-in labels or Spot internal labels.
  * `key` - (Required) Set label key. The following are not allowed: ["kubernetes.azure.com/agentpool", "kubernetes.io/arch", "kubernetes.io/os", "node.kubernetes.io/instance-type", "topology.kubernetes.io/region", "topology.kubernetes.io/zone", "kubernetes.azure.com/cluster", "kubernetes.azure.com/mode", "kubernetes.azure.com/role", "kubernetes.azure.com/scalesetpriority", "kubernetes.io/hostname", "kubernetes.azure.com/storageprofile", "kubernetes.azure.com/storagetier", "kubernetes.azure.com/instance-sku", "kubernetes.azure.com/node-image-version", "kubernetes.azure.com/subnet", "kubernetes.azure.com/vnet", "kubernetes.azure.com/ppg", "kubernetes.azure.com/encrypted-set", "kubernetes.azure.com/accelerator", "kubernetes.azure.com/fips_enabled", "kubernetes.azure.com/os-sku"]
  * `value` - (Required) Set label value.
* `max_count` - (Optional, Default: 1000) Maximum node count limit.
* `min_count` - (Optional, Default: 0) Minimum node count limit.
* `enable_node_public_ip` - (Optional) Enable node public IP.
* `encryption_at_host` - (Optional, Default: `false`) Whether to enable host-based encryption for nodes. When set to `true`, use `vmSizes.preferredVmSizes` to provide compatible VM sizes. **Important:** This setting is immutable at the Azure infrastructure level once nodes are launched. Changing this value requires a roll operation for new nodes to reflect the updated configuration.
* `max_pods_per_node` - (Optional) The maximum number of pods per node in the node pools.
* `os_disk_size_gb` - (Optional) The size of the OS disk in GB.
* `os_disk_type` - (Optional, Enum:`"Managed" ,"Ephemeral"`) The type of the OS disk.
* `dynamic_volume_size` - (Optional) Set OS disk size dynamically based on VM vCPU count using `baseSize + vCPU * sizePerResourceUnit`. Requires `os_disk_type = "Managed"`; use instead of `os_disk_size_gb`. The resolved OS disk size cannot exceed 2048 GB.
  * `base_size` - (Required) Initial OS disk size in GB. Must meet the minimum for the selected OS type: `32` GB for Linux or `128` GB for Windows. Must be `>= 1`.
  * `resource` - (Required) The resource used to calculate additional OS disk size. Allowed `"CPU"`.
  * `size_per_resource_unit` - (Required) Additional OS disk size in GB per vCPU. For example, with baseSize=50 and sizePerResourceUnit=20, a 2-vCPU VM gets a 90 GB OS disk. Must be `>= 1`.
* `os_type` - (Optional) The OS type of the OS disk. Can't be modified once set.
* `os_sku` - (Optional, Enum: `"Ubuntu", "Windows2019", "Windows2022", "AzureLinux", "CBLMariner"`) The OS SKU of the OS type. Must correlate with the os type.
* `kubernetes_version` - (Optional) The desired Kubernetes version of the launched nodes. In case the value is null, the Kubernetes version of the control plane is used.
* `pod_subnet_ids` - (Optional) The IDs of subnets in an existing VNet into which to assign pods in the cluster (requires azure network-plugin).
* `vnet_subnet_ids` - (Optional) The IDs of subnets in an existing VNet into which to assign nodes in the cluster (requires azure network-plugin).
* `linux_os_config` - (Optional) Custom Linux OS configuration.
  * `sysctls` - (Optional) System Controls
    * `vm_max_map_count` - (Optional) Maximum number of memory map areas a process may have. Can be configured only if OS type is Linux.
* `fallback_to_ondemand` - (Optional) If no spot instance markets are available, enable Ocean to launch on-demand instances instead.
* `draining_timeout` - (Optional) Time in seconds to allow the node to drain before it is terminated. The parameter value will be in range `[300-3600]`.
* `local_dns_profile` - (Optional) Local DNS profile configuration for the node pool. Requires VM sizes with at least 4 vCPUs and Linux (Ubuntu 22.04+ or Azure Linux) OS. See: [AKS Local DNS Custom Field](https://learn.microsoft.com/en-us/azure/aks/localdns-custom).
  * `mode` - (Required) The LocalDNS mode. Required when localDnsProfile is configured. Allowed values: `"Required"`, `"Preferred"`, `"Disabled"`.
  * `vnet_dns_overrides` - (Optional) Per-zone DNS override configuration for VNet DNS resolution. Keys are DNS zone names (`"."` or `"cluster.local"`).
    * `zone` - (Required) The DNS zone name this override applies to (`"."`, `"cluster.local"`).
    * `query_logging` - (Optional) Define the logging level for DNS queries. Allowed values: `"Error"`, `"Log"`.
    * `protocol` - (Optional) Sets the protocol used for DNS queries (UDP/TCP preference). Allowed values: `"PreferUDP"`, `"ForceTCP"`.
    * `forward_destination` - (Optional) Specifies the DNS server to forward queries to. Allowed values:  `"VnetDNS"`, `"ClusterCoreDNS"`.
    * `forward_policy` - (Optional) Determines the policy to use when selecting the upstream DNS server. Allowed values:  `"Sequential"`, `"RoundRobin"`, `"Random"`.
    * `max_concurrent` - (Optional) Maximum number of concurrent DNS queries handled by LocalDNS.
    * `cache_duration_in_seconds` - (Optional) Maximum TTL (Time To Live) in seconds for which DNS responses are cached.
    * `serve_stale_duration_in_seconds` - (Optional) Duration (in seconds) to serve stale DNS responses if upstream is unavailable.
    * `serve_stale` - (Optional) Policy for serving stale DNS responses during upstream failures. Allowed values: `"Immediate"`, `"Verify"`, `"Disabled"`.
  * `kube_dns_overrides` - (Optional) Per-zone DNS override configuration for kube-dns/CoreDNS resolution. Keys are DNS zone names (e.g. `"."` or `"cluster.local"`) and all values are same as `vnet_dns_overrides`.
* `spot_percentage` - (Optional) Percentage of spot VMs to maintain.
* `should_utilize_commitments` - (Optional, Default: `false`) Determines whether to utilize any existing Azure Savings Plans or Reserved Instances associated with the subscription for On-Demand VMs.
* `orientation` - (Optional, Default: `"cost"`) Controls and manages optimization priorities. Valid values: `"cost"`, `"availability"`.
* `restrict_scale_down` - (Optional, Default: `false`) When set to `true`, nodes in this VNG will be protected from scale-down as long as they have reschedulable workloads running.
* `tag` - (Optional) A maximum of 10 unique key-value pairs for VM tags in the virtual node group.
    * `key` - (Optional) Tag key for VMs in the cluster.
    * `value` - (Optional) Tag value for VMs in the cluster.
* `taints` - (Optional) Add taints to a virtual node group.
    * `key` - (Optional) Set taint key. The following are not allowed: "kubernetes.azure.com/scalesetpriority".
    * `value` - (Optional) Set taint value.
    * `effect` - (Optional, Enum: `"NoSchedule", "PreferNoSchedule", "NoExecute", "PreferNoExecute"`) Set taint effect.
* `filters` - (Optional) Filters for the VM sizes that can be launched from the virtual node group.
    * `architectures` - (Optional, Enum `"x86_64", "intel64", "amd64", "arm64"`) The filtered vm sizes will support at least one of the architectures from this list. x86_64 includes both intel64 and amd64.
    * `max_memory_gib` - (Optional) Maximum amount of Memory (GiB).
    * `max_vcpu` - (Optional) Maximum number of vcpus available.
    * `min_memory_gib` - (Optional) Minimum amount of Memory (GiB).
    * `min_vcpu` - (Optional) Minimum number of vcpus available.
    * `series` - (Optional) Vm sizes belonging to a series from the list will be available for scaling.
    * `exclude_series` - (Optional) Vm sizes belonging to a series from the list will not be available for scaling.
    * `accelerated_networking` - (Optional, Enum `"Enabled", "Disabled"`) In case acceleratedNetworking is set to Enabled, accelerated networking applies only to the VM that enables it.
    * `disk_performance` - (Optional, Enum `"Standard", "Premium"`) The filtered vm sizes will support at least one of the classes from this list.
    * `min_gpu` - (Optional) Minimum number of GPUs available.
    * `max_gpu` - (Optional) Maximum number of GPUs available.
    * `min_nics` - (Optional) Minimum number of network interfaces.
    * `min_disk` - (Optional) Minimum number of data disks available.
    * `vm_types` - (Optional, Enum `"generalPurpose", "memoryOptimized", "computeOptimized", "highPerformanceCompute", "storageOptimized", "GPU"`) The filtered vm types will belong to one of the vm types from this list.
    * `gpu_types` - (Optional, Enum `"nvidia-tesla-v100", "amd-radeon-instinct-mi25", "nvidia-a10", "nvidia-tesla-a100", "nvidia-tesla-k80", "nvidia-tesla-m60", "nvidia-tesla-p100", "nvidia-tesla-p40", "nvidia-tesla-t4", "nvidia-tesla-h100"`) The filtered gpu types will belong to one of the gpu types from this list.
* `preferred_vm_sizes` - (Optional) Preferred VM sizes for this virtual node group. Used when nodePoolProperties.encryptionAtHost is true to constrain launches to compatible sizes.
* `scheduling`- (Optional) An object used to specify times when the virtual node group will turn off all its node pools. Once the shutdown time will be over, the virtual node group will return to its previous state.
  * `shutdown_hours` - (Optional) An object used to specify times that the nodes in the virtual node group will be stopped.
    * `is_enabled` - (Optional) Flag to enable or disable the shutdown hours mechanism. When `false`, the mechanism is deactivated, and the virtual node gorup remains in its current state.
    * `time_windows` - (Optional) The times that the shutdown hours will apply. Required if isEnabled is true.

      <a id="update-policy"></a>
## Update Policy

* `update_policy` - (Optional)
  * `should_roll` - (Required) If set to true along with the vng update, roll will be triggered.
  * `conditioned_roll` - (Optional, Default: false) Spot will perform a cluster Roll in accordance with a relevant modification of the cluster’s settings. When set to true , only specific changes in the cluster’s configuration will trigger a cluster roll (such as availability_zones, max_pods_per_node, enable_node_public_ip, os_disk_size_gb, os_disk_type, os_sku, kubernetes_version, vnet_subnet_ids, pod_subnet_ids, labels, taints and tags).
  * `roll_config` - (Optional) While used, you can control whether the group should perform a deployment after an update to the configuration.
    * `batch_min_healthy_percentage` - (Optional, Default: 50) Indicates the threshold of minimum healthy nodes in single batch. If the amount of healthy nodes in single batch is under the threshold, the roll will fail. If exists, the parameter value will be in range of 1-100. In case of null as value, the default value in the backend will be 50%. Value of param should represent the number in percentage (%) of the batch.
    * `batch_size_percentage` - (Optional) Value as a percent to set the size of a batch in a roll. Valid values are 0-100. In case of null as value, the default value in the backend will be 20%.
    * `comment` - (Optional) Add a comment description for the roll. The comment is limited to 256 chars and optional.
    * `respect_pdb` - (Optional, Default: true) During the roll, if the parameter is set to true we honor PDB during the nodes replacement.
    * `respect_restrict_scale_down` - (Optional, Default: false) During the roll, if the parameter is set to true we honor Restrict Scale Down label during the nodes replacement.
    * `node_pool_names` - (Optional) List of node pools to be rolled. Each node pool name is a string. nodePoolNames can be null, and cannot be used together with nodeNames and vngIds.
    * `node_names` - (Optional) List of node names to be rolled. Each identifier is a string. nodeNames can be null, and cannot be used together with nodePoolNames and vngIds.
    * `vng_ids` - (Optional) List of virtual node group identifiers to be rolled. Each identifier is a string. vngIds can be null, and cannot be used together with nodeNames and nodePoolNames.
```hcl
update_policy {
  should_roll = false
  conditioned_roll = true

  roll_config {
    vng_ids = ["ols-12345"]
    batch_size_percentage = 25
    batch_min_healthy_percentage = 100
    respect_pdb = true
  }
}
```