/***************************************************************************
 * ========================================================================
 * Copyright (c) 2025 Broadcom Inc. and/or its subsidiaries. All Rights Reserved. Broadcom Confidential.
 * ========================================================================
 */

package avi

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var apipooldata = `{
        "name": "Pool-abc",
        "tenant_ref": "/api/tenant/?name=admin",
        "ignore_servers": false,
        "servers": [{
            "ratio": 1,
            "ip": {
                "type": "V4",
                "addr": "10.90.64.66"
            },
            "hostname": "10.90.64.66",
            "port": 8080,
            "enabled": true
        }],
        "fail_action": {
            "type": "FAIL_ACTION_CLOSE_CONN"
        }
    }`

// Testcase to test conversion of avidata to schema and schema to avidata
// apidata of pool object shoud be equal after conversion of schema to avidata
func TestAPIDataToSchemaViceVersa(t *testing.T) {
	s := ResourcePoolSchema()
	var apidata interface{}
	err := json.Unmarshal([]byte(apipooldata), &apidata)
	if err != nil {
		t.Errorf("ERROR: Error during JSON unmarshal.")
		t.Fail()
	}
	apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"] = int64(apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"].(float64))
	apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"] = int64(apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"].(float64))
	// Preprocess apidata for bool, float, int conversion
	apidata, err = PreprocessAPIRes(apidata, s)
	if err != nil {
		t.Errorf("ERROR:PreprocessAPIRes modifying api response object for data type conversion %v\n", err)
	}
	// Converting apidata into schema
	if schemadata, err := APIDataToSchema(apidata, nil, nil); err != nil {
		t.Errorf("ERROR: APIDataToSchema conversion failed with error %v", err)
	} else {
		// Converting schema into avidata
		data, _ := SchemaToAviData(schemadata.(*schema.Set).List()[0], s)
		var initialData interface{}
		err := json.Unmarshal([]byte(apipooldata), &initialData)
		if err != nil {
			t.Errorf("ERROR: Error during JSON unmarshal.")
			t.Fail()
		}
		initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"] = int64(initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"].(float64))
		initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"] = int64(initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"].(float64))
		// Return false for not equals
		if !reflect.DeepEqual(initialData, data) {
			t.Fail()
		}
	}
}

// ---------------------------------------------------------------------------
// AV-303052: removing the last server from avi_pool must be planned.
//
// These tests run the real plan hook (suppressHostnameServerIPDiff, set as
// CustomizeDiff on the avi_pool resource). They build the old state with
// d.Set and the new config as a cty value, the way Terraform hands it to the
// provider, so d.GetRawConfig() works inside the hook.
// ---------------------------------------------------------------------------

// poolTestServer describes one server for the tests below.
type poolTestServer struct {
	addr     string
	hostname string
	dns      bool // resolve_server_by_dns
}

// poolTestState builds the saved state of an avi_pool that has the given servers.
func poolTestState(t *testing.T, res *schema.Resource, servers []poolTestServer) *terraform.InstanceState {
	t.Helper()
	d := res.TestResourceData()
	d.SetId("pool-test")
	if err := d.Set("name", "pool-test"); err != nil {
		t.Fatalf("setting name in state: %v", err)
	}
	list := make([]interface{}, 0, len(servers))
	for _, s := range servers {
		dns := "false"
		if s.dns {
			dns = "true"
		}
		list = append(list, map[string]interface{}{
			"ip": []interface{}{
				map[string]interface{}{"addr": s.addr, "type": "V4"},
			},
			"hostname":              s.hostname,
			"resolve_server_by_dns": dns,
			"ratio":                 "1",
			"enabled":               "true",
		})
	}
	if err := d.Set("servers", list); err != nil {
		t.Fatalf("setting servers in state: %v", err)
	}
	return d.State()
}

