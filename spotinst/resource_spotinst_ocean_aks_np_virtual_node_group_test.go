package spotinst

import (
	"context"
	"fmt"
	"log"
	"testing"

	"github.com/spotinst/spotinst-sdk-go/service/ocean/providers/azure_np"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/spotinst/spotinst-sdk-go/spotinst"
	"github.com/spotinst/terraform-provider-spotinst/spotinst/commons"
)

func createOceanAKSNPVirtualNodeGroupResource(oceanID string) string {
	return fmt.Sprintf("%v.%v", string(commons.OceanAKSNPVirtualNodeGroupResourceName), oceanID)
}

func testOceanAKSNPVirtualNodeGroupDestroy(s *terraform.State) error {
	client := testAccProviderAzure.Meta().(*Client)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != string(commons.OceanAKSNPVirtualNodeGroupResourceName) {
			continue
		}

		input := &azure_np.ReadVirtualNodeGroupInput{VirtualNodeGroupID: spotinst.String(rs.Primary.ID)}
		resp, err := client.ocean.CloudProviderAzureNP().ReadVirtualNodeGroup(context.Background(), input)

		if err == nil && resp != nil && resp.VirtualNodeGroup != nil {
			return fmt.Errorf("Virtual Node Group still exists")
		}
	}

	return nil
}

func testCheckOceanAKSNPVirtualNodeGroupAttributes(virtualNodeGroup *azure_np.VirtualNodeGroup, expectedID string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		if spotinst.StringValue(virtualNodeGroup.OceanID) != expectedID {
			return fmt.Errorf("bad content: %v", virtualNodeGroup.OceanID)
		}
		return nil
	}
}

func testCheckOceanAKSNPVirtualNodeGroupExists(virtualNodeGroup *azure_np.VirtualNodeGroup, resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no resource ID is set")
		}
		client := testAccProviderAzure.Meta().(*Client)
		input := &azure_np.ReadVirtualNodeGroupInput{VirtualNodeGroupID: spotinst.String(rs.Primary.ID)}
		resp, err := client.ocean.CloudProviderAzureNP().ReadVirtualNodeGroup(context.Background(), input)
		if err != nil {
			return err
		}
		if spotinst.StringValue(resp.VirtualNodeGroup.ID) != rs.Primary.Attributes["id"] {
			return fmt.Errorf("Virtual Node Group not found: %+v,\n %+v\n", resp.VirtualNodeGroup, rs.Primary.Attributes)
		}
		*virtualNodeGroup = *resp.VirtualNodeGroup
		return nil
	}
}

type AKSNPVirtualNodeGroupConfigMetadata struct {
	provider             string
	vngResourceName      string
	updateBaselineFields bool
}

func createOceanAKSNPVirtualNodeGroupTerraform(vngcm *AKSNPVirtualNodeGroupConfigMetadata, formatToUse string) string {
	if vngcm == nil {
		return ""
	}

	if vngcm.provider == "" {
		vngcm.provider = "azure"
	}

	template :=
		`provider "azure" {
	 token   = "fake"
	 account = "fake"
	}
	`

	format := formatToUse

	if vngcm.updateBaselineFields {
		template += fmt.Sprintf(format,
			vngcm.vngResourceName,
			vngcm.provider,
		)
	} else {
		template += fmt.Sprintf(format,
			vngcm.vngResourceName,
			vngcm.provider,
		)
	}

	log.Printf("Terraform LaunchSpec template:\n%v", template)

	return template
}

