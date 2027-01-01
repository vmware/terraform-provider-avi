/***************************************************************************
 * ========================================================================
 * Copyright (c) 2026 Broadcom Inc. and/or its subsidiaries. All Rights Reserved. Broadcom Confidential.
 * ========================================================================
 */

/*
 * Copyright (c) 2017. Avi Networks.
 * Author: Gaurav Rastogi (grastogi@avinetworks.com)
 *
 */
package avi

import (
	"crypto/rand"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/vmware/alb-sdk/go/clients"
	"github.com/vmware/alb-sdk/go/session"
)

var testAccProviders map[string]*schema.Provider
var testAccProvider *schema.Provider

func init() {
	testAccProvider = Provider()
	testAccProviders = map[string]*schema.Provider{
		"avi": testAccProvider,
	}
}

func TestProvider(t *testing.T) {

	if err := Provider().InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}

	// Validating Schema for Provider

	var configs = map[string]interface{}{"avi_username": "",
		"avi_controller": "", "avi_password": "", "avi_tenant": "", "avi_api_timeout": 0}

	diags := Provider().Validate(
		&terraform.ResourceConfig{Config: configs})
	if diags.HasError() {
		t.Fatalf("err: %s", diags[0].Detail)
	}

	// Validating pool resource in avi provider and datasource for pool
	var poolconfigsData = map[string]interface{}{"name": ""}

	diags = Provider().ValidateDataSource("avi_pool",
		&terraform.ResourceConfig{Config: poolconfigsData})
	if diags.HasError() {
		t.Fatalf("err: %s", diags[0].Detail)
	}

	var poolconfigsRes = map[string]interface{}{"name": "", "uuid": "",
		"health_monitor_refs": make([]string, 0), "servers": make([]string, 0),
		"fail_action": make([]string, 0)}

	diags = Provider().ValidateResource("avi_pool",
		&terraform.ResourceConfig{Config: poolconfigsRes})
	if diags.HasError() {
		t.Fatalf("err: %s", diags[0].Detail)
	}

	// Validating pool resource in avi provider and datasource for pool

	var hmconfigsData = map[string]interface{}{"name": ""}

	diags = Provider().ValidateDataSource(
		"avi_healthmonitor", &terraform.ResourceConfig{Config: hmconfigsData})
	if diags.HasError() {
		t.Fatalf("err: %s", diags[0].Detail)
	}

	var hmconfigsRes = map[string]interface{}{"name": "", "uuid": "",
		"type": ""}

	diags = Provider().ValidateResource(
		"avi_healthmonitor", &terraform.ResourceConfig{Config: hmconfigsRes})
	if diags.HasError() {
		t.Fatalf("err: %s", diags[0].Detail)
	}
}

func testAccPreCheck(t *testing.T) {
	var timeout time.Duration
	if tm, err := strconv.Atoi(os.Getenv("AVI_API_TIMEOUT")); err == nil {
		timeout = time.Duration(tm) * time.Second
	}

	config := Credentials{
		Username:   os.Getenv("AVI_USERNAME"),
		Password:   os.Getenv("AVI_PASSWORD"),
		Controller: os.Getenv("AVI_CONTROLLER"),
		Tenant:     os.Getenv("AVI_TENANT"),
		Version:    os.Getenv("AVI_VERSION"),
		AuthToken:  os.Getenv("AVI_AUTHTOKEN"),
		Timeout:    timeout,
	}

	if config.Controller == "" {
		t.Fatalf("AVI_CONTROLLER must be set for acceptance test")
	}

	if config.Password == "" && config.AuthToken == "" {
		t.Fatalf("AVI_PASSWORD or AVI_AUTHTOKEN must be set for acceptance test")
	}

	if config.Username == "" {
		config.Username = "admin"
	}
	if config.Tenant == "" {
		config.Tenant = "admin"
	}
	if config.Version == "" {
		config.Version = "18.2.8"
	}

	errs := os.Setenv("AVI_SUPPRESS_SENSITIVE_FIELDS_DIFF", "true")
	if errs != nil {
		t.Fatalf("Unable to set env variable AVI_SUPPRESS_SENSITIVE_FIELDS_DIFF. Error: %s", errs)
	}

	_, err := clients.NewAviClient(
		config.Controller, config.Username,
		session.SetPassword(config.Password),
		session.SetTenant(config.Tenant),
		session.SetVersion(config.Version),
		session.SetAuthToken(config.AuthToken),
		session.SetInsecure, session.SetTimeout(config.Timeout))

	if err != nil {
		t.Fatalf("%+v", err)
	}
}

