/***************************************************************************
 * ========================================================================
 * Copyright (c) 2026 Broadcom Inc. and/or its subsidiaries. All Rights Reserved. Broadcom Confidential.
 * ========================================================================
 */

package avi

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/vmware/alb-sdk/go/clients"
)

// avi_useraccount changes the password of the user the provider is logged in
// as. The test used to do that to the admin user and then change it back, which
// fails on a controller with password history ("Password cannot be repeated!")
// and leaves the admin password changed for every test that runs after it.
//
// This version creates its own user with avi_user. It then logs in as that user,
// runs the avi_useraccount create and update functions twice against the
// controller (so no password is ever reused), and checks on the controller that
// the last password works, the first one no longer does, and that the session
// the provider holds keeps working after the change. The admin password is
// never touched. A user left over from an earlier stopped run is deleted first.
//
// A second provider block cannot be used for this, because its password is
// fixed in the config and becomes wrong as soon as the test changes it.

const testAccUserAccountUser = "test-tf-pwuser"

// Passwords are generated once per test run, so none is stored in the repo.
var (
	testAccUserAccountPw0 = testAccRandomPassword()
	testAccUserAccountPw1 = testAccRandomPassword()
	testAccUserAccountPw2 = testAccRandomPassword()
)

func TestAVIDataSourceUserAccount(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t); testAccDeleteUserIfExists(t, testAccUserAccountUser) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccAVIUserAccountUserConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"avi_user.pwUser", "username", testAccUserAccountUser),
					testAccCheckUserAccountPasswordChange(t),
				),
			},
		},
	})
}

func testAccAVIUserAccountUserConfig() string {
	return `
data "avi_tenant" "default_tenant" {
  name = "admin"
}
data "avi_role" "default-system-admin-role" {
  name = "System-Admin"
}
data "avi_useraccountprofile" "default-user-account-profile" {
  name = "Default-User-Account-Profile"
}
resource "avi_user" "pwUser" {
  access {
    role_ref    = data.avi_role.default-system-admin-role.id
    tenant_ref  = data.avi_tenant.default_tenant.id
    all_tenants = false
  }
  password           = "` + testAccUserAccountPw0 + `"
  username           = "` + testAccUserAccountUser + `"
  name               = "` + testAccUserAccountUser + `"
  full_name          = "Password test user"
  email              = ""
  is_superuser       = true
  default_tenant_ref = data.avi_tenant.default_tenant.id
  local              = true
  user_profile_ref   = data.avi_useraccountprofile.default-user-account-profile.id
}
`
}

func testAccUserAccountLogin(password string) (*clients.AviClient, error) {
	return testAccNewSession(testAccUserAccountUser, password)
}

func testAccCheckUserAccountPasswordChange(t *testing.T) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		// Session of the test user, as the provider would hold it.
		client, err := testAccUserAccountLogin(testAccUserAccountPw0)
		if err != nil {
			return fmt.Errorf("login as the test user failed: %v", err)
		}
		change := func(oldPw, newPw string, create bool) error {
			d := schema.TestResourceDataRaw(t, ResourceUserAccountSchema(), map[string]interface{}{
				"username":     testAccUserAccountUser,
				"old_password": oldPw,
				"password":     newPw,
			})
			if create {
				return resourceAviUserAccountCreate(d, client)
			}
			return resourceAviUserAccountUpdate(d, client)
		}
		if err := change(testAccUserAccountPw0, testAccUserAccountPw1, true); err != nil {
			return fmt.Errorf("first password change failed: %v", err)
		}
		if err := change(testAccUserAccountPw1, testAccUserAccountPw2, false); err != nil {
			return fmt.Errorf("second password change failed: %v", err)
		}
		// The session held by the provider must still work after the changes.
		var res interface{}
		if err := client.AviSession.Get("api/pool", &res); err != nil {
			return fmt.Errorf("session stopped working after the password change: %v", err)
		}
		// On the controller: the new password works, the original one does not.
		if _, err := testAccUserAccountLogin(testAccUserAccountPw2); err != nil {
			return fmt.Errorf("login with the new password failed: %v", err)
		}
		if _, err := testAccUserAccountLogin(testAccUserAccountPw0); err == nil {
			return fmt.Errorf("login with the original password still works")
		}
		return nil
	}
}