// poolTestConfig builds the new configuration. servers == nil or empty means
// the .tf file has no servers blocks at all. ignore == nil means ignore_servers
// is not written in the file.
//
// The config is also stored in st.RawConfig. The SDK hands d.GetRawConfig()
// the value kept in the state's RawConfig field, and Terraform fills that field
// in a real plan, so the tests must do the same.
func poolTestConfig(t *testing.T, res *schema.Resource, servers []poolTestServer, ignore *bool, st *terraform.InstanceState) *terraform.ResourceConfig {
	t.Helper()
	d := res.TestResourceData()
	// d.State() returns nil for an object without an ID, so set one.
	d.SetId("pool-test")
	if err := d.Set("name", "pool-test"); err != nil {
		t.Fatalf("setting name in config: %v", err)
	}
	if ignore != nil {
		if err := d.Set("ignore_servers", *ignore); err != nil {
			t.Fatalf("setting ignore_servers in config: %v", err)
		}
	}
	if len(servers) > 0 {
		list := make([]interface{}, 0, len(servers))
		for _, s := range servers {
			srv := map[string]interface{}{
				"ip": []interface{}{
					map[string]interface{}{"addr": s.addr, "type": "V4"},
				},
				"resolve_server_by_dns": "false",
			}
			if s.dns {
				srv["resolve_server_by_dns"] = "true"
			}
			if s.hostname != "" {
				srv["hostname"] = s.hostname
			}
			list = append(list, srv)
		}
		if err := d.Set("servers", list); err != nil {
			t.Fatalf("setting servers in config: %v", err)
		}
	}
	// Turn the values into the cty value Terraform would send, without
	// importing the cty package by name.
	block := schema.InternalMap(res.Schema).CoreConfigSchema()
	val, err := schema.StateValueFromInstanceState(d.State(), block.ImpliedType())
	if err != nil {
		t.Fatalf("building config value: %v", err)
	}
	st.RawConfig = val
	return terraform.NewResourceConfigShimmed(val, block)
}

// poolServersCountChange runs the plan and returns the planned change of the
// number of servers. changed is false when the plan leaves the servers list as
// it was in state.
func poolServersCountChange(t *testing.T, state []poolTestServer, config []poolTestServer, ignore *bool) (oldN, newN string, changed bool) {
	t.Helper()
	res := resourceAviPool()
	st := poolTestState(t, res, state)
	cfg := poolTestConfig(t, res, config, ignore, st)
	diff, err := res.Diff(context.Background(), st, cfg, nil)
	if err != nil {
		t.Fatalf("plan failed: %v", err)
	}
	if diff == nil {
		return "", "", false
	}
	attr, ok := diff.Attributes["servers.#"]
	if !ok || attr.Old == attr.New {
		return "", "", false
	}
	return attr.Old, attr.New, true
}

func boolPtr(b bool) *bool { return &b }

var (
	poolSrvA    = poolTestServer{addr: "10.1.1.1"}
	poolSrvB    = poolTestServer{addr: "10.1.1.2"}
	poolSrvC    = poolTestServer{addr: "10.1.1.3"}
	poolFQDNOne = poolTestServer{addr: "0.0.0.0", hostname: "app.example.com", dns: true}
	// what the controller stores after resolving app.example.com to 3 addresses
	poolFQDNResolved = []poolTestServer{
		{addr: "20.0.0.1", hostname: "app.example.com", dns: true},
		{addr: "20.0.0.2", hostname: "app.example.com", dns: true},
		{addr: "20.0.0.3", hostname: "app.example.com", dns: true},
	}
)