// testAccPasswordPlaceholder is the password text in the generated test configs of the test
// user. It is replaced by a generated password before the config is used.
const testAccPasswordPlaceholder = "var.AVI_PASSWORD"

// testAccTestPassword is generated once per test run, so no password is stored in the repo.
var testAccTestPassword = testAccRandomPassword()

// testAccFillTestPassword replaces the password placeholder in a test config.
func testAccFillTestPassword(config string) string {
	return strings.ReplaceAll(config, testAccPasswordPlaceholder, testAccTestPassword)
}

// testAccRandomPassword returns a 16 character password that meets the controller
// password policy. The special characters are the controller's allowed ones, minus
// $ and % so the value is safe inside a Terraform string.
func testAccRandomPassword() string {
	sets := []string{
		"abcdefghijklmnopqrstuvwxyz",
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		"0123456789",
		"!@#^&*()~",
	}
	all := strings.Join(sets, "")
	pw := make([]byte, 0, 16)
	for _, s := range sets {
		pw = append(pw, s[testAccRandomInt(len(s))])
	}
	for len(pw) < 16 {
		pw = append(pw, all[testAccRandomInt(len(all))])
	}
	for i := len(pw) - 1; i > 0; i-- {
		j := testAccRandomInt(i + 1)
		pw[i], pw[j] = pw[j], pw[i]
	}
	return string(pw)
}

func testAccRandomInt(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err)
	}
	return int(v.Int64())
}

// testAccNewSession logs in to the controller as the given user.
func testAccNewSession(username, password string) (*clients.AviClient, error) {
	return clients.NewAviClient(
		os.Getenv("AVI_CONTROLLER"), username,
		session.SetPassword(password),
		session.SetTenant("admin"),
		session.SetVersion(os.Getenv("AVI_VERSION")),
		session.SetInsecure)
}

// testAccDeleteUserIfExists deletes the named user, left behind by an earlier run that was
// stopped before it could clean up. It does nothing if the user does not exist.
func testAccDeleteUserIfExists(t *testing.T, name string) {
	client, err := testAccNewSession(os.Getenv("AVI_USERNAME"), os.Getenv("AVI_PASSWORD"))
	if err != nil {
		t.Fatalf("login to the controller failed: %v", err)
	}
	var res map[string]interface{}
	if err := client.AviSession.Get("api/user?name="+name, &res); err != nil {
		t.Fatalf("looking up user %s failed: %v", name, err)
	}
	results, _ := res["results"].([]interface{})
	for _, r := range results {
		obj, _ := r.(map[string]interface{})
		uuid, _ := obj["uuid"].(string)
		if uuid == "" {
			continue
		}
		if err := client.AviSession.Delete("api/user/" + uuid); err != nil {
			t.Fatalf("deleting leftover user %s failed: %v", name, err)
		}
	}
}

// testAccUploadCustomIpamScript uploads the script that the custom IPAM test profile points to
// (controller://ipamdnsscripts/my_custom_ipam.py). The controller rejects a CUSTOM_DNS profile
// if that file is not already on the controller.
func testAccUploadCustomIpamScript(t *testing.T) {
	dir, err := os.MkdirTemp("", "ipamdnsscript")
	if err != nil {
		t.Fatalf("cannot create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)
	script := filepath.Join(dir, "my_custom_ipam.py")
	body := "def usable_domains(user_string, cloud_info=None):\n    return []\n"
	if err := os.WriteFile(script, []byte(body), 0600); err != nil {
		t.Fatalf("cannot write script: %v", err)
	}
	f, err := os.Open(script)
	if err != nil {
		t.Fatalf("cannot open script: %v", err)
	}
	defer f.Close()
	client, err := testAccNewSession(os.Getenv("AVI_USERNAME"), os.Getenv("AVI_PASSWORD"))
	if err != nil {
		t.Fatalf("cannot open session to controller: %v", err)
	}
	if err := client.AviSession.PostMultipartRequest("POST", "ipamdnsscripts", f); err != nil {
		t.Fatalf("cannot upload custom IPAM script: %v", err)
	}
}
