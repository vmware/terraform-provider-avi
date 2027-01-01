// Copyright 2019 VMware, Inc.
// SPDX-License-Identifier: Mozilla Public License 2.0

package avi

import "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

func dataSourceAviControllerProperties() *schema.Resource {
	return &schema.Resource{
		Read: ResourceAviControllerPropertiesRead,
		Schema: map[string]*schema.Schema{
			"ai_assistant_project_key": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"alert_manager_use_evms": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"allow_admin_network_updates": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"allow_ip_forwarding": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"allow_unauthenticated_apis": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"api_idle_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"api_perf_logging_threshold": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"appviewx_compat_mode": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"archive_retention_framework_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"async_cert_chaining_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"async_patch_merge_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"async_patch_request_cleanup_duration": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"attach_ip_retry_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"attach_ip_retry_limit": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cc_user_password_expiry_days": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cc_user_password_rotation_job_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cert_rotation_jwt_retention_days": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"check_vsvip_fqdn_syntax": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cleanup_expired_authtoken_timeout_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cleanup_sessions_timeout_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"clock_skew_config": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceClockSkewToleranceConfigSchema(),
			},
			"cloud_discovery_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cloud_reconcile": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cloud_reconcile_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"cluster_ip_gratuitous_arp_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"configpb_attributes": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceConfigPbAttributesSchema(),
			},
			"consistency_check_timeout_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"controller_resource_info_collection_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"crashed_se_reboot": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dead_se_detection_timer": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"default_minimum_api_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"del_offline_se_after_reboot_delay": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"detach_ip_retry_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"detach_ip_retry_limit": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"detach_ip_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dns_refresh_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"dummy": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"edit_system_limits": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_api_sharding": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_memory_balancer": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_nsx_streaming_agent": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_per_process_stop": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_resmgr_log_cache_print": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"enable_streaming_based_nsx_ip_group_sync": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"event_manager_api_rate_limit_per_min": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"event_manager_file_modified_ts_filter": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"event_manager_max_goroutines": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"event_manager_max_subscribers": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"event_manager_processing_time_threshold": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"false_positive_learning_config": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceFalsePositiveLearningConfigSchema(),
			},
			"fatal_error_lease_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"federated_datastore_cleanup_duration": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"file_object_cleanup_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"fileobject_max_file_versions": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"gslb_fileobject_max_version_count": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"gslb_purge_batch_size": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"gslb_purge_sleep_time_ms": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ignore_vrf_in_networksubnetlist": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ipgls_client_cache_size": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ipgls_client_cache_ttl_minutes": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"log_records_allocated_size": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"log_records_allocation_percentage_for_events": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"log_records_cleanup_target_percentage": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"log_records_frequent_cleanup_event_generation_threshold": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"log_records_purge_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"max_dead_se_in_grp": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"max_pcap_per_tenant": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"max_se_spawn_interval_delay": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"max_seq_attach_ip_failures": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"max_seq_vnic_failures": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"max_threads_cc_vip_bg_worker": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"oauth2_client_secret_rotation_policy": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceOAuth2ClientSecretRotationPolicySchema(),
			},
			"oidc_controller_client_secret_job_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"permission_scoped_shared_admin_networks": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"persistence_key_rotate_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"portal_request_burst_limit": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"portal_request_rate_limit": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"portal_token": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"postgres_vacuum_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"process_locked_useraccounts_timeout_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"process_pki_profile_timeout_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"promoted_log_fields": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourcePromotedLogFieldsSchema(),
			},
			"query_host_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"resmgr_log_caching_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"restrict_cloud_read_access": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"safenet_hsm_version": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_create_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_failover_attempt_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_from_marketplace": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_offline_del": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_spawn_retry_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_upgrade_flow_cleanup_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_vnic_cooldown": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"se_vnic_gc_wait_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"secure_channel_cleanup_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"secure_channel_controller_token_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"secure_channel_se_token_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"shared_ssl_certificates": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"skip_beego_perf_collection": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"soft_min_mem_per_se_limit": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"ssl_certificate_expiry_warning_days": {
				Type:     schema.TypeList,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeInt},
			},
			"statecache_properties": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceSCPropertiesSchema(),
			},
			"telemetry_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"unresponsive_se_reboot": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"update_dns_entry_retry_limit": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"update_dns_entry_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"upgrade_dns_ttl": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"upgrade_se_per_vs_scale_ops_txn_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"user_agent_cache_config": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem:     ResourceUserAgentCacheConfigSchema(),
			},
			"uuid": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"vnic_op_fail_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_awaiting_se_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_key_rotate_period": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_scaleout_ready_check_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_attach_ip_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_bootup_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_bootup_fail_patch": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_create_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_license_reservation_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_ping_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_vnic_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vs_se_vnic_ip_fail": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vsphere_ha_detection_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vsphere_ha_recovery_timeout": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"vsphere_ha_timer_interval": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"warmstart_se_reconnect_wait_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"warmstart_vs_resync_wait_time": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}