// Removing servers from the config must be planned, including the last one
// (the bug). When ignore_servers is not set to true, a config with no servers
// blocks means "the pool has no servers".
func TestPoolServersPlanRemoval(t *testing.T) {
	tests := []struct {
		name    string
		state   []poolTestServer
		config  []poolTestServer
		ignore  *bool
		changed bool
		oldN    string
		newN    string
	}{
		{name: "remove the last server (1 to 0), ignore_servers not written",
			state: []poolTestServer{poolSrvA}, config: nil, changed: true, oldN: "1", newN: "0"},
		{name: "remove all servers (2 to 0), ignore_servers not written",
			state: []poolTestServer{poolSrvA, poolSrvB}, config: nil, changed: true, oldN: "2", newN: "0"},
		{name: "remove all servers (3 to 0), ignore_servers not written",
			state: []poolTestServer{poolSrvA, poolSrvB, poolSrvC}, config: nil, changed: true, oldN: "3", newN: "0"},
		{name: "remove the last server, ignore_servers = false written",
			state: []poolTestServer{poolSrvA}, config: nil, ignore: boolPtr(false), changed: true, oldN: "1", newN: "0"},
		{name: "remove all servers, empty config slice instead of nil",
			state: []poolTestServer{poolSrvA, poolSrvB}, config: []poolTestServer{}, changed: true, oldN: "2", newN: "0"},
		{name: "remove one of two servers (2 to 1)",
			state: []poolTestServer{poolSrvA, poolSrvB}, config: []poolTestServer{poolSrvA}, changed: true, oldN: "2", newN: "1"},
		{name: "remove one of two servers, ignore_servers = false written",
			state: []poolTestServer{poolSrvA, poolSrvB}, config: []poolTestServer{poolSrvA}, ignore: boolPtr(false), changed: true, oldN: "2", newN: "1"},
		{name: "remove one of three servers (3 to 2)",
			state: []poolTestServer{poolSrvA, poolSrvB, poolSrvC}, config: []poolTestServer{poolSrvA, poolSrvB}, changed: true, oldN: "3", newN: "2"},
		{name: "FQDN pool with 3 resolved servers, all servers blocks removed",
			state: poolFQDNResolved, config: nil, changed: true, oldN: "3", newN: "0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oldN, newN, changed := poolServersCountChange(t, tc.state, tc.config, tc.ignore)
			if changed != tc.changed {
				t.Fatalf("servers change planned = %v, want %v (old %q new %q)", changed, tc.changed, oldN, newN)
			}
			if changed && (oldN != tc.oldN || newN != tc.newN) {
				t.Errorf("servers.# planned as %q -> %q, want %q -> %q", oldN, newN, tc.oldN, tc.newN)
			}
		})
	}
}

// Cases where the plan must NOT touch the servers list.
func TestPoolServersPlanNoServerChange(t *testing.T) {
	tests := []struct {
		name   string
		state  []poolTestServer
		config []poolTestServer
		ignore *bool
	}{
		{name: "no servers in state, none in config",
			state: nil, config: nil},
		{name: "no servers in state, none in config, ignore_servers = false written",
			state: nil, config: nil, ignore: boolPtr(false)},
		{name: "no servers in state, none in config, ignore_servers = true",
			state: nil, config: nil, ignore: boolPtr(true)},
		{name: "ignore_servers = true keeps servers that exist in state (1 server)",
			state: []poolTestServer{poolSrvA}, config: nil, ignore: boolPtr(true)},
		{name: "ignore_servers = true keeps servers that exist in state (3 servers)",
			state: []poolTestServer{poolSrvA, poolSrvB, poolSrvC}, config: nil, ignore: boolPtr(true)},
		{name: "same two servers in config and state",
			state: []poolTestServer{poolSrvA, poolSrvB}, config: []poolTestServer{poolSrvA, poolSrvB}},
		{name: "same single server in config and state",
			state: []poolTestServer{poolSrvA}, config: []poolTestServer{poolSrvA}},
		{name: "FQDN server in config, controller resolved it to 3 addresses (hostname fix)",
			state: poolFQDNResolved, config: []poolTestServer{poolFQDNOne}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oldN, newN, changed := poolServersCountChange(t, tc.state, tc.config, tc.ignore)
			if changed {
				t.Fatalf("plan changes servers.# from %q to %q, want no change to the servers list", oldN, newN)
			}
		})
	}
}

// Adding servers must still work.
func TestPoolServersPlanAddition(t *testing.T) {
	tests := []struct {
		name   string
		state  []poolTestServer
		config []poolTestServer
		oldN   string
		newN   string
	}{
		{name: "first server added to an empty pool",
			state: nil, config: []poolTestServer{poolSrvA}, oldN: "0", newN: "1"},
		{name: "two servers added to an empty pool",
			state: nil, config: []poolTestServer{poolSrvA, poolSrvB}, oldN: "0", newN: "2"},
		{name: "second server added",
			state: []poolTestServer{poolSrvA}, config: []poolTestServer{poolSrvA, poolSrvB}, oldN: "1", newN: "2"},
		{name: "first FQDN server added to an empty pool",
			state: nil, config: []poolTestServer{poolFQDNOne}, oldN: "0", newN: "1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oldN, newN, changed := poolServersCountChange(t, tc.state, tc.config, nil)
			if !changed {
				t.Fatalf("expected servers.# to change from %q to %q, plan left it alone", tc.oldN, tc.newN)
			}
			if oldN != tc.oldN || newN != tc.newN {
				t.Errorf("servers.# planned as %q -> %q, want %q -> %q", oldN, newN, tc.oldN, tc.newN)
			}
		})
	}
}

