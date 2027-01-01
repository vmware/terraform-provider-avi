<!--
    Copyright 2021 VMware, Inc.
    SPDX-License-Identifier: Mozilla Public License 2.0
-->
---
layout: "avi"
page_title: "Avi: avi_oauth2clientcredentials"
sidebar_current: "docs-avi-resource-oauth2clientcredentials"
description: |-
  Creates and manages Avi OAuth2ClientCredentials.
---

# avi_oauth2clientcredentials

The OAuth2ClientCredentials resource allows the creation and management of Avi OAuth2ClientCredentials

## Example Usage

```hcl
resource "avi_oauth2clientcredentials" "foo" {
    name = "terraform-example-foo"
    tenant_ref = "/api/tenant/?name=admin"
}
```

## Argument Reference

The following arguments are supported:

* `client_id` - (Required) Client id at the authorization server. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `name` - (Required) Name of the oauth2clientcredentials. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `token_endpoint` - (Required) Https url of the oauth 2.0 token endpoint. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `type` - (Required) Type of the client. Cannot be changed. Enum options - OAUTH2_CLIENT_CREDENTIALS_TYPE_EAAS, OAUTH2_CLIENT_CREDENTIALS_TYPE_VCF_REGISTERED. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. Changing this value forces the resource to be recreated.
* `audience` - (Optional) Audience of the access token. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `auth_method` - (Optional) How the client secret is sent to the token endpoint. Private key jwt is not supported. Enum options - OIDC_CLIENT_AUTH_SECRET_BASIC, OIDC_CLIENT_AUTH_SECRET_POST, OIDC_CLIENT_AUTH_PRIVATE_KEY_JWT. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `auth_server_layer` - (Optional) Layer of the authorization server, as returned at registration. Set only for vcf registered clients. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `client_name` - (Optional) Client name in the registration token of a registered client. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `client_secret` - (Optional) Client secret. Optional with mutual tls. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `configpb_attributes` - (Optional) Protobuf versioning for config pbs. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `description` - (Optional) Description of the oauth2clientcredentials. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enable_secret_rotation` - (Optional) Rotate client secret per the rotation policy. Field introduced in 32.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `enabled_components` - (Optional) Components enabled for oauth 2.0 access with this client. Field introduced in 32.1.6. Maximum of 64 items allowed. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `issuer_url` - (Optional) Issuer url of the authorization server of a registered client. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `registered_at` - (Optional) Time a registered client was registered, in seconds since epoch. Field introduced in 32.1.6. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `scopes` - (Optional) Scopes requested for the access token. Field introduced in 32.1.6. Maximum of 16 items allowed. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `secret_rotated_at` - (Optional) Time the secret of a registered client was last set, rotated or reset, in seconds since epoch. Field introduced in 32.1.6. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `tenant_ref` - (Optional) Tenant of the oauth2clientcredentials. It is a reference to an object of type tenant. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 
* `tls_config` - (Optional) Tls settings for the token endpoint, including the mutual tls client certificate. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition. 


### Timeouts

The `timeouts` block allows you to specify [timeouts](https://www.terraform.io/docs/configuration/resources.html#timeouts) for certain actions:

* `create` - (Defaults to 40 mins) Used when creating the AMI
* `update` - (Defaults to 40 mins) Used when updating the AMI
* `delete` - (Defaults to 90 mins) Used when deregistering the AMI

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `uuid` -  Uuid of the oauth2clientcredentials. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.