// region OceanAKSNPVirtualNodeGroup: Baseline
func TestAccSpotinstOceanAKSNPVirtualNodeGroup_Baseline(t *testing.T) {
	vngResourceName := "test-aks-vng"
	resourceName := createOceanAKSNPVirtualNodeGroupResource(vngResourceName)

	var virtualNodeGroup azure_np.VirtualNodeGroup
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t, "azure") },
		Providers:    TestAccProviders,
		CheckDestroy: testOceanAKSNPVirtualNodeGroupDestroy,

		Steps: []resource.TestStep{
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testBaselineOceanAKSNPVirtualNodeGroup_Create),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", "testVng"),
					resource.TestCheckResourceAttr(resourceName, "ocean_id", "o-751eaa33"),
					resource.TestCheckResourceAttr(resourceName, "min_count", "1"),
					resource.TestCheckResourceAttr(resourceName, "max_count", "100"),
					resource.TestCheckResourceAttr(resourceName, "max_pods_per_node", "30"),
					resource.TestCheckResourceAttr(resourceName, "enable_node_public_ip", "true"),
					resource.TestCheckResourceAttr(resourceName, "encryption_at_host", "true"),
					resource.TestCheckResourceAttr(resourceName, "os_disk_size_gb", "32"),
					resource.TestCheckResourceAttr(resourceName, "os_disk_type", "Managed"),
					resource.TestCheckResourceAttr(resourceName, "os_type", "Linux"),
					resource.TestCheckResourceAttr(resourceName, "os_sku", "Ubuntu"),
					resource.TestCheckResourceAttr(resourceName, "kubernetes_version", "1.31"),
					resource.TestCheckResourceAttr(resourceName, "spot_percentage", "50"),
					resource.TestCheckResourceAttr(resourceName, "fallback_to_ondemand", "false"),
					resource.TestCheckResourceAttr(resourceName, "should_utilize_commitments", "false"),
					resource.TestCheckResourceAttr(resourceName, "orientation", "cost"),
					resource.TestCheckResourceAttr(resourceName, "restrict_scale_down", "true"),
					//resource.TestCheckResourceAttr(resourceName, "vnet_subnet_ids.#", "1"),
					//resource.TestCheckResourceAttr(resourceName, "vnet_subnet_ids.0", "/subscriptions/a9e813ad-f18b-4ad2-9dbc-5c6df28e9cb8/resourceGroups/AutomationResourceGroup/providers/Microsoft.Network/virtualNetworks/Automation-VirtualNetwork/subnets/default"),
					resource.TestCheckResourceAttr(resourceName, "availability_zones.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "availability_zones.0", "1"),
					resource.TestCheckResourceAttr(resourceName, "availability_zones.1", "2"),
					resource.TestCheckResourceAttr(resourceName, "preferred_vm_sizes.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "preferred_vm_sizes.0", "Standard_D4s_v3"),
					resource.TestCheckResourceAttr(resourceName, "preferred_vm_sizes.1", "Standard_D8s_v3"),
					resource.TestCheckResourceAttr(resourceName, "linux_os_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "linux_os_config.0.sysctls.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "linux_os_config.0.sysctls.0.vm_max_map_count", "79550"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.mode", "Required"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.zone", "."),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.query_logging", "Error"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.protocol", "PreferUDP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.forward_destination", "VnetDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.forward_policy", "Sequential"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.max_concurrent", "1000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.cache_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.serve_stale_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.serve_stale", "Immediate"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.zone", "cluster.local"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.query_logging", "Error"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.protocol", "PreferUDP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.forward_destination", "VnetDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.forward_policy", "Sequential"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.max_concurrent", "1000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.cache_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.serve_stale_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.serve_stale", "Immediate"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.zone", "."),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.query_logging", "Error"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.protocol", "PreferUDP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.forward_destination", "VnetDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.forward_policy", "Sequential"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.max_concurrent", "1000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.cache_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.serve_stale_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.serve_stale", "Immediate"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.zone", "cluster.local"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.query_logging", "Error"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.protocol", "PreferUDP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.forward_destination", "VnetDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.forward_policy", "Sequential"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.max_concurrent", "1000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.cache_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.serve_stale_duration_in_seconds", "3600"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.serve_stale", "Immediate"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testBaselineOceanAKSNPVirtualNodeGroup_Update),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", "testVngUpdated"),
					resource.TestCheckResourceAttr(resourceName, "min_count", "2"),
					resource.TestCheckResourceAttr(resourceName, "max_count", "150"),
					resource.TestCheckResourceAttr(resourceName, "max_pods_per_node", "50"),
					resource.TestCheckResourceAttr(resourceName, "enable_node_public_ip", "false"),
					resource.TestCheckResourceAttr(resourceName, "encryption_at_host", "false"),
					resource.TestCheckResourceAttr(resourceName, "os_disk_size_gb", "64"),
					resource.TestCheckResourceAttr(resourceName, "kubernetes_version", "1.31"),
					resource.TestCheckResourceAttr(resourceName, "spot_percentage", "100"),
					resource.TestCheckResourceAttr(resourceName, "fallback_to_ondemand", "true"),
					resource.TestCheckResourceAttr(resourceName, "should_utilize_commitments", "true"),
					resource.TestCheckResourceAttr(resourceName, "orientation", "availability"),
					resource.TestCheckResourceAttr(resourceName, "restrict_scale_down", "false"),
					resource.TestCheckResourceAttr(resourceName, "availability_zones.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "availability_zones.0", "1"),
					resource.TestCheckResourceAttr(resourceName, "availability_zones.1", "2"),
					resource.TestCheckResourceAttr(resourceName, "availability_zones.2", "3"),
					resource.TestCheckResourceAttr(resourceName, "preferred_vm_sizes.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "preferred_vm_sizes.0", "Standard_D4s_v3"),
					resource.TestCheckResourceAttr(resourceName, "linux_os_config.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "linux_os_config.0.sysctls.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "linux_os_config.0.sysctls.0.vm_max_map_count", "79551"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.mode", "Preferred"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.zone", "."),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.query_logging", "Log"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.protocol", "ForceTCP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.forward_destination", "ClusterCoreDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.forward_policy", "RoundRobin"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.max_concurrent", "1500"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.cache_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.serve_stale_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.0.serve_stale", "Verify"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.zone", "cluster.local"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.query_logging", "Log"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.protocol", "ForceTCP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.forward_destination", "ClusterCoreDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.forward_policy", "RoundRobin"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.max_concurrent", "1500"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.cache_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.serve_stale_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.vnet_dns_overrides.1.serve_stale", "Verify"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.zone", "."),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.query_logging", "Log"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.protocol", "ForceTCP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.forward_destination", "ClusterCoreDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.forward_policy", "RoundRobin"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.max_concurrent", "1500"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.cache_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.serve_stale_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.0.serve_stale", "Verify"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.zone", "cluster.local"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.query_logging", "Log"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.protocol", "ForceTCP"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.forward_destination", "ClusterCoreDNS"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.forward_policy", "RoundRobin"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.max_concurrent", "1500"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.cache_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.serve_stale_duration_in_seconds", "4000"),
					resource.TestCheckResourceAttr(resourceName, "local_dns_profile.0.kube_dns_overrides.1.serve_stale", "Verify"),
				),
			},
		},
	})
}

