<!--
    Copyright 2021 VMware, Inc.
    SPDX-License-Identifier: Mozilla Public License 2.0
-->
---
layout: "avi"
page_title: "Avi: avi_controllerproperties"
sidebar_current: "docs-avi-resource-controllerproperties"
description: |-
  Creates and manages Avi ControllerProperties.
---

# avi_controllerproperties

The ControllerProperties resource allows the creation and management of Avi ControllerProperties

## Example Usage

```hcl
resource "avi_controllerproperties" "foo" {
    name = "terraform-example-foo"
    tenant_ref = "/api/tenant/?name=admin"
}
```

## Argument Reference

The following arguments are supported:

* `ai_assistant_project_key` - (Optional) Project key for the ai assistant feature. Field introduced in 32.1.4. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `alert_manager_use_evms` - (Optional) Enable to use event manager as source of eventsdisable to use log manager as source of events. Field introduced in 30.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `allow_admin_network_updates` - (Optional) Allow non-admin tenants to update admin vrfcontext and network objects. Field introduced in 18.2.7, 20.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `allow_ip_forwarding` - (Optional) Field introduced in 17.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `allow_unauthenticated_apis` - (Optional) Allow unauthenticated access for special apis. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `api_idle_timeout` - (Optional) Allowed values are 0-1440. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `api_perf_logging_threshold` - (Optional) Threshold to log request timing in portal_performance.log and server-timing response header. Any stage taking longer than 1% of the threshold will be included in the server-timing header. Field introduced in 18.1.4, 18.2.1. Unit is milliseconds. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `appviewx_compat_mode` - (Optional) Export configuration in appviewx compatibility mode. Field introduced in 17.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `archive_retention_framework_period` - (Optional) Period for archive and retention framework job. Allowed values are 1-240. Field introduced in 31.1.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `async_cert_chaining_interval` - (Optional) Time in seconds to wait before starting async certificate chaining. Allowed values are 0-120. Field introduced in 31.2.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `async_patch_merge_period` - (Optional) Period for which asynchronous patch requests are queued. Allowed values are 30-120. Special values are 0 - deactivated. Field introduced in 18.2.11, 20.1.3. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `async_patch_request_cleanup_duration` - (Optional) Duration for which asynchronous patch requests should be kept, after being marked as success or fail. Allowed values are 5-120. Field introduced in 18.2.11, 20.1.3. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `attach_ip_retry_interval` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `attach_ip_retry_limit` - (Optional) Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cc_user_password_expiry_days` - (Optional) Number of days after which cloudconnectoruser (service account) password expires. Rotation is triggered 5 days before expiry. Set to 0 to disable automatic rotation. Allowed values are 1-730. Special values are 0 - disabled. Field introduced in 32.1.1. Unit is days. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cc_user_password_rotation_job_period` - (Optional) Period in hours for cloudconnectoruser (service account) password rotation check job. Default is 24 hours (1 day). Range is 1-168 hours (1 hour to 7 days). Allowed values are 1-168. Field introduced in 32.1.1. Unit is hours. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cert_rotation_jwt_retention_days` - (Optional) Number of days to retain jwt tokens generated during certificate rotation. Use multiples of 30 for months (e.g., 30 = 1 month, 60 = 2 months, 180 = 6 months). Allowed values are 1-3650. Field introduced in 32.1.1. Unit is days. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `check_vsvip_fqdn_syntax` - (Optional) Enforce vsvip fqdn syntax checks. Field introduced in 20.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cleanup_expired_authtoken_timeout_period` - (Optional) Period for auth token cleanup job. Field introduced in 18.1.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cleanup_sessions_timeout_period` - (Optional) Period for sessions cleanup job. Field introduced in 18.1.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `clock_skew_config` - (Optional) Clock-skew tolerance configuration for site to site communication with jwt authentication. Field introduced in 32.1.4. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cloud_discovery_interval` - (Optional) Time in minutes to wait between consecutive cloud discovery cycles. Allowed values are 1-1440. Field introduced in 22.1.5, 30.1.2, 30.2.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cloud_reconcile` - (Optional) Enable/disable periodic reconcile for all the clouds. Field introduced in 17.2.14,18.1.5,18.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cloud_reconcile_interval` - (Optional) Time in minutes to wait between consecutive cloud reconcile cycles. Allowed values are 1-1440. Field introduced in 22.1.5, 30.1.2, 30.2.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `cluster_ip_gratuitous_arp_period` - (Optional) Period for cluster ip gratuitous arp job. Allowed values are 1-1440. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `configpb_attributes` - (Optional) Protobuf versioning for config pbs. Field introduced in 21.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `consistency_check_timeout_period` - (Optional) Period for consistency check job. Field introduced in 18.1.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `controller_resource_info_collection_period` - (Optional) Periodically collect stats. Field introduced in 20.1.3. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `crashed_se_reboot` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `dead_se_detection_timer` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `default_minimum_api_timeout` - (Optional) Minimum api timeout value.if this value is not 60, it will be the default timeout for all apis that do not have a specific timeout.if an api has a specific timeout but is less than this value, this value will become the new timeout. Allowed values are 60-3600. Field introduced in 18.2.6. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `del_offline_se_after_reboot_delay` - (Optional) The amount of time the controller will wait before deleting an offline se after it has been rebooted. For unresponsive ses, the total time will be  unresponsive_se_reboot + del_offline_se_after_reboot_delay. For crashed ses, the total time will be crashed_se_reboot + del_offline_se_after_reboot_delay. Field introduced in 20.1.5. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `detach_ip_retry_interval` - (Optional) Amount of time to wait after last detach ip failure before attempting next detach ip retry. Field introduced in 21.1.3. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `detach_ip_retry_limit` - (Optional) Maximum number of detach ip retries. Field introduced in 21.1.3. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `detach_ip_timeout` - (Optional) Time to wait before marking detach ip as failed. Field introduced in 21.1.3. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `dns_refresh_period` - (Optional) Period for refresh pool and gslb dns job. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `dummy` - (Optional) Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `edit_system_limits` - (Optional) Allow editing of system limits. Keep in mind that these system limits have been carefully selected based on rigorous testing in our testig environments. Modifying these limits could destabilize your cluster. Do this at your own risk!. Field introduced in 20.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enable_api_sharding` - (Optional) This setting enables the controller leader to shard api requests to the followers (if any). Field introduced in 18.1.5, 18.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enable_memory_balancer` - (Optional) Enable/disable memory balancer. Field introduced in 17.2.8. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enable_nsx_streaming_agent` - (Optional) When set to true, avi controller will connect to dynamic config streaming agent on nsx manager to get live updates. If it cannot connect, it will fallback to using rest apis based periodic polling. Dynamic streaming is supported from nsx version 4.2.1 onwards. Field introduced in 31.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enable_per_process_stop` - (Optional) Enable stopping of individual processes if process cross the given threshold limit, even when the total controller memory usage is belowits threshold limit. Field introduced in 21.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enable_resmgr_log_cache_print` - (Optional) Enable printing of cached logs inside resource manager. Used for debugging purposes only. Field introduced in 20.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enable_streaming_based_nsx_ip_group_sync` - (Optional) When set to true, avi controller will attempt to automatically sync nsx groups with avi ip groups provided the ip group is configured with an nsx group path and nsx dynamic streaming is enabled and active. Field introduced in 32.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `event_manager_api_rate_limit_per_min` - (Optional) Maximum number of post /api/eventmanager/generateevent requests allowed per minute, across all event_id values. A value of 0 blocks all requests to this api. Allowed values are 1-1000. Special values are 0- blocks all requests. Field introduced in 32.1.3, 32.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `event_manager_file_modified_ts_filter` - (Optional) Stated time duration beyond which event manager disregards files whose modified timestamp from current time is later. Allowed values are 1-1800. Field introduced in 30.2.6, 31.2.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `event_manager_max_goroutines` - (Optional) Maximum number of goroutines for event manager process. Allowed values are 1-64. Field introduced in 30.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `event_manager_max_subscribers` - (Optional) Maximum number of subscribers for event manager process. Allowed values are 1-6. Special values are 0 - disabled. Field introduced in 30.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `event_manager_processing_time_threshold` - (Optional) Log instances for event manager processing delay; recorded whenever event processing delay exceeds configured interval specified in seconds. Allowed values are 1-5. Special values are 0 - disabled. Field introduced in 30.2.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `false_positive_learning_config` - (Optional) False positive learning configuration. Field introduced in 22.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `fatal_error_lease_time` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `federated_datastore_cleanup_duration` - (Optional) Federated datastore will not cleanup diffs unless they are at least this duration in the past. Field introduced in 20.1.1. Unit is hours. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `file_object_cleanup_period` - (Optional) Period for file object cleanup job. Field introduced in 20.1.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `fileobject_max_file_versions` - (Optional) This is the max number of file versions that will be retained for a file referenced by the local fileobject. Subsequent uploads of file will result in the file rotation of the older version and the latest version retained. Example  when a file upload is done for the first time, there will be a v1 version. Subsequent uploads will get mapped to v1, v2 and v3 versions. On the fourth upload of the file, the v1 will be file rotated and v2, v3 and v4 will be retained. Allowed values are 1-5. Field introduced in 30.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `gslb_fileobject_max_version_count` - (Optional) Number of version copies for a givenfile object of gslb_geo_db type. Allowed values are 2-50000. Field introduced in 31.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `gslb_purge_batch_size` - (Optional) Batch size for the vs_mgr to perform datastrorecleanup during a gslb purge. Allowed values are 50-1200. Field introduced in 22.1.3. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `gslb_purge_sleep_time_ms` - (Optional) Sleep time in the vs_mgr during a federatedpurge rpc call. Allowed values are 50-100. Field introduced in 22.1.3. Unit is milliseconds. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `ignore_vrf_in_networksubnetlist` - (Optional) Ignore the vrf_context filter for /networksubnetlist api. Field introduced in 22.1.4. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `ipgls_client_cache_size` - (Optional) Size of the ipgls client cache. This cache stores country code lookups for ip addresses to reduce grpc calls to the ipgls service. Set to 0 to disable caching. Allowed values are 0-1000000. Field introduced in 32.1.4. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `ipgls_client_cache_ttl_minutes` - (Optional) Ttl for entries in the ipgls client cache. After this duration, cached ip geolocation data will expire and require a fresh lookup. Lower values provide fresher data but increase load on ipgls service. Higher values reduce load but may serve stale geolocation data. Allowed values are 1-1440. Field introduced in 32.1.4. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `log_records_allocated_size` - (Optional) Disk size to be allocated [1mb to 500gb] to store logs on a controller vm. Allowed values are 1000-500000000. Field introduced in 31.2.1. Unit is kb. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `log_records_allocation_percentage_for_events` - (Optional) Percentage of allocation (log_records_allocated_size)  for events on controller node. Allowed values are 10-70. Field introduced in 31.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `log_records_cleanup_target_percentage` - (Optional) Target percentage of allocated disk quota to reduce log file consumption to when cleanup is triggered. When disk usage exceeds 100% of the allocated quota, cleanup will reduce consumption to this percentage of the allocation. Allowed values are 30-90. Field introduced in 31.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `log_records_frequent_cleanup_event_generation_threshold` - (Optional) The threshold for raising an event on frequent cleanup of logs system. By default if two consecutive purger/ clean up runs find logs beyond allocated size then an event in raised. Allowed values are 2-100. Field introduced in 31.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `log_records_purge_interval` - (Optional) Frequency (in seconds) to clean up log files on controller node. Allowed values are 10-100000. Field introduced in 31.2.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `max_dead_se_in_grp` - (Optional) Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `max_pcap_per_tenant` - (Optional) Maximum number of pcap files stored per tenant. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `max_se_spawn_interval_delay` - (Optional) Maximum delay possible to add to se_spawn_retry_interval after successive se spawn failure. Field introduced in 20.1.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `max_seq_attach_ip_failures` - (Optional) Maximum number of consecutive attach ip failures that halts vs placement. Field introduced in 17.2.2. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `max_seq_vnic_failures` - (Optional) Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `max_threads_cc_vip_bg_worker` - (Optional) Maximum number of threads in threadpool used by cloud connector ccvipbgworker. Allowed values are 1-100. Field introduced in 20.1.3. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `oauth2_client_secret_rotation_policy` - (Optional) Rotation policy of the registered client secrets. Field introduced in 32.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `oidc_controller_client_secret_job_period` - (Optional) Period in hours of the job that checks oidc client secret expiry and rotates secrets with secret_rotation. Allowed values are 1-24. Field introduced in 32.1.6. Unit is hours. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `permission_scoped_shared_admin_networks` - (Optional) Network and vrfcontext objects from the admin tenant will not be shared to non-admin tenants unless admin permissions are granted. Field introduced in 18.2.7, 20.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `persistence_key_rotate_period` - (Optional) Period for rotate app persistence keys job. Allowed values are 1-1051200. Special values are 0 - disabled. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `portal_request_burst_limit` - (Optional) Burst limit on number of incoming requests. 0 to disable. Field introduced in 20.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `portal_request_rate_limit` - (Optional) Maximum average number of requests allowed per second. 0 to disable. Field introduced in 20.1.1. Unit is per_second. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `portal_token` - (Optional) Token used for uploading tech-support to portal. Field introduced in 16.4.6,17.1.2. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `postgres_vacuum_period` - (Optional) Period for which postgres vacuum are executed. Allowed values are 30-40320. Special values are 0 - deactivated. Field introduced in 22.1.3. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `process_locked_useraccounts_timeout_period` - (Optional) Period for process locked user accounts job. Field introduced in 18.1.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `process_pki_profile_timeout_period` - (Optional) Period for process pki profile job. Field introduced in 18.1.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `promoted_log_fields` - (Optional) Fields to promote from extended to necessary tier for log indexing. Promoted fields are indexed in opensearch and included in default api responses. Supports dot-notation for nested fields (e.g., 'waf_log.status'). Changes require log subsystem restart to take effect. Field introduced in 32.1.4. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `query_host_fail` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `resmgr_log_caching_period` - (Optional) Period for each cycle of log caching in resource manager. At the end of each cycle, the in memory cached log history will be cleared. Field introduced in 20.1.5. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `restrict_cloud_read_access` - (Optional) Restrict read access to cloud. Field introduced in 22.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `safenet_hsm_version` - (Optional) Version of the safenet package installed on the controller. Field introduced in 16.5.2,17.2.3. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_create_timeout` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_failover_attempt_interval` - (Optional) Interval between attempting failovers to an se. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_from_marketplace` - (Optional) This setting decides whether se is to be deployed from the cloud marketplace or to be created by the controller. The setting is applicable only when byol license is selected. Enum options - MARKETPLACE, IMAGE_SE. Field introduced in 18.1.4, 18.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_offline_del` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_spawn_retry_interval` - (Optional) Default retry period before attempting another service engine spawn in se group. Field introduced in 20.1.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_upgrade_flow_cleanup_timeout` - (Optional) Timeout for flows cleanup by serviceengine during upgrade.internal knob  to be exercised under the surveillance of vmware avi support team. Field introduced in 22.1.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_vnic_cooldown` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `se_vnic_gc_wait_time` - (Optional) Duration to wait after last vnic addition before proceeding with vnic garbage collection. Used for testing purposes. Field introduced in 20.1.4. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `secure_channel_cleanup_timeout` - (Optional) Period for secure channel cleanup job. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `secure_channel_controller_token_timeout` - (Optional) Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `secure_channel_se_token_timeout` - (Optional) Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `shared_ssl_certificates` - (Optional) Ssl certificates in the admin tenant can be used in non-admin tenants. Field introduced in 18.2.5. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `skip_beego_perf_collection` - (Optional) Skip api performance collection for requests going through the apiserver. Field introduced in 31.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `soft_min_mem_per_se_limit` - (Optional) Soft limit on the minimum se memory that an se needs to have on se register. Field introduced in 30.1.1. Unit is mb. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `ssl_certificate_expiry_warning_days` - (Optional) Number of days for ssl certificate expiry warning. Unit is days. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `statecache_properties` - (Optional) Configure statecache behavior for config, se, resmgr. Field introduced in 31.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `telemetry_interval` - (Optional) Period for telemetry job. Allowed values are 1-1440. Field introduced in 31.2.1. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `unresponsive_se_reboot` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `update_dns_entry_retry_limit` - (Optional) Number of times to retry a dns entry update/delete operation. Field introduced in 21.1.4. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `update_dns_entry_timeout` - (Optional) Timeout period for a dns entry update/delete operation. Field introduced in 21.1.4. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `upgrade_dns_ttl` - (Optional) Time to account for dns ttl during upgrade. This is in addition to vs_scalein_timeout_for_upgrade in se_group. Field introduced in 17.1.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `upgrade_se_per_vs_scale_ops_txn_time` - (Optional) This parameter defines the upper-bound value of the vs scale-in or vs scale-out operation executed in the sescalein and sescale context. User can tweak this parameter to a higher value if the segroup gets suspended due to sescalein or sescaleout timeout failure typically associated with high number of vs(es) scaled out. Field introduced in 18.2.10, 20.1.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `user_agent_cache_config` - (Optional) Configuration for user-agent cache used in bot management. Field introduced in 21.1.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vnic_op_fail_time` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_awaiting_se_timeout` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_key_rotate_period` - (Optional) Period for rotate vs keys job. Allowed values are 1-1051200. Special values are 0 - disabled. Unit is min. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_scaleout_ready_check_interval` - (Optional) Interval for checking scaleout_ready status while controller is waiting for scaleoutready rpc from the service engine. Field introduced in 18.2.2. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_attach_ip_fail` - (Optional) Time to wait before marking attach ip operation on an se as failed. Field introduced in 17.2.2. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_bootup_fail` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_bootup_fail_patch` - (Optional) Wait for longer for patch ses to boot up. Field introduced in 30.2.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_create_fail` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_license_reservation_fail` - (Optional) Time to wait before marking license reservation operation for an se as failed. Field introduced in 32.1.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_ping_fail` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_vnic_fail` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vs_se_vnic_ip_fail` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vsphere_ha_detection_timeout` - (Optional) Vsphere ha monitor detection timeout. If vsphere_ha_enabled is true and the controller is not able to reach the se, placement will wait for this duration for vsphere_ha_inprogress to be marked true before taking corrective action. Field introduced in 20.1.7, 21.1.3. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vsphere_ha_recovery_timeout` - (Optional) Vsphere ha monitor recovery timeout. Once vsphere_ha_inprogress is set to true (meaning host failure detected and vsphere ha will recover the service engine), placement will wait for at least this duration for the se to reconnect to the controller before taking corrective action. Field introduced in 20.1.7, 21.1.3. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `vsphere_ha_timer_interval` - (Optional) Vsphere ha monitor timer interval for sending cc_check_se_status to cloud connector. Field introduced in 20.1.7, 21.1.3. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `warmstart_se_reconnect_wait_time` - (Optional) Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `warmstart_vs_resync_wait_time` - (Optional) Timeout for warmstart vs resync. Field introduced in 18.1.4, 18.2.1. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 


### Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 40 mins) Used when creating the AMI
* `update` - (Defaults to 40 mins) Used when updating the AMI
* `delete` - (Defaults to 90 mins) Used when deregistering the AMI

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `uuid` -  Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.

