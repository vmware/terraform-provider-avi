// Copyright 2026 VMware, Inc.
// SPDX-License-Identifier: Mozilla Public License 2.0

package avi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/go-cty/cty/msgpack"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/vmware/alb-sdk/go/clients"
	"github.com/vmware/alb-sdk/go/session"
)

// These tests send the same requests as Terraform does during plan and apply to
// the provider. They need neither the Terraform CLI nor an Avi controller.

const testPoolUUID = "pool-1"

var testPoolType = resourceAviPool().CoreConfigSchema().ImpliedType()

// testNestedBlock returns a block with the given attributes set.
func testNestedBlock(r *schema.Resource, attrs map[string]cty.Value) cty.Value {
	vals := r.CoreConfigSchema().EmptyValue().AsValueMap()
	delete(vals, "id") // only exists on the top level
	for k, v := range attrs {
		vals[k] = v
	}
	return cty.ObjectVal(vals)
}

func testPoolServer(addr string, attrs map[string]cty.Value) cty.Value {
	vals := map[string]cty.Value{
		"ip": cty.SetVal([]cty.Value{testNestedBlock(ResourceIpAddrSchema(), map[string]cty.Value{
			"addr": cty.StringVal(addr),
			"type": cty.StringVal("V4"),
		})}),
	}
	for k, v := range attrs {
		vals[k] = v
	}
	return testNestedBlock(ResourceServerSchema(), vals)
}

func testPoolServerList(servers ...cty.Value) cty.Value {
	if len(servers) == 0 {
		return cty.ListValEmpty(testPoolType.AttributeType("servers").ElementType())
	}
	return cty.ListVal(servers)
}

// testPool returns a pool as in the configuration, or, with exists set, as in the state.
func testPool(servers cty.Value, exists bool) cty.Value {
	vals := resourceAviPool().CoreConfigSchema().EmptyValue().AsValueMap()
	vals["name"] = cty.StringVal("testPool")
	vals["servers"] = servers
	if exists {
		vals["id"] = cty.StringVal("https://controller/api/pool/" + testPoolUUID)
		vals["uuid"] = cty.StringVal(testPoolUUID)
	}
	return cty.ObjectVal(vals)
}

func testEncodePool(t *testing.T, val cty.Value) *tfprotov5.DynamicValue {
	t.Helper()
	b, err := msgpack.Marshal(val, testPoolType)
	if err != nil {
		t.Fatal(err)
	}
	return &tfprotov5.DynamicValue{MsgPack: b}
}

func testDecodePoolServers(t *testing.T, val *tfprotov5.DynamicValue) cty.Value {
	t.Helper()
	pool, err := msgpack.Unmarshal(val.MsgPack, testPoolType)
	if err != nil {
		t.Fatal(err)
	}
	return pool.GetAttr("servers")
}

func testCheckDiagnostics(t *testing.T, diags []*tfprotov5.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		t.Fatalf("unexpected diagnostic: %s: %s", d.Summary, d.Detail)
	}
}

func testPlanPool(t *testing.T, p *schema.Provider, oldServers, newServers cty.Value) *tfprotov5.PlanResourceChangeResponse {
	t.Helper()
	resp, err := schema.NewGRPCProviderServer(p).PlanResourceChange(context.Background(), &tfprotov5.PlanResourceChangeRequest{
		TypeName:         "avi_pool",
		PriorState:       testEncodePool(t, testPool(oldServers, true)),
		ProposedNewState: testEncodePool(t, testPool(newServers, true)),
		Config:           testEncodePool(t, testPool(newServers, false)),
	})
	if err != nil {
		t.Fatal(err)
	}
	testCheckDiagnostics(t, resp.Diagnostics)
	return resp
}

