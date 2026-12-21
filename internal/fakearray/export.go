package fakearray

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/sanderdescamps/go-pure-flasharray/pkg/flashclient"
)

var ErrExportOnInvalidPath = errors.New("export on invalid path")

func allExporters(ctx context.Context, client *flashclient.FlashClient) []SaveFunc {
	var exporters []SaveFunc
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/active-directory", "active_directory.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/admins", "admins.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/admins/policies/management-access", "admins_policies_management_access.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/admins/api-tokens", "admins_api_tokens.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/admins/cache", "admins_cache.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/admins/settings", "admins_settings.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/alerts", "alerts.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/alerts/events", "alerts_events.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/alerts/rules", "alerts_rules.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/alerts/rules/catalog", "alerts_rules_catalog.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/alert-watchers", "alert_watchers.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/alert-watchers/test", "alert_watchers_test.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/api-clients", "api_clients.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/apps", "apps.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/apps/nodes", "apps_nodes.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays", "arrays.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/arrays/cloud-config", "arrays_cloud_config.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/arrays/cloud-config/supported-configs", "arrays_cloud_config_supported_configs.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/arrays/cloud-capacity", "arrays_cloud_capacity.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/arrays/cloud-capacity/supported-steps", "arrays_cloud_capacity_supported_steps.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/arrays/cloud-provider-tags", "arrays_cloud_provider_tags.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/erasures", "arrays_erasures.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/eula", "arrays_eula.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/factory-reset-token", "arrays_factory_reset_token.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/ntp-test", "arrays_ntp_test.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/performance", "arrays_performance.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/performance/by-link", "arrays_performance_by_link.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/space", "arrays_space.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/arrays/tags", "arrays_tags.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/array-connections", "array_connections.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/array-connections/connection-key", "array_connections_connection_key.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/array-connections/path", "array_connections_path.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/audits", "audits.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/certificates", "certificates.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/certificates/certificate-groups", "certificates_certificate_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/certificates/uses", "certificates_uses.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/certificate-groups", "certificate_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/certificate-groups/certificates", "certificate_groups_certificates.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/certificate-groups/uses", "certificate_groups_uses.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/connections", "connections.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/container-default-protections", "container_default_protections.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/controllers", "controllers.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories", "directories.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/directories/groups", "directories_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/performance", "directories_performance.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/policies", "directories_policies.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/policies/audit-file", "directories_policies_audit_file.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/policies/autodir", "directories_policies_autodir.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/policies/nfs", "directories_policies_nfs.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/policies/quota", "directories_policies_quota.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/policies/smb", "directories_policies_smb.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/policies/snapshot", "directories_policies_snapshot.json"))
	// // exporters = append(exporters, ApiPathExporterFunc(client, "/directories/policies/user-group-quota", "directories_policies_user_group_quota.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/space", "directories_space.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directories/users", "directories_users.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-exports", "directory_exports.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-group-quotas", "directory_group_quotas.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-quotas", "directory_quotas.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services", "directory_services.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services/roles", "directory_services_roles.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services/roles/policies/management-access", "directory_services_roles_policies_management_access.json"))
	// // exporters = append(exporters, ApiPathExporterFunc(client, "/directory-services/test", "directory_services_test.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services/local/directory-services", "directory_services_local_directory_services.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services/local/groups", "directory_services_local_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services/local/groups/members", "directory_services_local_groups_members.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services/local/users", "directory_services_local_users.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-services/local/users/members", "directory_services_local_users_members.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-snapshots", "directory_snapshots.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/directory-user-quotas", "directory_user_quotas.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/dns", "dns.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/drives", "drives.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/file-systems", "file_systems.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/fleets", "fleets.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/fleets/fleet-key", "fleets_fleet_key.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/fleets/members", "fleets_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hardware", "hardware.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/host-groups", "host_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/host-groups/hosts", "host_groups_hosts.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/host-groups/performance", "host_groups_performance.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/host-groups/performance/by-array", "host_groups_performance_by_array.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/host-groups/protection-groups", "host_groups_protection_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/host-groups/space", "host_groups_space.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/host-groups/tags", "host_groups_tags.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts", "hosts.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts/host-groups", "hosts_host_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts/performance", "hosts_performance.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts/performance/balance", "hosts_performance_balance.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts/performance/by-array", "hosts_performance_by_array.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts/protection-groups", "hosts_protection_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts/space", "hosts_space.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/hosts/tags", "hosts_tags.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/kmip", "kmip.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/kmip/test", "kmip_test.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/log-targets", "log_targets.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/log-targets/file", "log_targets_file.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/log-targets/syslog", "log_targets_syslog.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/log-targets/syslog/settings", "log_targets_syslog_settings.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/log-targets/syslog/test", "log_targets_syslog_test.json"))
	// exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/maintenance-windows", "maintenance_windows.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/network-interfaces", "network_interfaces.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/network-interfaces/neighbors", "network_interfaces_neighbors.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/network-interfaces/performance", "network_interfaces_performance.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/network-interfaces/port-details", "network_interfaces_port_details.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/offloads", "offloads.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods", "pods.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/arrays", "pods_arrays.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/members", "pods_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/performance", "pods_performance.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/performance/by-array", "pods_performance_by_array.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/performance/replication", "pods_performance_replication.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/performance/replication/by-array", "pods_performance_replication_by_array.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/space", "pods_space.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pods/tags", "pods_tags.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pod-replica-links", "pod_replica_links.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pod-replica-links/lag", "pod_replica_links_lag.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pod-replica-links/performance/replication", "pod_replica_links_performance_replication.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/pod-replica-links/mappings/policies", "pod_replica_links_mappings_policies.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies", "policies.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/management-access", "policies_management_access.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/management-access/members", "policies_management_access_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/alert-watcher", "policies_alert_watcher.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/alert-watcher/members", "policies_alert_watcher_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/alert-watcher/rules", "policies_alert_watcher_rules.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/policies/alert-watcher/rules/test", "policies_alert_watcher_rules_test.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/audit-file", "policies_audit_file.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/audit-file/members", "policies_audit_file_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/autodir", "policies_autodir.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/autodir/members", "policies_autodir_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/members", "policies_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/nfs", "policies_nfs.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/nfs/client-rules", "policies_nfs_client_rules.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/nfs/members", "policies_nfs_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/password", "policies_password.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/quota", "policies_quota.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/quota/members", "policies_quota_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/quota/rules", "policies_quota_rules.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/smb", "policies_smb.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/smb/client-rules", "policies_smb_client_rules.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/smb/members", "policies_smb_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/snapshot", "policies_snapshot.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/snapshot/members", "policies_snapshot_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/snapshot/rules", "policies_snapshot_rules.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/user-group-quota", "policies_user_group_quota.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/user-group-quota/members", "policies_user_group_quota_members.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/policies/user-group-quota/rules", "policies_user_group_quota_rules.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/ports", "ports.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/ports/initiators", "ports_initiators.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/presets/workload", "presets_workload.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups", "protection_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/hosts", "protection_groups_hosts.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/host-groups", "protection_groups_host_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/performance/replication", "protection_groups_performance_replication.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/performance/replication/by-array", "protection_groups_performance_replication_by_array.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/space", "protection_groups_space.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/tags", "protection_groups_tags.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/targets", "protection_groups_targets.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-groups/volumes", "protection_groups_volumes.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-group-snapshots", "protection_group_snapshots.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-group-snapshots/tags", "protection_group_snapshots_tags.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/protection-group-snapshots/transfer", "protection_group_snapshots_transfer.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/realms", "realms.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/realms/performance", "realms_performance.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/realms/space", "realms_space.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/realms/tags", "realms_tags.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/remote-arrays", "remote_arrays.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/remote-pods", "remote_pods.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/remote-protection-groups", "remote_protection_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/remote-protection-group-snapshots", "remote_protection_group_snapshots.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/remote-protection-group-snapshots/transfer", "remote_protection_group_snapshots_transfer.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/remote-volume-snapshots", "remote_volume_snapshots.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/remote-volume-snapshots/transfer", "remote_volume_snapshots_transfer.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/resource-accesses", "resource_accesses.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/resource-accesses/status", "resource_accesses_status.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/servers", "servers.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/sessions", "sessions.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/smi-s", "smi_s.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/smtp-servers", "smtp_servers.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/snmp-agents", "snmp_agents.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/snmp-agents/mib", "snmp_agents_mib.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/snmp-managers", "snmp_managers.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/snmp-managers/test", "snmp_managers_test.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software", "software.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software-bundle", "software_bundle.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software-check", "software_check.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software-installations", "software_installations.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software-installation-steps", "software_installation_steps.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software-patches", "software_patches.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software-patches/catalog", "software_patches_catalog.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/software-versions", "software_versions.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/sso/saml2/idps", "sso_saml2_idps.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/sso/saml2/idps/test", "sso_saml2_idps_test.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/subnets", "subnets.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/subscriptions", "subscriptions.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/subscription-assets", "subscription_assets.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/support", "support.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/support/remote-assist-sessions", "support_remote_assist_sessions.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/support/remote-assist-sessions/settings", "support_remote_assist_sessions_settings.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/support/test", "support_test.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/support-diagnostics/details", "support_diagnostics_details.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/support-diagnostics/settings", "support_diagnostics_settings.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/syslog-servers", "syslog_servers.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/syslog-servers/settings", "syslog_servers_settings.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/syslog-servers/test", "syslog_servers_test.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/vchosts", "vchosts.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/vchosts/certificates", "vchosts_certificates.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/vchosts/endpoints", "vchosts_endpoints.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/vchost-connections", "vchost_connections.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/virtual-machines", "virtual_machines.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/virtual-machine-volume-snapshots", "virtual_machine_volume_snapshots.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/virtual-machine-snapshots", "virtual_machine_snapshots.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volumes", "volumes.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/volumes/diff", "volumes_diff.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volumes/performance", "volumes_performance.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volumes/performance/by-array", "volumes_performance_by_array.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volumes/protection-groups", "volumes_protection_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volumes/space", "volumes_space.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volumes/tags", "volumes_tags.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volumes/volume-groups", "volumes_volume_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-groups", "volume_groups.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-groups/performance", "volume_groups_performance.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-groups/space", "volume_groups_space.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-groups/volumes", "volume_groups_volumes.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-groups/tags", "volume_groups_tags.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-snapshots", "volume_snapshots.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-snapshots/transfer", "volume_snapshots_transfer.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/volume-snapshots/tags", "volume_snapshots_tags.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/workloads/placement-recommendations", "workloads_placement_recommendations.json"))
	exporters = append(exporters, ApiPathExporterFunc(ctx, client, "/workloads", "workloads.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/workloads/tags", "workloads_tags.json"))
	return exporters
}