const testBaselineOceanAKSNPVirtualNodeGroup_Create = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  availability_zones = [
    "1",
    "2"
  ]

  // --- nodeCountLimits ----------------------------------------------------

  min_count = 1
  max_count = 100

  // --- nodePoolProperties --------------------------------------------------

  max_pods_per_node     = 30
  enable_node_public_ip = true
  encryption_at_host    = true
  os_disk_size_gb       = 32
  os_disk_type          = "Managed"
  os_type               = "Linux"
  os_sku                = "Ubuntu"
  kubernetes_version    = "1.31"
  //vnet_subnet_ids       = ["/subscriptions/a9e813ad-f18b-4ad2-9dbc-5c6df28e9cb8/resourceGroups/AutomationResourceGroup/providers/Microsoft.Network/virtualNetworks/Automation-VirtualNetwork/subnets/default"]
  linux_os_config {
   sysctls {
     vm_max_map_count = 79550
   }
  }
  // --- strategy -------------------------------------------------------------

  spot_percentage            = 50
  fallback_to_ondemand       = false
  draining_timeout           = 300
  should_utilize_commitments = false
  orientation                = "cost"
  restrict_scale_down        = true

  // ---------------------------------------------------------------------------
  
// --- Local DNS Profile ---------------------------------------------------------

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
      protocol                        = "PreferUDP"
      forward_destination             = "VnetDNS"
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
      forward_destination             = "VnetDNS"
      forward_policy                  = "Sequential"
      max_concurrent                  = 1000
      cache_duration_in_seconds       = 3600
      serve_stale_duration_in_seconds = 3600
      serve_stale                     = "Immediate"
    }

    kube_dns_overrides {
      zone                            = "cluster.local"
      query_logging                   = "Error"
      protocol                        = "PreferUDP"
      forward_destination             = "VnetDNS"
      forward_policy                  = "Sequential"
      max_concurrent                  = 1000
      cache_duration_in_seconds       = 3600
      serve_stale_duration_in_seconds = 3600
      serve_stale                     = "Immediate"
    }
  }

  preferred_vm_sizes = ["Standard_D4s_v3", "Standard_D8s_v3"]

}