// When ignore_servers is not known at plan time (for example it comes from
// another resource's output), the plan must leave the servers list alone.
func TestPoolServersPlanIgnoreServersUnknown(t *testing.T) {
	res := resourceAviPool()
	st := poolTestState(t, res, []poolTestServer{poolSrvA})
	cfg := poolTestConfig(t, res, nil, nil, st)
	m := st.RawConfig.AsValueMap()
	m["ignore_servers"] = cty.UnknownVal(cty.Bool)
	st.RawConfig = cty.ObjectVal(m)
	diff, err := res.Diff(context.Background(), st, cfg, nil)
	if err != nil {
		t.Fatalf("plan failed: %v", err)
	}
	if diff == nil {
		return
	}
	if attr, ok := diff.Attributes["servers.#"]; ok && attr.Old != attr.New {
		t.Fatalf("plan changes servers.# from %q to %q with ignore_servers unknown, want no change", attr.Old, attr.New)
	}
}

// clearServersIfNotConfigured must empty servers only when the config has no
// servers blocks.
func TestClearServersIfNotConfigured(t *testing.T) {
	tests := []struct {
		name   string
		state  []poolTestServer
		config []poolTestServer
		want   int
	}{
		{name: "no servers blocks in config, 2 servers in state",
			state: []poolTestServer{poolSrvA, poolSrvB}, config: nil, want: 0},
		{name: "empty config slice, 1 server in state",
			state: []poolTestServer{poolSrvA}, config: []poolTestServer{}, want: 0},
		{name: "FQDN pool resolved to 3 servers, no servers blocks in config",
			state: poolFQDNResolved, config: nil, want: 0},
		{name: "servers in config, servers kept",
			state: []poolTestServer{poolSrvA, poolSrvB}, config: []poolTestServer{poolSrvA, poolSrvB}, want: 2},
		{name: "FQDN server in config, resolved servers kept",
			state: poolFQDNResolved, config: []poolTestServer{poolFQDNOne}, want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := resourceAviPool()
			st := poolTestState(t, res, tc.state)
			poolTestConfig(t, res, tc.config, nil, st)
			d := res.Data(st)
			clearServersIfNotConfigured(d)
			if got := len(d.Get("servers").([]interface{})); got != tc.want {
				t.Fatalf("servers after clearServersIfNotConfigured = %d, want %d", got, tc.want)
			}
		})
	}
}

// Testcase to test conversion of avidata to schema and schema to avidata on updated avidata
// apidata of pool object shoud not be equal after conversion of schema to avidata
func TestAPIDataToSchemaWithUpdatedApiData(t *testing.T) {
	s := ResourcePoolSchema()
	var apidata interface{}
	err := json.Unmarshal([]byte(apipooldata), &apidata)
	if err != nil {
		t.Errorf("ERROR: Error during JSON unmarshal.")
		t.Fail()
	}
	apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"] = int64(apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"].(float64))
	apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"] = int64(apidata.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"].(float64))
	// Preprocess apidata for bool, float, int conversion
	apidata, err = PreprocessAPIRes(apidata, s)
	if err != nil {
		t.Errorf("ERROR:PreprocessAPIRes modifying api response object for data type conversion %v\n", err)
	}
	// converting apidata into schema
	if schemadata, err := APIDataToSchema(apidata, nil, nil); err != nil {
		t.Errorf("ERROR: APIDataToSchema conversion failed with error %v", err)
	} else {
		// Updating the actual configuration of pool object
		var initialData interface{}
		err := json.Unmarshal([]byte(apipooldata), &initialData)
		if err != nil {
			t.Errorf("ERROR: Error during JSON unmarshal.")
			t.Fail()
		}
		initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"] = int64(initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["ratio"].(float64))
		initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"] = int64(initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["port"].(float64))
		initialData.(map[string]interface{})["servers"].([]interface{})[0].(map[string]interface{})["enabled"] = false

		// Converting schema into avidata.
		data, _ := SchemaToAviData(schemadata.(*schema.Set).List()[0], s)
		// Return false for not equal,
		if reflect.DeepEqual(apidata, data) {
			t.Fail()
		}
	}
}