func TestAviPoolPlanServers(t *testing.T) {
	dnsServer := map[string]cty.Value{
		"hostname":              cty.StringVal("www.example.com"),
		"resolve_server_by_dns": cty.StringVal("true"),
	}
	twoServers := testPoolServerList(testPoolServer("192.0.2.31", nil), testPoolServer("192.0.2.32", nil))

	cases := map[string]struct {
		oldServers cty.Value
		newServers cty.Value
		expected   []string
	}{
		"remove one server": {
			oldServers: twoServers,
			newServers: testPoolServerList(testPoolServer("192.0.2.31", nil)),
			expected:   []string{"192.0.2.31"},
		},
		"remove all servers": {
			oldServers: twoServers,
			newServers: testPoolServerList(),
			expected:   []string{},
		},
		"keep resolved servers": {
			oldServers: testPoolServerList(testPoolServer("192.0.2.31", dnsServer), testPoolServer("192.0.2.32", dnsServer)),
			newServers: testPoolServerList(testPoolServer("0.0.0.0", dnsServer)),
			expected:   []string{"192.0.2.31", "192.0.2.32"},
		},
		"remove all resolved servers": {
			oldServers: testPoolServerList(testPoolServer("192.0.2.31", dnsServer), testPoolServer("192.0.2.32", dnsServer)),
			newServers: testPoolServerList(),
			expected:   []string{},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resp := testPlanPool(t, Provider(), tc.oldServers, tc.newServers)

			actual := []string{}
			for _, server := range testDecodePoolServers(t, resp.PlannedState).AsValueSlice() {
				ip := server.GetAttr("ip").AsValueSlice()[0]
				actual = append(actual, ip.GetAttr("addr").AsString())
			}
			if strings.Join(actual, ",") != strings.Join(tc.expected, ",") {
				t.Errorf("expected planned servers %v, got %v", tc.expected, actual)
			}
		})
	}

	t.Run("number of servers is not known", func(t *testing.T) {
		resp := testPlanPool(t, Provider(), twoServers, cty.UnknownVal(testPoolType.AttributeType("servers")))
		if servers := testDecodePoolServers(t, resp.PlannedState); servers.IsKnown() && servers.LengthInt() == 0 {
			t.Error("expected the plan not to remove the servers")
		}
	})
}

func TestAviPoolApplyRemovesAllServers(t *testing.T) {
	var mu sync.Mutex
	var putBody map[string]interface{}

	// A minimal Avi controller: it accepts any login and stores the pool.
	controller := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !strings.HasSuffix(r.URL.Path, "/api/pool/"+testPoolUUID) {
			http.SetCookie(w, &http.Cookie{Name: "csrftoken", Value: "token"})
			http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "session"})
			http.SetCookie(w, &http.Cookie{Name: "avi-sessionid", Value: "session"})
			_, _ = io.WriteString(w, `{}`)
			return
		}

		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPut {
			putBody = map[string]interface{}{}
			if err := json.NewDecoder(r.Body).Decode(&putBody); err != nil {
				t.Errorf("cannot decode the request: %v", err)
			}
		}
		pool := map[string]interface{}{"name": "testPool", "uuid": testPoolUUID}
		if servers, ok := putBody["servers"]; ok {
			pool["servers"] = servers
		}
		_ = json.NewEncoder(w).Encode(pool)
	}))
	defer controller.Close()

	client, err := clients.NewAviClient(
		strings.TrimPrefix(controller.URL, "https://"), "admin",
		session.SetPassword("password"),
		session.SetTenant("admin"),
		session.SetInsecure,
		session.SetLazyAuthentication(true))
	if err != nil {
		t.Fatal(err)
	}

	p := Provider()
	p.SetMeta(client)

	oldServers := testPoolServerList(testPoolServer("192.0.2.31", nil), testPoolServer("192.0.2.32", nil))
	newServers := testPoolServerList()
	plan := testPlanPool(t, p, oldServers, newServers)

	resp, err := schema.NewGRPCProviderServer(p).ApplyResourceChange(context.Background(), &tfprotov5.ApplyResourceChangeRequest{
		TypeName:       "avi_pool",
		PriorState:     testEncodePool(t, testPool(oldServers, true)),
		PlannedState:   plan.PlannedState,
		Config:         testEncodePool(t, testPool(newServers, false)),
		PlannedPrivate: plan.PlannedPrivate,
	})
	if err != nil {
		t.Fatal(err)
	}
	testCheckDiagnostics(t, resp.Diagnostics)

	mu.Lock()
	defer mu.Unlock()
	if putBody == nil {
		t.Fatal("expected the pool to be updated")
	}
	if servers, ok := putBody["servers"]; ok {
		t.Errorf("expected an update without servers, got %v", servers)
	}
	if n := testDecodePoolServers(t, resp.NewState).LengthInt(); n != 0 {
		t.Errorf("expected no servers in the new state, got %d", n)
	}
}