`

const testBaselineOceanAKSNPVirtualNodeGroup_Update = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVngUpdated"

  ocean_id = "o-751eaa33"

  availability_zones = [
    "1",
    "2",
    "3"
  ]

  // --- nodeCountLimits ----------------------------------------------------

  min_count = 2
  max_count = 150

  // --- nodePoolProperties --------------------------------------------------

  max_pods_per_node     = 50
  enable_node_public_ip = false
  encryption_at_host    = false
  os_disk_size_gb       = 64
  os_disk_type          = "Managed"
  os_type               = "Linux"
  os_sku                = "Ubuntu"
  kubernetes_version    = "1.31"
  //vnet_subnet_ids       = ["/subscriptions/123456-1234-1234-1234-123456789/resourceGroups/ExampleResourceGroup/providers/Microsoft.Network/virtualNetworks/ExampleVirtualNetwork/subnets/default"]
  linux_os_config {
   sysctls {
     vm_max_map_count = 79551
   }
  }
  // --- strategy -------------------------------------------------------------

  spot_percentage            = 100
  fallback_to_ondemand       = true
  draining_timeout           = 900
  should_utilize_commitments = true
  orientation                = "availability"
  restrict_scale_down        = false

  // ---------------------------------------------------------------------------

// --- Local DNS Profile ---------------------------------------------------------
  
  local_dns_profile {
    mode = "Preferred"

    vnet_dns_overrides {
      zone                            = "."
      query_logging                   = "Log"
      protocol                        = "ForceTCP"
      forward_destination             = "ClusterCoreDNS"
      forward_policy                  = "RoundRobin"
      max_concurrent                  = 1500
      cache_duration_in_seconds       = 4000
      serve_stale_duration_in_seconds = 4000
      serve_stale                     = "Verify"
    }

    vnet_dns_overrides {
      zone                            = "cluster.local"
      query_logging                   = "Log"
      protocol                        = "ForceTCP"
      forward_destination             = "ClusterCoreDNS"
      forward_policy                  = "RoundRobin"
      max_concurrent                  = 1500
      cache_duration_in_seconds       = 4000
      serve_stale_duration_in_seconds = 4000
      serve_stale                     = "Verify"
    }

    kube_dns_overrides {
      zone                            = "."
      query_logging                   = "Log"
      protocol                        = "ForceTCP"
      forward_destination             = "ClusterCoreDNS"
      forward_policy                  = "RoundRobin"
      max_concurrent                  = 1500
      cache_duration_in_seconds       = 4000
      serve_stale_duration_in_seconds = 4000
      serve_stale                     = "Verify"
    }

    kube_dns_overrides {
      zone                            = "cluster.local"
      query_logging                   = "Log"
      protocol                        = "ForceTCP"
      forward_destination             = "ClusterCoreDNS"
      forward_policy                  = "RoundRobin"
      max_concurrent                  = 1500
      cache_duration_in_seconds       = 4000
      serve_stale_duration_in_seconds = 4000
      serve_stale                     = "Verify"
    }
  }

  preferred_vm_sizes = ["Standard_D4s_v3"]

}

`

// endregion

