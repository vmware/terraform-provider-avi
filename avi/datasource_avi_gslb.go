// Copyright 2019 VMware, Inc.
// SPDX-License-Identifier: Mozilla Public License 2.0

package avi

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func dataSourceAviGslb() *schema.Resource {
	return &schema.Resource{
		Read: ResourceAviGslbRead,
		Schema: map[string]*schema.Schema{
			"async_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"auto_tune_send_interval": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceAutoTuneSendIntervalSchema(),
			},
			"clear_on_max_retries": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"client_ip_addr_group": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceGslbClientIpAddrGroupSchema(),
			},
			"configpb_attributes": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceConfigPbAttributesSchema(),
			},
			"description": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dns_configs": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     ResourceDNSConfigSchema(),
			},
			"enable_config_by_members": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"error_resync_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"fileobject_max_file_versions": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"gs_member_fqdn_resolution_on_se": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"is_federated": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"leader_change_info": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceLeaderChangeInfoSchema(),
			},
			"leader_cluster_uuid": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"maintenance_mode": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"name": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"send_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"send_interval_prior_to_maintenance_mode": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"short_probe_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"short_probe_interval_prior_to_maintenance_mode": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"sites": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     ResourceGslbSiteSchema(),
			},
			"tenant_ref": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"tenant_scoped": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"third_party_sites": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     ResourceGslbThirdPartySiteSchema(),
			},
			"tls_config": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceTlsConfigSchema(),
			},
			"uuid": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"view_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}
