package ocean_aks_np_virtual_node_group_node_pool_properties

import (
	"fmt"
	"sort"

	"github.com/spotinst/spotinst-sdk-go/service/ocean/providers/azure_np"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/spotinst/spotinst-sdk-go/spotinst"
	"github.com/spotinst/terraform-provider-spotinst/spotinst/commons"
)

func Setup(fieldsMap map[commons.FieldName]*commons.GenericField) {

	fieldsMap[MaxPodsPerNode] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		MaxPodsPerNode,
		&schema.Schema{
			Type:     schema.TypeInt,
			Optional: true,
			Default:  -1,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var value *int = nil
			if virtualNodeGroup != nil && virtualNodeGroup.NodePoolProperties != nil && virtualNodeGroup.NodePoolProperties.MaxPodsPerNode != nil {
				value = virtualNodeGroup.NodePoolProperties.MaxPodsPerNode
			} else {
				value = spotinst.Int(-1)
			}
			if err := resourceData.Set(string(MaxPodsPerNode), spotinst.IntValue(value)); err != nil {
				return fmt.Errorf(string(commons.FailureFieldReadPattern), string(MaxPodsPerNode), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.Get(string(MaxPodsPerNode)).(int); ok && v > -1 {
				virtualNodeGroup.NodePoolProperties.SetMaxPodsPerNode(spotinst.Int(v))
			} else {
				virtualNodeGroup.NodePoolProperties.SetMaxPodsPerNode(nil)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.Get(string(MaxPodsPerNode)).(int); ok && v > -1 {
				virtualNodeGroup.NodePoolProperties.SetMaxPodsPerNode(spotinst.Int(v))
			} else {
				virtualNodeGroup.NodePoolProperties.SetMaxPodsPerNode(nil)
			}
			return nil
		},
		nil,
	)

	fieldsMap[EnableNodePublicIP] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		EnableNodePublicIP,
		&schema.Schema{
			Type:     schema.TypeBool,
			Optional: true,
			//Default:  false,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var value *bool = nil
			if virtualNodeGroup.NodePoolProperties != nil && virtualNodeGroup.NodePoolProperties.EnableNodePublicIP != nil {
				value = virtualNodeGroup.NodePoolProperties.EnableNodePublicIP
			}
			if value != nil {
				if err := resourceData.Set(string(EnableNodePublicIP), spotinst.BoolValue(value)); err != nil {
					return fmt.Errorf(string(commons.FailureFieldReadPattern), string(EnableNodePublicIP), err)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(EnableNodePublicIP)); ok && v != nil {
				publicIp := v.(bool)
				enableIp := spotinst.Bool(publicIp)
				virtualNodeGroup.NodePoolProperties.SetEnableNodePublicIP(enableIp)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var enableIp *bool = nil
			if v, ok := resourceData.GetOkExists(string(EnableNodePublicIP)); ok && v != nil {
				publicIp := v.(bool)
				enableIp = spotinst.Bool(publicIp)
			}
			virtualNodeGroup.NodePoolProperties.SetEnableNodePublicIP(enableIp)
			return nil
		},
		nil,
	)

	fieldsMap[EncryptionAtHost] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		EncryptionAtHost,
		&schema.Schema{
			Type:     schema.TypeBool,
			Optional: true,
			Default:  false,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var value *bool = nil
			if virtualNodeGroup.NodePoolProperties != nil && virtualNodeGroup.NodePoolProperties.EncryptionAtHost != nil {
				value = virtualNodeGroup.NodePoolProperties.EncryptionAtHost
			}
			if value != nil {
				if err := resourceData.Set(string(EncryptionAtHost), spotinst.BoolValue(value)); err != nil {
					return fmt.Errorf(string(commons.FailureFieldReadPattern), string(EncryptionAtHost), err)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(EncryptionAtHost)); ok && v != nil {
				virtualNodeGroup.NodePoolProperties.SetEncryptionAtHost(spotinst.Bool(v.(bool)))
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var encryptionAtHost *bool = nil
			if v, ok := resourceData.GetOkExists(string(EncryptionAtHost)); ok && v != nil {
				encryptionAtHost = spotinst.Bool(v.(bool))
			}
			virtualNodeGroup.NodePoolProperties.SetEncryptionAtHost(encryptionAtHost)
			return nil
		},
		nil,
	)

	fieldsMap[OsDiskSizeGB] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		OsDiskSizeGB,
		&schema.Schema{
			Type:     schema.TypeInt,
			Optional: true,
			Default:  -1,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var value *int = nil
			if virtualNodeGroup != nil && virtualNodeGroup.NodePoolProperties != nil && virtualNodeGroup.NodePoolProperties.OsDiskSizeGB != nil {
				value = virtualNodeGroup.NodePoolProperties.OsDiskSizeGB
			} else {
				value = spotinst.Int(-1)
			}
			if err := resourceData.Set(string(OsDiskSizeGB), spotinst.IntValue(value)); err != nil {
				return fmt.Errorf(string(commons.FailureFieldReadPattern), string(OsDiskSizeGB), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.Get(string(OsDiskSizeGB)).(int); ok && v > 0 {
				virtualNodeGroup.NodePoolProperties.SetOsDiskSizeGB(spotinst.Int(v))
			} else {
				virtualNodeGroup.NodePoolProperties.SetOsDiskSizeGB(nil)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.Get(string(OsDiskSizeGB)).(int); ok && v > 0 {
				virtualNodeGroup.NodePoolProperties.SetOsDiskSizeGB(spotinst.Int(v))
			} else {
				virtualNodeGroup.NodePoolProperties.SetOsDiskSizeGB(nil)
			}
			return nil
		},
		nil,
	)

	fieldsMap[OsDiskType] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		OsDiskType,
		&schema.Schema{
			Type:     schema.TypeString,
			Optional: true,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if err := resourceData.Set(string(OsDiskType), spotinst.StringValue(virtualNodeGroup.NodePoolProperties.OsDiskType)); err != nil {
				return fmt.Errorf(commons.FailureFieldReadPattern, string(OsDiskType), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(OsDiskType)); ok {
				virtualNodeGroup.NodePoolProperties.SetOsDiskType(spotinst.String(v.(string)))
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(OsDiskType)); ok {
				virtualNodeGroup.NodePoolProperties.SetOsDiskType(spotinst.String(v.(string)))
			}
			return nil
		},
		nil,
	)

	fieldsMap[OsType] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		OsType,
		&schema.Schema{
			Type:     schema.TypeString,
			Optional: true,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if err := resourceData.Set(string(OsType), spotinst.StringValue(virtualNodeGroup.NodePoolProperties.OsType)); err != nil {
				return fmt.Errorf(commons.FailureFieldReadPattern, string(OsType), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(OsType)); ok {
				virtualNodeGroup.NodePoolProperties.SetOsType(spotinst.String(v.(string)))
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(OsType)); ok {
				virtualNodeGroup.NodePoolProperties.SetOsType(spotinst.String(v.(string)))
			}
			return nil
		},
		nil,
	)

	fieldsMap[OsSKU] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		OsSKU,
		&schema.Schema{
			Type:     schema.TypeString,
			Optional: true,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if err := resourceData.Set(string(OsSKU), spotinst.StringValue(virtualNodeGroup.NodePoolProperties.OsSKU)); err != nil {
				return fmt.Errorf(commons.FailureFieldReadPattern, string(OsSKU), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(OsSKU)); ok {
				virtualNodeGroup.NodePoolProperties.SetOsSKU(spotinst.String(v.(string)))
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(OsSKU)); ok {
				virtualNodeGroup.NodePoolProperties.SetOsSKU(spotinst.String(v.(string)))
			}
			return nil
		},
		nil,
	)

	fieldsMap[KubernetesVersion] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		KubernetesVersion,
		&schema.Schema{
			Type:     schema.TypeString,
			Optional: true,
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if err := resourceData.Set(string(KubernetesVersion), spotinst.StringValue(virtualNodeGroup.NodePoolProperties.KubernetesVersion)); err != nil {
				return fmt.Errorf(commons.FailureFieldReadPattern, string(KubernetesVersion), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(KubernetesVersion)); ok {
				virtualNodeGroup.NodePoolProperties.SetKubernetesVersion(spotinst.String(v.(string)))
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOkExists(string(KubernetesVersion)); ok {
				virtualNodeGroup.NodePoolProperties.SetKubernetesVersion(spotinst.String(v.(string)))
			}
			return nil
		},
		nil,
	)

	fieldsMap[PodSubnetIDs] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		PodSubnetIDs,
		&schema.Schema{
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Schema{
				Type: schema.TypeString},
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var value []string = nil
			if virtualNodeGroup != nil && virtualNodeGroup.NodePoolProperties != nil {
				value = virtualNodeGroup.NodePoolProperties.PodSubnetIDs
			}
			if err := resourceData.Set(string(PodSubnetIDs), value); err != nil {
				return fmt.Errorf(string(commons.FailureFieldReadPattern), string(PodSubnetIDs), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if value, ok := resourceData.GetOk(string(PodSubnetIDs)); ok {
				if PodSubnetIds, err := expandSubnetList(value); err != nil {
					return err
				} else {
					virtualNodeGroup.NodePoolProperties.SetPodSubnetIDs(PodSubnetIds)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if value, ok := resourceData.GetOk(string(PodSubnetIDs)); ok {
				if PodSubnetIds, err := expandSubnetList(value); err != nil {
					return err
				} else {
					virtualNodeGroup.NodePoolProperties.SetPodSubnetIDs(PodSubnetIds)
				}
			} else {
				virtualNodeGroup.NodePoolProperties.SetPodSubnetIDs(nil)
			}
			return nil
		},
		nil,
	)

	fieldsMap[VnetSubnetIDs] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		VnetSubnetIDs,
		&schema.Schema{
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Schema{
				Type: schema.TypeString},
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var value []string = nil
			if virtualNodeGroup != nil && virtualNodeGroup.NodePoolProperties != nil {
				value = virtualNodeGroup.NodePoolProperties.VnetSubnetIDs
			}
			if err := resourceData.Set(string(VnetSubnetIDs), value); err != nil {
				return fmt.Errorf(string(commons.FailureFieldReadPattern), string(VnetSubnetIDs), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if value, ok := resourceData.GetOk(string(VnetSubnetIDs)); ok {
				if vnetSubnetIds, err := expandSubnetList(value); err != nil {
					return err
				} else {
					virtualNodeGroup.NodePoolProperties.SetVnetSubnetIDs(vnetSubnetIds)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if value, ok := resourceData.GetOk(string(VnetSubnetIDs)); ok {
				if vnetSubnetIds, err := expandSubnetList(value); err != nil {
					return err
				} else {
					virtualNodeGroup.NodePoolProperties.SetVnetSubnetIDs(vnetSubnetIds)
				}
			} else {
				virtualNodeGroup.NodePoolProperties.SetVnetSubnetIDs(nil)
			}
			return nil
		},
		nil,
	)

	fieldsMap[DynamicVolumeSize] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		DynamicVolumeSize,
		&schema.Schema{
			Type:     schema.TypeList,
			Optional: true,
			MaxItems: 1,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					string(BaseSize): {
						Type:     schema.TypeInt,
						Required: true,
					},
					string(Resource): {
						Type:     schema.TypeString,
						Required: true,
					},
					string(SizePerResourceUnit): {
						Type:     schema.TypeInt,
						Required: true,
					},
				},
			},
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var result []interface{}
			if virtualNodeGroup != nil && virtualNodeGroup.NodePoolProperties != nil {
				result = flattenDynamicVolumeSize(virtualNodeGroup.NodePoolProperties.DynamicVolumeSize)
			}
			if err := resourceData.Set(string(DynamicVolumeSize), result); err != nil {
				return fmt.Errorf(string(commons.FailureFieldReadPattern), string(DynamicVolumeSize), err)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if v, ok := resourceData.GetOk(string(DynamicVolumeSize)); ok {
				dynamicVolumeSize, err := expandDynamicVolumeSize(v)
				if err != nil {
					return err
				}
				virtualNodeGroup.NodePoolProperties.SetDynamicVolumeSize(dynamicVolumeSize)
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var dynamicVolumeSize *azure_np.DynamicVolumeSize
			if v, ok := resourceData.GetOk(string(DynamicVolumeSize)); ok {
				var err error
				dynamicVolumeSize, err = expandDynamicVolumeSize(v)
				if err != nil {
					return err
				}
			}
			virtualNodeGroup.NodePoolProperties.SetDynamicVolumeSize(dynamicVolumeSize)
			return nil
		},
		nil,
	)

	fieldsMap[LinuxOSConfig] = commons.NewGenericField(
		commons.OceanAKSNPProperties,
		LinuxOSConfig,
		&schema.Schema{
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					string(Sysctls): {
						Type:     schema.TypeList,
						Optional: true,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								string(VmMaxMapCount): {
									Type:     schema.TypeInt,
									Optional: true,
								},
							},
						},
					},
				},
			},
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			clusterWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			cluster := clusterWrapper.GetVirtualNodeGroup()
			var value []interface{} = nil
			if cluster.NodePoolProperties != nil {
				if cluster.NodePoolProperties.LinuxOSConfig != nil {
					value = flattenLinuxOSConfig(cluster.NodePoolProperties.LinuxOSConfig)
				}
			}
			if len(value) > 0 {
				if err := resourceData.Set(string(LinuxOSConfig), value); err != nil {
					return fmt.Errorf(string(commons.FailureFieldReadPattern), string(LinuxOSConfig), err)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			clusterWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			cluster := clusterWrapper.GetVirtualNodeGroup()
			if value, ok := resourceData.GetOk(string(LinuxOSConfig)); ok {
				if config, err := expandLinuxOSConfig(value); err != nil {
					return err
				} else {
					cluster.NodePoolProperties.SetLinuxOSConfig(config)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			clusterWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			cluster := clusterWrapper.GetVirtualNodeGroup()
			var linuxConfig *azure_np.LinuxOSConfig = nil
			if v, ok := resourceData.GetOk(string(LinuxOSConfig)); ok {
				if config, err := expandLinuxOSConfig(v); err != nil {
					return err
				} else {
					linuxConfig = config
				}
			}
			cluster.NodePoolProperties.SetLinuxOSConfig(linuxConfig)
			return nil
		},
		nil,
	)

	fieldsMap[LocalDnsProfile] = commons.NewGenericField(
		commons.OceanAKSNPVirtualNodeGroupNodePoolProperties,
		LocalDnsProfile,
		&schema.Schema{
			Type:     schema.TypeList,
			Optional: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					string(Mode): {
						Type:     schema.TypeString,
						Required: true,
					},
					string(VnetDNSOverrides): {
						Type:     schema.TypeList,
						Optional: true,
						Elem: &schema.Resource{
							Schema: dnsOverrideSettingsSchema(),
						},
					},
					string(KubeDNSOverrides): {
						Type:     schema.TypeList,
						Optional: true,
						Elem: &schema.Resource{
							Schema: dnsOverrideSettingsSchema(),
						},
					},
				},
			},
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var value []interface{} = nil
			if virtualNodeGroup.NodePoolProperties != nil && virtualNodeGroup.NodePoolProperties.LocalDnsProfile != nil {
				value = flattenLocalDnsProfile(virtualNodeGroup.NodePoolProperties.LocalDnsProfile)
			}
			if len(value) > 0 {
				if err := resourceData.Set(string(LocalDnsProfile), value); err != nil {
					return fmt.Errorf(string(commons.FailureFieldReadPattern), string(LocalDnsProfile), err)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			if value, ok := resourceData.GetOk(string(LocalDnsProfile)); ok {
				if profile, err := expandLocalDnsProfile(value); err != nil {
					return err
				} else {
					virtualNodeGroup.NodePoolProperties.SetLocalDnsProfile(profile)
				}
			}
			return nil
		},
		func(resourceObject interface{}, resourceData *schema.ResourceData, meta interface{}) error {
			vngWrapper := resourceObject.(*commons.VirtualNodeGroupAKSNPWrapper)
			virtualNodeGroup := vngWrapper.GetVirtualNodeGroup()
			var profile *azure_np.LocalDnsProfile = nil
			if v, ok := resourceData.GetOk(string(LocalDnsProfile)); ok {
				if p, err := expandLocalDnsProfile(v); err != nil {
					return err
				} else {
					profile = p
				}
			}
			virtualNodeGroup.NodePoolProperties.SetLocalDnsProfile(profile)
			return nil
		},
		nil,
	)
}

func expandDynamicVolumeSize(data interface{}) (*azure_np.DynamicVolumeSize, error) {
	var dynamicVolumeSize *azure_np.DynamicVolumeSize
	list := data.([]interface{})

	for _, v := range list {
		attr, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		d := &azure_np.DynamicVolumeSize{}

		if v, ok := attr[string(BaseSize)].(int); ok {
			d.SetBaseSize(spotinst.Int(v))
		}

		if v, ok := attr[string(Resource)].(string); ok && v != "" {
			d.SetResource(spotinst.String(v))
		}

		if v, ok := attr[string(SizePerResourceUnit)].(int); ok {
			d.SetSizePerResourceUnit(spotinst.Int(v))
		}

		dynamicVolumeSize = d
	}

	return dynamicVolumeSize, nil
}

func flattenDynamicVolumeSize(dynamicVolumeSize *azure_np.DynamicVolumeSize) []interface{} {
	var out []interface{}

	if dynamicVolumeSize != nil {
		result := make(map[string]interface{})

		if dynamicVolumeSize.BaseSize != nil {
			result[string(BaseSize)] = spotinst.IntValue(dynamicVolumeSize.BaseSize)
		}

		if dynamicVolumeSize.Resource != nil {
			result[string(Resource)] = spotinst.StringValue(dynamicVolumeSize.Resource)
		}

		if dynamicVolumeSize.SizePerResourceUnit != nil {
			result[string(SizePerResourceUnit)] = spotinst.IntValue(dynamicVolumeSize.SizePerResourceUnit)
		}

		if len(result) > 0 {
			out = append(out, result)
		}
	}
	return out
}

func flattenLinuxOSConfig(linuxConfig *azure_np.LinuxOSConfig) []interface{} {
	var out []interface{}

	if linuxConfig != nil {
		result := make(map[string]interface{})

		if linuxConfig.Sysctls != nil {
			result[string(Sysctls)] = flattenSysctls(linuxConfig.Sysctls)
		}
		out = append(out, result)
	}
	return out
}

func flattenLocalDnsProfile(profile *azure_np.LocalDnsProfile) []interface{} {
	var out []interface{}

	if profile != nil {
		result := make(map[string]interface{})

		if profile.Mode != nil {
			result[string(Mode)] = spotinst.StringValue(profile.Mode)
		}
		if profile.VnetDNSOverrides != nil {
			result[string(VnetDNSOverrides)] = flattenDNSOverrides(profile.VnetDNSOverrides)
		}
		if profile.KubeDNSOverrides != nil {
			result[string(KubeDNSOverrides)] = flattenDNSOverrides(profile.KubeDNSOverrides)
		}
		out = append(out, result)
	}
	return out
}

func flattenDNSOverrides(overrides map[string]*azure_np.DNSOverrideSettings) []interface{} {
	zones := make([]string, 0, len(overrides))
	for zone := range overrides {
		zones = append(zones, zone)
	}
	sort.Strings(zones)

	result := make([]interface{}, 0, len(overrides))

	for _, zone := range zones {
		settings := overrides[zone]
		if settings == nil {
			continue
		}
		item := make(map[string]interface{})
		item[string(DNSZone)] = zone

		if settings.QueryLogging != nil {
			item[string(QueryLogging)] = spotinst.StringValue(settings.QueryLogging)
		}
		if settings.Protocol != nil {
			item[string(Protocol)] = spotinst.StringValue(settings.Protocol)
		}
		if settings.ForwardDestination != nil {
			item[string(ForwardDestination)] = spotinst.StringValue(settings.ForwardDestination)
		}
		if settings.ForwardPolicy != nil {
			item[string(ForwardPolicy)] = spotinst.StringValue(settings.ForwardPolicy)
		}
		if settings.MaxConcurrent != nil {
			item[string(MaxConcurrent)] = spotinst.IntValue(settings.MaxConcurrent)
		}
		if settings.CacheDurationInSeconds != nil {
			item[string(CacheDurationInSeconds)] = spotinst.IntValue(settings.CacheDurationInSeconds)
		}
		if settings.ServeStaleDurationInSeconds != nil {
			item[string(ServeStaleDurationInSeconds)] = spotinst.IntValue(settings.ServeStaleDurationInSeconds)
		}
		if settings.ServeStale != nil {
			item[string(ServeStale)] = spotinst.StringValue(settings.ServeStale)
		}
		result = append(result, item)
	}
	return result
}

func flattenSysctls(sysctls *azure_np.Sysctls) []interface{} {
	var out []interface{}

	if sysctls != nil {
		result := make(map[string]interface{})

		if sysctls.VmMaxMapCount != nil {
			result[string(VmMaxMapCount)] = spotinst.IntValue(sysctls.VmMaxMapCount)
		}
		out = append(out, result)
	}
	return out
}

func expandSubnetList(data interface{}) ([]string, error) {
	list := data.([]interface{})
	result := make([]string, 0, len(list))

	for _, v := range list {
		if subnetIds, ok := v.(string); ok && subnetIds != "" {
			result = append(result, subnetIds)
		}
	}
	return result, nil
}

func expandLinuxOSConfig(data interface{}) (*azure_np.LinuxOSConfig, error) {
	if list := data.([]interface{}); len(list) > 0 {
		linuxConfig := &azure_np.LinuxOSConfig{}
		if list[0] != nil {
			m := list[0].(map[string]interface{})
			if v, ok := m[string(Sysctls)]; ok {
				sysctls, err := expandSysctls(v)
				if err != nil {
					return nil, err
				}
				if sysctls != nil {
					linuxConfig.SetSysctls(sysctls)
				} else {
					linuxConfig.SetSysctls(nil)
				}
			}
		}
		return linuxConfig, nil
	}
	return nil, nil
}

func expandLocalDnsProfile(data interface{}) (*azure_np.LocalDnsProfile, error) {
	list := data.([]interface{})
	if len(list) == 0 || list[0] == nil {
		return nil, nil
	}
	m := list[0].(map[string]interface{})
	profile := &azure_np.LocalDnsProfile{}

	if v, ok := m[string(Mode)].(string); ok && v != "" {
		profile.SetMode(spotinst.String(v))
	} else {
		profile.SetMode(nil)
	}

	if v, ok := m[string(VnetDNSOverrides)]; ok {
		overrides, err := expandDNSOverrides(v)
		if err != nil {
			return nil, err
		}
		if len(overrides) > 0 {
			profile.SetVnetDNSOverrides(overrides)
		} else {
			profile.SetVnetDNSOverrides(nil)
		}
	} else {
		profile.SetVnetDNSOverrides(nil)
	}

	if v, ok := m[string(KubeDNSOverrides)]; ok {
		overrides, err := expandDNSOverrides(v)
		if err != nil {
			return nil, err
		}
		if len(overrides) > 0 {
			profile.SetKubeDNSOverrides(overrides)
		} else {
			profile.SetKubeDNSOverrides(nil)
		}
	} else {
		profile.SetKubeDNSOverrides(nil)
	}

	return profile, nil
}

func expandDNSOverrides(data interface{}) (map[string]*azure_np.DNSOverrideSettings, error) {
	list := data.([]interface{})
	result := make(map[string]*azure_np.DNSOverrideSettings, len(list))

	for _, v := range list {
		m, ok := v.(map[string]interface{})
		if !ok || m == nil {
			continue
		}

		zone, ok := m[string(DNSZone)].(string)
		if !ok || zone == "" {
			continue
		}

		settings := &azure_np.DNSOverrideSettings{}

		if v, ok := m[string(QueryLogging)].(string); ok && v != "" {
			settings.SetQueryLogging(spotinst.String(v))
		}
		if v, ok := m[string(Protocol)].(string); ok && v != "" {
			settings.SetProtocol(spotinst.String(v))
		}
		if v, ok := m[string(ForwardDestination)].(string); ok && v != "" {
			settings.SetForwardDestination(spotinst.String(v))
		}
		if v, ok := m[string(ForwardPolicy)].(string); ok && v != "" {
			settings.SetForwardPolicy(spotinst.String(v))
		}
		if v, ok := m[string(MaxConcurrent)].(int); ok && v > 0 {
			settings.SetMaxConcurrent(spotinst.Int(v))
		}
		if v, ok := m[string(CacheDurationInSeconds)].(int); ok && v > 0 {
			settings.SetCacheDurationInSeconds(spotinst.Int(v))
		}
		if v, ok := m[string(ServeStaleDurationInSeconds)].(int); ok && v > 0 {
			settings.SetServeStaleDurationInSeconds(spotinst.Int(v))
		}
		if v, ok := m[string(ServeStale)].(string); ok && v != "" {
			settings.SetServeStale(spotinst.String(v))
		}

		result[zone] = settings
	}

	return result, nil
}

func expandSysctls(data interface{}) (*azure_np.Sysctls, error) {
	if list := data.([]interface{}); len(list) > 0 {
		sysctls := &azure_np.Sysctls{}
		if list[0] != nil {
			m := list[0].(map[string]interface{})
			if v, ok := m[string(VmMaxMapCount)].(int); ok {
				sysctls.SetVmMaxMapCount(spotinst.Int(v))
			}
		}
		return sysctls, nil
	}
	return nil, nil
}

func dnsOverrideSettingsSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		string(DNSZone): {
			Type:     schema.TypeString,
			Required: true,
		},
		string(QueryLogging): {
			Type:     schema.TypeString,
			Optional: true,
		},
		string(Protocol): {
			Type:     schema.TypeString,
			Optional: true,
		},
		string(ForwardDestination): {
			Type:     schema.TypeString,
			Optional: true,
		},
		string(ForwardPolicy): {
			Type:     schema.TypeString,
			Optional: true,
		},
		string(MaxConcurrent): {
			Type:     schema.TypeInt,
			Optional: true,
		},
		string(CacheDurationInSeconds): {
			Type:     schema.TypeInt,
			Optional: true,
		},
		string(ServeStaleDurationInSeconds): {
			Type:     schema.TypeInt,
			Optional: true,
		},
		string(ServeStale): {
			Type:     schema.TypeString,
			Optional: true,
		},
	}
}