// region OceanAKSNPVirtualNodeGroup: Headrooms
func TestAccSpotinstOceanAKSNPVirtualNodeGroup_Headrooms(t *testing.T) {
	vngResourceName := "test-aks-vng"
	resourceName := createOceanAKSNPVirtualNodeGroupResource(vngResourceName)

	var virtualNodeGroup azure_np.VirtualNodeGroup
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t, "azure") },
		Providers:    TestAccProviders,
		CheckDestroy: testOceanAKSNPVirtualNodeGroupDestroy,

		Steps: []resource.TestStep{
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testHeadroomsOceanAKSNPVirtualNodeGroup_Create),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "auto_headroom_percentage", "5"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.cpu_per_unit", "1024"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.memory_per_unit", "512"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.gpu_per_unit", "0"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.num_of_units", "2"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testHeadroomsOceanAKSNPVirtualNodeGroup_Update),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "auto_headroom_percentage", "10"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.cpu_per_unit", "1024"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.memory_per_unit", "512"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.gpu_per_unit", "0"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.0.num_of_units", "2"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.1.cpu_per_unit", "2048"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.1.memory_per_unit", "1024"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.1.gpu_per_unit", "2"),
					resource.TestCheckResourceAttr(resourceName, "headrooms.1.num_of_units", "4"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{
					vngResourceName:      vngResourceName,
					updateBaselineFields: true,
				}, testHeadroomsOceanAKSNPVirtualNodeGroup_EmptyFields),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "headrooms.#", "0"),
				),
			},
		},
	})
}

const testHeadroomsOceanAKSNPVirtualNodeGroup_Create = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  auto_headroom_percentage = 5
  headrooms {
    cpu_per_unit    = 1024
    memory_per_unit = 512
    gpu_per_unit    = 0
    num_of_units    = 2
  }

}

`

const testHeadroomsOceanAKSNPVirtualNodeGroup_Update = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  auto_headroom_percentage = 10
  headrooms {
    cpu_per_unit    = 1024
    memory_per_unit = 512
    gpu_per_unit    = 0
    num_of_units    = 2
  }

  headrooms {
    cpu_per_unit    = 2048
    memory_per_unit = 1024
    gpu_per_unit    = 2
    num_of_units    = 4
  }

}

`

const testHeadroomsOceanAKSNPVirtualNodeGroup_EmptyFields = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

}
`

// endregion

// region OceanAKSNPVirtualNodeGroup: DynamicVolumeSize
func TestAccSpotinstOceanAKSNPVirtualNodeGroup_DynamicVolumeSize(t *testing.T) {
	vngResourceName := "test-aks-vng"
	resourceName := createOceanAKSNPVirtualNodeGroupResource(vngResourceName)

	var virtualNodeGroup azure_np.VirtualNodeGroup
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t, "azure") },
		Providers:    TestAccProviders,
		CheckDestroy: testOceanAKSNPVirtualNodeGroupDestroy,

		Steps: []resource.TestStep{
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testDynamicVolumeSizeOceanAKSNPVirtualNodeGroup_Create),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.0.base_size", "50"),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.0.resource", "CPU"),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.0.size_per_resource_unit", "1"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testDynamicVolumeSizeOceanAKSNPVirtualNodeGroup_Update),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.0.base_size", "70"),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.0.resource", "CPU"),
					resource.TestCheckResourceAttr(resourceName, "dynamic_volume_size.0.size_per_resource_unit", "2"),
				),
			},
		},
	})
}

const testDynamicVolumeSizeOceanAKSNPVirtualNodeGroup_Create = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  dynamic_volume_size {
    base_size              = 50
    resource               = "CPU"
    size_per_resource_unit = 1
  }

}
`