func ApiPathExporterFunc(ctx context.Context, client *flashclient.FlashClient, apiPath string, fileName string) SaveFunc {
	if !strings.HasSuffix(fileName, ".json") {
		fileName += ".json"
	}
	return func(dir string) error {
		if err := client.RefreshSession(ctx); err != nil {
			return fmt.Errorf("failed to refresh session for %s: %w", apiPath, err)
		}

		var result map[string]json.RawMessage
		var items []json.RawMessage
		seen := make(map[string]bool)
		token := ""
		for {
			var page map[string]json.RawMessage
			request := client.RestClient.R().SetContext(ctx).SetResult(&page)
			if token != "" {
				request.SetQueryParam("continuation_token", token)
			}
			res, err := request.Get(apiPath)
			if err != nil {
				return fmt.Errorf("failed to get API result for %s: %w", apiPath, err)
			} else if res.StatusCode() == http.StatusNotFound {
				return fmt.Errorf("API path %s not found (404): %w", apiPath, ErrExportOnInvalidPath)
			} else if res.StatusCode() != http.StatusOK {
				return fmt.Errorf("failed to get API result for %s, got status code %d", apiPath, res.StatusCode())
			}
			if result == nil {
				result = page
			}
			var pageItems []json.RawMessage
			if raw, ok := page["items"]; ok {
				if err := json.Unmarshal(raw, &pageItems); err != nil {
					return fmt.Errorf("invalid items for %s: %w", apiPath, err)
				}
				items = append(items, pageItems...)
			}
			token = res.Header().Get("x-next-token")
			if token == "" && len(page["continuation_token"]) > 0 {
				if err := json.Unmarshal(page["continuation_token"], &token); err != nil {
					return fmt.Errorf("invalid continuation token for %s: %w", apiPath, err)
				}
			}
			var more bool
			if len(page["more_items_remaining"]) > 0 {
				if err := json.Unmarshal(page["more_items_remaining"], &more); err != nil {
					return fmt.Errorf("invalid pagination status for %s: %w", apiPath, err)
				}
			}
			if token == "" {
				if more {
					return fmt.Errorf("incomplete export for %s: more items remain without a continuation token", apiPath)
				}
				break
			}
			if seen[token] {
				return fmt.Errorf("incomplete export for %s: repeated continuation token", apiPath)
			}
			seen[token] = true
		}
		if len(seen) > 0 {
			data, err := json.Marshal(items)
			if err != nil {
				return fmt.Errorf("marshal items for %s: %w", fileName, err)
			}
			result["items"] = data
			delete(result, "continuation_token")
			result["more_items_remaining"] = json.RawMessage("false")
		}
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal %s: %w", fileName, err)
		}
		path := filepath.Join(dir, fileName)
		if err := os.WriteFile(path, data, 0644); err != nil {
			return fmt.Errorf("write result for %s: %w", fileName, err)
		}
		return nil
	}
}

func ExportArrayToDir(ctx context.Context, client *flashclient.FlashClient, dirPath string) error {
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return fmt.Errorf("create output directory %s: %w", dirPath, err)
	}

	exporters := []SaveFunc{}

	versions, err := client.GetVersions(ctx)
	if err != nil {
		return fmt.Errorf("failed to get versions from client: %w", err)
	}
	exporters = append(exporters, VersionsSaveFunc("versions.json", versions))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/volumes", "volumes.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/volume-groups", "volume_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/hosts", "hosts.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/host-groups", "host_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/protection-groups", "protection_groups.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/protection-groups/hosts", "protection_groups_members_host.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/protection-groups/host-groups", "protection_groups_members_host_group.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/protection-groups/volumes", "protection_groups_members_volume.json"))
	// exporters = append(exporters, ApiPathExporterFunc(client, "/pods", "pods.json"))

	exporters = append(exporters, allExporters(ctx, client)...)

	var exportErrors []error
	for _, exporter := range exporters {
		if err := exporter(dirPath); err != nil {
			exportErrors = append(exportErrors, err)
			if ctx.Err() != nil {
				break
			}
		}
	}

	return errors.Join(exportErrors...)
}