const testDynamicVolumeSizeOceanAKSNPVirtualNodeGroup_Update = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  dynamic_volume_size {
    base_size              = 70
    resource               = "CPU"
    size_per_resource_unit = 2
  }

}
`

// endregion

// region OceanAKSNPVirtualNodeGroup: Taints
func TestAccSpotinstOceanAKSNPVirtualNodeGroup_Taints(t *testing.T) {
	vngResourceName := "test-aks-vng"
	resourceName := createOceanAKSNPVirtualNodeGroupResource(vngResourceName)

	var virtualNodeGroup azure_np.VirtualNodeGroup
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t, "azure") },
		Providers:    TestAccProviders,
		CheckDestroy: testOceanAKSNPVirtualNodeGroupDestroy,

		Steps: []resource.TestStep{
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testTaintsOceanAKSNPVirtualNodeGroup_Create),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "taints.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "taints.0.key", "taintKey1"),
					resource.TestCheckResourceAttr(resourceName, "taints.0.value", "taintValue1"),
					resource.TestCheckResourceAttr(resourceName, "taints.0.effect", "NoExecute"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testTaintsOceanAKSNPVirtualNodeGroup_Update),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "taints.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "taints.0.key", "taintKey1"),
					resource.TestCheckResourceAttr(resourceName, "taints.0.value", "taintValue1"),
					resource.TestCheckResourceAttr(resourceName, "taints.0.effect", "NoExecute"),
					resource.TestCheckResourceAttr(resourceName, "taints.1.key", "taintKey2"),
					resource.TestCheckResourceAttr(resourceName, "taints.1.value", "taintValue2"),
					resource.TestCheckResourceAttr(resourceName, "taints.1.effect", "NoSchedule"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{
					vngResourceName:      vngResourceName,
					updateBaselineFields: true,
				}, testTaintsOceanAKSNPVirtualNodeGroup_EmptyFields),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "taints.#", "0"),
				),
			},
		},
	})
}

const testTaintsOceanAKSNPVirtualNodeGroup_Create = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  taints {
    key    = "taintKey1"
    value  = "taintValue1"
    effect = "NoExecute"
  }

}

`

const testTaintsOceanAKSNPVirtualNodeGroup_Update = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  taints {
    key    = "taintKey1"
    value  = "taintValue1"
    effect = "NoExecute"
  }

  taints {
    key    = "taintKey2"
    value  = "taintValue2"
    effect = "NoSchedule"
  }

}

`

const testTaintsOceanAKSNPVirtualNodeGroup_EmptyFields = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

}
`

// endregion

// region OceanAKSNPVirtualNodeGroup: Filters
func TestAccSpotinstOceanAKSNPVirtualNodeGroup_Filters(t *testing.T) {
	vngResourceName := "test-aks-vng"
	resourceName := createOceanAKSNPVirtualNodeGroupResource(vngResourceName)

	var virtualNodeGroup azure_np.VirtualNodeGroup
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t, "azure") },
		Providers:    TestAccProviders,
		CheckDestroy: testOceanAKSNPVirtualNodeGroupDestroy,

		Steps: []resource.TestStep{
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testFiltersOceanAKSNPVirtualNodeGroup_Create),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "filters.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_vcpu", "2"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.max_vcpu", "16"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_memory_gib", "8"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.max_memory_gib", "16"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.architectures.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.architectures.0", "X86_64"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.series.#", "5"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.series.0", "A"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.series.1", "A v2"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.series.2", "D v3"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.series.3", "Dds_v4"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.series.4", "Dsv2"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.exclude_series.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.exclude_series.0", "E v3"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.exclude_series.1", "Eas_v5"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.exclude_series.2", "Esv3"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.accelerated_networking", "Disabled"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.disk_performance", "Standard"),
					//resource.TestCheckResourceAttr(resourceName, "filters.0.min_gpu", "1"),
					//resource.TestCheckResourceAttr(resourceName, "filters.0.max_gpu", "2"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_nics", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.vm_types.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.vm_types.0", "generalPurpose"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_disk", "1"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testFiltersOceanAKSNPVirtualNodeGroup_Update),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "filters.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_vcpu", "4"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.max_vcpu", "128"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_memory_gib", "4"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.max_memory_gib", "128"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.architectures.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.architectures.0", "AMD64"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.architectures.1", "X86_64"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.accelerated_networking", "Enabled"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.disk_performance", "Premium"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_gpu", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.max_gpu", "8"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_nics", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.vm_types.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.vm_types.0", "GPU"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.vm_types.1", "computeOptimized"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.vm_types.2", "generalPurpose"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.min_disk", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.gpu_types.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "filters.0.gpu_types.0", "nvidia-tesla-v100"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{
					vngResourceName:      vngResourceName,
					updateBaselineFields: true,
				}, testFiltersOceanAKSNPVirtualNodeGroup_EmptyFields),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "filters.#", "0"),
				),
			},
		},
	})
}

const testFiltersOceanAKSNPVirtualNodeGroup_Create = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  filters {
    min_vcpu               = 2
    max_vcpu               = 16
    min_memory_gib         = 8
    max_memory_gib         = 16
    architectures          = ["X86_64"]
    series                 = ["D v3", "Dds_v4", "Dsv2", "A", "A v2"]
    exclude_series         = ["E v3", "Esv3", "Eas_v5"]
    accelerated_networking = "Disabled"
    disk_performance       = "Standard"
    //min_gpu                = 1
    //max_gpu                = 2
    min_nics               = 1
    vm_types               = ["generalPurpose"]
    min_disk               = 1
  }

}

`

const testFiltersOceanAKSNPVirtualNodeGroup_Update = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  filters {
    min_vcpu               = 4
    max_vcpu               = 128
    min_memory_gib         = 4
    max_memory_gib         = 128
    architectures          = ["X86_64","AMD64"]
    accelerated_networking = "Enabled"
    disk_performance       = "Premium"
    min_gpu                = 1
    max_gpu                = 8
    min_nics               = 1
    vm_types               = ["generalPurpose","computeOptimized","GPU"]
    min_disk               = 1
	gpu_types 			   = ["nvidia-tesla-v100"]
  }

}

`

const testFiltersOceanAKSNPVirtualNodeGroup_EmptyFields = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

}
`

// endregion

func TestAccSpotinstOceanAKSNPVirtualNodeGroup_Scheduling(t *testing.T) {
	vngResourceName := "test-aks-vng"
	resourceName := createOceanAKSNPVirtualNodeGroupResource(vngResourceName)

	var virtualNodeGroup azure_np.VirtualNodeGroup
	resource.Test(t, resource.TestCase{
		PreCheck:     func() { testAccPreCheck(t, "azure") },
		Providers:    TestAccProviders,
		CheckDestroy: testOceanAKSNPVirtualNodeGroupDestroy,

		Steps: []resource.TestStep{
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testSchedulingOceanAKSNPVirtualNodeGroup_Create),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "scheduling.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.0.shutdown_hours.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.0.shutdown_hours.0.is_enabled", "false"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{vngResourceName: vngResourceName, updateBaselineFields: true}, testSchedulingOceanAKSNPVirtualNodeGroup_Update),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "scheduling.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.0.shutdown_hours.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.0.shutdown_hours.0.is_enabled", "true"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.0.shutdown_hours.0.time_windows.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.0.shutdown_hours.0.time_windows.0", "Sat:08:00-Sun:08:00"),
				),
			},
			{
				Config: createOceanAKSNPVirtualNodeGroupTerraform(&AKSNPVirtualNodeGroupConfigMetadata{
					vngResourceName:      vngResourceName,
					updateBaselineFields: true,
				}, testSchedulingOceanAKSNPVirtualNodeGroup_EmptyFields),
				Check: resource.ComposeTestCheckFunc(
					testCheckOceanAKSNPVirtualNodeGroupExists(&virtualNodeGroup, resourceName),
					resource.TestCheckResourceAttr(resourceName, "scheduling.#", "0"),
				),
			},
		},
	})
}

const testSchedulingOceanAKSNPVirtualNodeGroup_Create = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

  scheduling {
    shutdown_hours{
      is_enabled   = false
    }
  }

}
`

const testSchedulingOceanAKSNPVirtualNodeGroup_Update = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"
  scheduling {
    shutdown_hours{
      is_enabled   = true
      time_windows = ["Sat:08:00-Sun:08:00"]
    }
  }

}
`

const testSchedulingOceanAKSNPVirtualNodeGroup_EmptyFields = `
resource "` + string(commons.OceanAKSNPVirtualNodeGroupResourceName) + `" "%v" {
  provider = "%v"  

  name  = "testVng"

  ocean_id = "o-751eaa33"

}
`

//endregion
